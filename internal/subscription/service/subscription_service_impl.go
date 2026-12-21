package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wenell09/lavendera-api/internal/models"
	"github.com/Wenell09/lavendera-api/internal/shared/apperror"
	"github.com/Wenell09/lavendera-api/internal/subscription/dto"
	"github.com/Wenell09/lavendera-api/internal/subscription/gateway"
	"github.com/Wenell09/lavendera-api/internal/subscription/repository"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const gracePeriodDays = 3

type SubscriptionServiceImpl struct {
	Repository repository.SubscriptionRepository
	Gateway    gateway.PaymentGateway
	Logger     *logrus.Logger
}

func NewSubscriptionService(repo repository.SubscriptionRepository, gw gateway.PaymentGateway, logger *logrus.Logger) SubscriptionService {
	return &SubscriptionServiceImpl{
		Repository: repo,
		Gateway:    gw,
		Logger:     logger,
	}
}

func (s *SubscriptionServiceImpl) GetPlans(ctx context.Context) ([]dto.PlanResponse, error) {
	plans, err := s.Repository.FindActivePlans(ctx)
	if err != nil {
		s.Logger.WithError(err).Error("failed to fetch active plans")
		return nil, err
	}

	res := make([]dto.PlanResponse, 0, len(plans))
	for _, p := range plans {
		res = append(res, toPlanResponse(p))
	}
	return res, nil
}

func (s *SubscriptionServiceImpl) GetCurrentSubscription(ctx context.Context, tenantID uuid.UUID) (*dto.SubscriptionResponse, error) {
	sub, effectivePlan, effectiveStatus, err := s.resolveEffectiveSubscription(ctx, tenantID)
	if err != nil {
		s.Logger.WithError(err).WithField("tenant_id", tenantID).Error("failed to resolve tenant subscription")
		return nil, err
	}

	usage, err := s.Repository.GetTenantUsage(ctx, tenantID)
	if err != nil {
		s.Logger.WithError(err).WithField("tenant_id", tenantID).Error("failed to get tenant usage")
		return nil, err
	}

	res := &dto.SubscriptionResponse{
		Plan:   toPlanResponse(*effectivePlan),
		Status: effectiveStatus,
		Usage:  *usage,
	}
	if sub != nil {
		res.BillingCycle = sub.BillingCycle
		res.CurrentPeriodStart = sub.CurrentPeriodStart
		res.CurrentPeriodEnd = sub.CurrentPeriodEnd
		res.CanceledAt = sub.CanceledAt
	} else {
		res.BillingCycle = models.BillingCycleMonthly
	}
	return res, nil
}

func (s *SubscriptionServiceImpl) Upgrade(ctx context.Context, tenantID uuid.UUID, req dto.UpgradeRequest) (*dto.InvoiceResponse, error) {
	planCode := strings.ToUpper(strings.TrimSpace(req.PlanCode))
	if planCode == models.PlanCodeFree {
		return nil, apperror.ValidationError{Msg: "cannot upgrade to FREE plan, use cancel instead"}
	}

	targetPlan, err := s.Repository.FindPlanByCode(ctx, planCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFoundError{Msg: "target plan not found"}
		}
		return nil, err
	}

	amount := targetPlan.PriceMonthly
	if req.BillingCycle == models.BillingCycleYearly {
		amount = targetPlan.PriceYearly
	}

	sub, err := s.Repository.FindSubscriptionByTenantID(ctx, tenantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFoundError{Msg: "subscription not found"}
		}
		return nil, err
	}

	tenant, err := s.Repository.FindTenantByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	// Reuse invoice PENDING yang belum kedaluwarsa agar double-tap di mobile tidak membuat transaksi ganda.
	if existingInv, err := s.Repository.FindPendingInvoice(ctx, tenantID, targetPlan.ID, req.BillingCycle, time.Now()); err == nil {
		return toInvoiceResponse(*existingInv), nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	invoiceNumber := fmt.Sprintf("INV-SUB-%s-%s", time.Now().Format("20060102"), strings.ToUpper(uuid.NewString()[:8]))
	gwRes, err := s.Gateway.CreateInvoice(ctx, gateway.CreateInvoiceRequest{
		InvoiceNumber: invoiceNumber,
		Amount:        amount,
		CustomerName:  tenant.Name,
		CustomerEmail: tenant.Email,
		PlanName:      targetPlan.Name,
		BillingCycle:  req.BillingCycle,
		CallbackURL:   strings.TrimSpace(req.CallbackURL),
	})
	if err != nil {
		s.Logger.WithError(err).WithField("tenant_id", tenantID).Error("failed to create payment gateway invoice")
		return nil, err
	}

	gwName := s.Gateway.Name()
	inv := &models.SubscriptionInvoice{
		TenantID:       tenantID,
		SubscriptionID: sub.ID,
		TargetPlanID:   targetPlan.ID,
		InvoiceNumber:  invoiceNumber,
		BillingCycle:   req.BillingCycle,
		Amount:         amount,
		Status:         models.InvoiceStatusPending,
		PaymentGateway: &gwName,
		ExternalID:     &gwRes.ExternalID,
		PaymentURL:     &gwRes.PaymentURL,
		ExpiredAt:      &gwRes.ExpiredAt,
		TargetPlan:     *targetPlan,
	}

	if err := s.Repository.CreateInvoice(ctx, inv); err != nil {
		s.Logger.WithError(err).WithField("tenant_id", tenantID).Error("failed to persist subscription invoice")
		return nil, err
	}

	return toInvoiceResponse(*inv), nil
}

func (s *SubscriptionServiceImpl) GetInvoices(ctx context.Context, tenantID uuid.UUID, filter dto.InvoiceFilter) ([]dto.InvoiceResponse, int64, error) {
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 10
	}

	invoices, total, err := s.Repository.FindInvoicesByTenantID(ctx, tenantID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	res := make([]dto.InvoiceResponse, 0, len(invoices))
	for _, inv := range invoices {
		res = append(res, *toInvoiceResponse(inv))
	}
	return res, total, nil
}

func (s *SubscriptionServiceImpl) GetInvoiceByNumber(ctx context.Context, tenantID uuid.UUID, invoiceNumber string) (*dto.InvoiceResponse, error) {
	inv, err := s.Repository.FindInvoiceByNumber(ctx, tenantID, invoiceNumber)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFoundError{Msg: "invoice not found"}
		}
		return nil, err
	}

	// Fallback active check ke payment gateway jika invoice masih PENDING dan webhook belum masuk.
	if inv.Status == models.InvoiceStatusPending {
		event, gwErr := s.Gateway.CheckTransactionStatus(ctx, inv.InvoiceNumber)
		if gwErr != nil {
			s.Logger.WithError(gwErr).WithField("invoice_number", inv.InvoiceNumber).Warn("failed to check payment gateway status")
		} else if event != nil && event.Status != models.InvoiceStatusPending {
			if applyErr := s.applyPaymentEvent(ctx, event); applyErr != nil {
				s.Logger.WithError(applyErr).WithField("invoice_number", inv.InvoiceNumber).Warn("failed to apply payment status from gateway check")
			} else if refreshed, refErr := s.Repository.FindInvoiceByNumber(ctx, tenantID, invoiceNumber); refErr == nil {
				inv = refreshed
			}
		}
	}

	return toInvoiceResponse(*inv), nil
}

func (s *SubscriptionServiceImpl) CancelSubscription(ctx context.Context, tenantID uuid.UUID) (*dto.SubscriptionResponse, error) {
	sub, err := s.Repository.FindSubscriptionByTenantID(ctx, tenantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFoundError{Msg: "subscription not found"}
		}
		return nil, err
	}

	if sub.Plan.Code == models.PlanCodeFree {
		return nil, apperror.ValidationError{Msg: "FREE plan cannot be canceled"}
	}
	if sub.Status == models.SubscriptionStatusCanceled || sub.Status == models.SubscriptionStatusExpired {
		return nil, apperror.ValidationError{Msg: "subscription is already canceled or expired"}
	}

	if _, err := s.Repository.CancelSubscription(ctx, tenantID, time.Now()); err != nil {
		return nil, err
	}

	return s.GetCurrentSubscription(ctx, tenantID)
}

func (s *SubscriptionServiceImpl) HandlePaymentWebhook(ctx context.Context, rawBody []byte) error {
	event, err := s.Gateway.VerifyWebhook(ctx, rawBody)
	if err != nil {
		s.Logger.WithError(err).Warn("webhook verification failed")
		return err
	}

	return s.applyPaymentEvent(ctx, event)
}

func (s *SubscriptionServiceImpl) applyPaymentEvent(ctx context.Context, event *gateway.WebhookEvent) error {
	switch event.Status {
	case models.InvoiceStatusPaid:
		if err := s.Repository.ActivateSubscriptionFromWebhook(ctx, event.InvoiceNumber, event.ExternalID, event.PaidAt); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperror.NotFoundError{Msg: "invoice not found"}
			}
			s.Logger.WithError(err).WithField("invoice_number", event.InvoiceNumber).Error("failed to activate subscription from webhook")
			return err
		}
	case models.InvoiceStatusFailed, models.InvoiceStatusExpired:
		if err := s.Repository.UpdateInvoiceStatusByNumber(ctx, event.InvoiceNumber, event.Status, event.ExternalID); err != nil {
			s.Logger.WithError(err).WithField("invoice_number", event.InvoiceNumber).Error("failed to update invoice status from webhook")
			return err
		}
	}

	return nil
}

func (s *SubscriptionServiceImpl) ExpireOverdueSubscriptions(ctx context.Context) (int64, error) {
	return s.Repository.ExpireOverdueSubscriptions(ctx, time.Now(), gracePeriodDays)
}

func (s *SubscriptionServiceImpl) CheckFeature(ctx context.Context, tenantID uuid.UUID, featureKey string) error {
	_, plan, _, err := s.resolveEffectiveSubscription(ctx, tenantID)
	if err != nil {
		return err
	}

	if isFeatureEnabled(plan.Features, featureKey) {
		return nil
	}

	return apperror.ForbiddenError{
		Msg: fmt.Sprintf("Fitur ini tidak tersedia pada paket %s, silakan upgrade paket Anda", plan.Code),
		Data: map[string]interface{}{
			"code":         "FEATURE_LOCKED",
			"feature":      featureKey,
			"current_plan": plan.Code,
		},
	}
}

func (s *SubscriptionServiceImpl) CheckQuota(ctx context.Context, tenantID uuid.UUID, resource string, currentUsage int64) error {
	_, plan, _, err := s.resolveEffectiveSubscription(ctx, tenantID)
	if err != nil {
		return err
	}

	return checkPlanLimit(plan, resource, currentUsage)
}

func (s *SubscriptionServiceImpl) CheckResourceQuota(ctx context.Context, tenantID uuid.UUID, resource string) error {
	_, plan, _, err := s.resolveEffectiveSubscription(ctx, tenantID)
	if err != nil {
		return err
	}

	limit, _ := getResourceLimit(plan.Limits, resource)
	if limit < 0 {
		return nil
	}

	currentUsage, err := s.Repository.CountTenantResource(ctx, tenantID, resource)
	if err != nil {
		return err
	}

	return checkPlanLimit(plan, resource, currentUsage)
}

func checkPlanLimit(plan *models.Plan, resource string, currentUsage int64) error {
	limit, label := getResourceLimit(plan.Limits, resource)
	// Nilai -1 berarti unlimited.
	if limit < 0 || currentUsage < int64(limit) {
		return nil
	}

	return apperror.ForbiddenError{
		Msg: fmt.Sprintf("Batas maksimal %s (%d) pada paket %s telah tercapai", label, limit, plan.Code),
		Data: map[string]interface{}{
			"code":          "PLAN_LIMIT_REACHED",
			"resource":      resource,
			"limit":         limit,
			"current_usage": currentUsage,
			"current_plan":  plan.Code,
		},
	}
}

func (s *SubscriptionServiceImpl) CountMonthlyOrders(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	return s.Repository.CountMonthlyOrders(ctx, tenantID)
}

func (s *SubscriptionServiceImpl) resolveEffectiveSubscription(ctx context.Context, tenantID uuid.UUID) (*models.Subscription, *models.Plan, string, error) {
	sub, err := s.Repository.FindSubscriptionByTenantID(ctx, tenantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			freePlan, planErr := s.Repository.FindPlanByCode(ctx, models.PlanCodeFree)
			if planErr != nil {
				return nil, nil, "", planErr
			}
			return nil, freePlan, models.SubscriptionStatusActive, nil
		}
		return nil, nil, "", err
	}

	now := time.Now()
	if isSubscriptionExpired(sub, now) {
		freePlan, planErr := s.Repository.FindPlanByCode(ctx, models.PlanCodeFree)
		if planErr != nil {
			return nil, nil, "", planErr
		}
		return sub, freePlan, models.SubscriptionStatusExpired, nil
	}

	return sub, &sub.Plan, sub.Status, nil
}

func isSubscriptionExpired(sub *models.Subscription, now time.Time) bool {
	if sub.Status == models.SubscriptionStatusExpired {
		return true
	}
	if sub.Plan.Code == models.PlanCodeFree {
		return false
	}
	switch sub.Status {
	case models.SubscriptionStatusTrial, models.SubscriptionStatusCanceled:
		return now.After(sub.CurrentPeriodEnd)
	case models.SubscriptionStatusActive, models.SubscriptionStatusPastDue:
		return now.After(sub.CurrentPeriodEnd.AddDate(0, 0, gracePeriodDays))
	default:
		return true
	}
}

func isFeatureEnabled(features models.PlanFeatures, featureKey string) bool {
	featureMap := map[string]bool{
		"financial_report":      features.FinancialReport,
		"discounts":             features.Discounts,
		"public_order":          features.PublicOrder,
		"outlet_payment_method": features.OutletPaymentMethod,
		"audit_logs":            features.AuditLogs,
		"auto_notifications":    features.AutoNotifications,
	}
	return featureMap[featureKey]
}

func getResourceLimit(limits models.PlanLimits, resource string) (int, string) {
	type limitSpec struct {
		limit int
		label string
	}
	specs := map[string]limitSpec{
		"outlets":        {limit: limits.MaxOutlets, label: "outlet"},
		"users":          {limit: limits.MaxUsers, label: "user/staff"},
		"services":       {limit: limits.MaxServices, label: "layanan"},
		"orders_monthly": {limit: limits.MaxOrdersMonthly, label: "order bulanan"},
	}
	if spec, ok := specs[resource]; ok {
		return spec.limit, spec.label
	}
	return -1, resource
}

func toPlanResponse(p models.Plan) dto.PlanResponse {
	return dto.PlanResponse{
		Code:         p.Code,
		Name:         p.Name,
		Description:  p.Description,
		PriceMonthly: p.PriceMonthly,
		PriceYearly:  p.PriceYearly,
		Limits:       p.Limits,
		Features:     p.Features,
	}
}

func toInvoiceResponse(inv models.SubscriptionInvoice) *dto.InvoiceResponse {
	return &dto.InvoiceResponse{
		InvoiceNumber:  inv.InvoiceNumber,
		TargetPlan:     inv.TargetPlan.Code,
		BillingCycle:   inv.BillingCycle,
		Amount:         inv.Amount,
		Status:         inv.Status,
		PaymentGateway: inv.PaymentGateway,
		PaymentToken:   inv.ExternalID,
		PaymentURL:     inv.PaymentURL,
		PaidAt:         inv.PaidAt,
		ExpiredAt:      inv.ExpiredAt,
		CreatedAt:      inv.CreatedAt,
	}
}
