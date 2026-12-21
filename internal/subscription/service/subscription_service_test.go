package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Wenell09/lavendera-api/internal/models"
	"github.com/Wenell09/lavendera-api/internal/shared/apperror"
	"github.com/Wenell09/lavendera-api/internal/subscription/dto"
	"github.com/Wenell09/lavendera-api/internal/subscription/gateway"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type stubSubscriptionRepo struct {
	plans            []models.Plan
	sub              *models.Subscription
	subErr           error
	usageCount       int64
	createdInvoice   *models.SubscriptionInvoice
	activatedInvoice string
	updatedStatus    string
	canceledCalled   bool
	tenant           *models.Tenant
}

func (s *stubSubscriptionRepo) FindActivePlans(ctx context.Context) ([]models.Plan, error) {
	return s.plans, nil
}

func (s *stubSubscriptionRepo) FindPlanByCode(ctx context.Context, code string) (*models.Plan, error) {
	for i := range s.plans {
		if s.plans[i].Code == code {
			return &s.plans[i], nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *stubSubscriptionRepo) FindTenantByID(ctx context.Context, tenantID uuid.UUID) (*models.Tenant, error) {
	if s.tenant != nil {
		return s.tenant, nil
	}
	return &models.Tenant{ID: tenantID, Name: "Laundry Test", Email: "owner@test.id"}, nil
}

func (s *stubSubscriptionRepo) FindSubscriptionByTenantID(ctx context.Context, tenantID uuid.UUID) (*models.Subscription, error) {
	if s.subErr != nil {
		return nil, s.subErr
	}
	return s.sub, nil
}

func (s *stubSubscriptionRepo) GetTenantUsage(ctx context.Context, tenantID uuid.UUID) (*dto.UsageResponse, error) {
	return &dto.UsageResponse{Outlets: s.usageCount}, nil
}

func (s *stubSubscriptionRepo) CountMonthlyOrders(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	return s.usageCount, nil
}

func (s *stubSubscriptionRepo) CountTenantResource(ctx context.Context, tenantID uuid.UUID, resource string) (int64, error) {
	return s.usageCount, nil
}

func (s *stubSubscriptionRepo) CreateInvoice(ctx context.Context, invoice *models.SubscriptionInvoice) error {
	s.createdInvoice = invoice
	return nil
}

func (s *stubSubscriptionRepo) FindPendingInvoice(ctx context.Context, tenantID uuid.UUID, targetPlanID uuid.UUID, billingCycle string, now time.Time) (*models.SubscriptionInvoice, error) {
	if s.createdInvoice != nil &&
		s.createdInvoice.TenantID == tenantID &&
		s.createdInvoice.TargetPlanID == targetPlanID &&
		s.createdInvoice.BillingCycle == billingCycle &&
		s.createdInvoice.Status == models.InvoiceStatusPending &&
		(s.createdInvoice.ExpiredAt == nil || s.createdInvoice.ExpiredAt.After(now)) {
		return s.createdInvoice, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *stubSubscriptionRepo) FindInvoiceByNumber(ctx context.Context, tenantID uuid.UUID, invoiceNumber string) (*models.SubscriptionInvoice, error) {
	if s.createdInvoice != nil && s.createdInvoice.TenantID == tenantID && s.createdInvoice.InvoiceNumber == invoiceNumber {
		return s.createdInvoice, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *stubSubscriptionRepo) FindInvoicesByTenantID(ctx context.Context, tenantID uuid.UUID, page, limit int) ([]models.SubscriptionInvoice, int64, error) {
	if s.createdInvoice != nil {
		return []models.SubscriptionInvoice{*s.createdInvoice}, 1, nil
	}
	return nil, 0, nil
}

func (s *stubSubscriptionRepo) CancelSubscription(ctx context.Context, tenantID uuid.UUID, canceledAt time.Time) (*models.Subscription, error) {
	s.canceledCalled = true
	s.sub.Status = models.SubscriptionStatusCanceled
	s.sub.CanceledAt = &canceledAt
	return s.sub, nil
}

func (s *stubSubscriptionRepo) ActivateSubscriptionFromWebhook(ctx context.Context, invoiceNumber string, externalID string, paidAt time.Time) error {
	s.activatedInvoice = invoiceNumber
	if s.createdInvoice != nil && s.createdInvoice.InvoiceNumber == invoiceNumber {
		s.createdInvoice.Status = models.InvoiceStatusPaid
		s.createdInvoice.PaidAt = &paidAt
	}
	return nil
}

func (s *stubSubscriptionRepo) UpdateInvoiceStatusByNumber(ctx context.Context, invoiceNumber string, status string, externalID string) error {
	s.updatedStatus = status
	return nil
}

func (s *stubSubscriptionRepo) ExpireOverdueSubscriptions(ctx context.Context, now time.Time, graceDays int) (int64, error) {
	return 0, nil
}

type stubGateway struct {
	event           *gateway.WebhookEvent
	statusEvent     *gateway.WebhookEvent
	err             error
	createCalls     int
	lastCallbackURL string
}

func (g *stubGateway) Name() string { return "midtrans" }

func (g *stubGateway) CreateInvoice(ctx context.Context, req gateway.CreateInvoiceRequest) (*gateway.CreateInvoiceResult, error) {
	g.createCalls++
	g.lastCallbackURL = req.CallbackURL
	return &gateway.CreateInvoiceResult{
		ExternalID: "snap-token-123",
		PaymentURL: "https://app.sandbox.midtrans.com/snap/v2/vtweb/snap-token-123",
		ExpiredAt:  time.Now().Add(24 * time.Hour),
	}, nil
}

func (g *stubGateway) CheckTransactionStatus(ctx context.Context, invoiceNumber string) (*gateway.WebhookEvent, error) {
	return g.statusEvent, nil
}

func (g *stubGateway) VerifyWebhook(ctx context.Context, payload []byte) (*gateway.WebhookEvent, error) {
	if g.err != nil {
		return nil, g.err
	}
	return g.event, nil
}

func newTestPlans() (models.Plan, models.Plan) {
	free := models.Plan{
		ID:   uuid.New(),
		Code: models.PlanCodeFree,
		Name: "Free Starter",
		Limits: models.PlanLimits{
			MaxOutlets:       1,
			MaxUsers:         2,
			MaxServices:      15,
			MaxOrdersMonthly: 200,
		},
		Features: models.PlanFeatures{
			FinancialReport: false,
			Discounts:       false,
			PublicOrder:     false,
		},
	}
	pro := models.Plan{
		ID:           uuid.New(),
		Code:         models.PlanCodePro,
		Name:         "Pro Business",
		PriceMonthly: 99000,
		PriceYearly:  990000,
		Limits: models.PlanLimits{
			MaxOutlets:       5,
			MaxUsers:         15,
			MaxServices:      -1,
			MaxOrdersMonthly: -1,
		},
		Features: models.PlanFeatures{
			FinancialReport: true,
			Discounts:       true,
			PublicOrder:     true,
		},
	}
	return free, pro
}

func TestCheckFeatureAndQuota(t *testing.T) {
	free, pro := newTestPlans()
	tenantID := uuid.New()
	now := time.Now()

	t.Run("active trial PRO allows feature and unlimited services", func(t *testing.T) {
		repo := &stubSubscriptionRepo{
			plans: []models.Plan{free, pro},
			sub: &models.Subscription{
				TenantID:         tenantID,
				PlanID:           pro.ID,
				Plan:             pro,
				Status:           models.SubscriptionStatusTrial,
				CurrentPeriodEnd: now.AddDate(0, 0, 7),
			},
			usageCount: 50,
		}
		svc := NewSubscriptionService(repo, &stubGateway{}, logrus.New())

		if err := svc.CheckFeature(context.Background(), tenantID, "financial_report"); err != nil {
			t.Fatalf("expected nil error for PRO feature, got %v", err)
		}
		if err := svc.CheckResourceQuota(context.Background(), tenantID, "services"); err != nil {
			t.Fatalf("expected nil error for unlimited services, got %v", err)
		}
	})

	t.Run("expired trial falls back to FREE and blocks feature and outlet quota", func(t *testing.T) {
		repo := &stubSubscriptionRepo{
			plans: []models.Plan{free, pro},
			sub: &models.Subscription{
				TenantID:         tenantID,
				PlanID:           pro.ID,
				Plan:             pro,
				Status:           models.SubscriptionStatusTrial,
				CurrentPeriodEnd: now.AddDate(0, 0, -1),
			},
			usageCount: 1,
		}
		svc := NewSubscriptionService(repo, &stubGateway{}, logrus.New())

		err := svc.CheckFeature(context.Background(), tenantID, "financial_report")
		var forbidden apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError for locked feature, got %v", err)
		}

		err = svc.CheckResourceQuota(context.Background(), tenantID, "outlets")
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError for outlet quota, got %v", err)
		}
	})
}

func TestUpgradeCancelAndWebhook(t *testing.T) {
	free, pro := newTestPlans()
	tenantID := uuid.New()
	now := time.Now()

	repo := &stubSubscriptionRepo{
		plans: []models.Plan{free, pro},
		sub: &models.Subscription{
			ID:               uuid.New(),
			TenantID:         tenantID,
			PlanID:           pro.ID,
			Plan:             pro,
			Status:           models.SubscriptionStatusActive,
			CurrentPeriodEnd: now.AddDate(0, 1, 0),
		},
	}

	gw := &stubGateway{
		event: &gateway.WebhookEvent{
			InvoiceNumber: "INV-SUB-20261219-TEST1234",
			ExternalID:    "tx-999",
			Status:        models.InvoiceStatusPaid,
			PaidAt:        now,
		},
	}
	svc := NewSubscriptionService(repo, gw, logrus.New())

	inv, err := svc.Upgrade(context.Background(), tenantID, dto.UpgradeRequest{
		PlanCode:     "PRO",
		BillingCycle: models.BillingCycleMonthly,
		CallbackURL:  "lavendera://subscription/finish",
	})
	if err != nil {
		t.Fatalf("Upgrade failed: %v", err)
	}
	if inv.Amount != 99000 || inv.Status != models.InvoiceStatusPending || inv.PaymentURL == nil || inv.PaymentToken == nil {
		t.Fatalf("unexpected invoice response: %+v", inv)
	}
	if *inv.PaymentToken != "snap-token-123" {
		t.Fatalf("expected payment_token snap-token-123, got %s", *inv.PaymentToken)
	}
	if gw.lastCallbackURL != "lavendera://subscription/finish" {
		t.Fatalf("expected callback URL passed to gateway, got %s", gw.lastCallbackURL)
	}

	// Second call with same plan & billing cycle should reuse active PENDING invoice
	inv2, err := svc.Upgrade(context.Background(), tenantID, dto.UpgradeRequest{
		PlanCode:     "PRO",
		BillingCycle: models.BillingCycleMonthly,
	})
	if err != nil {
		t.Fatalf("Second Upgrade failed: %v", err)
	}
	if gw.createCalls != 1 || inv2.InvoiceNumber != inv.InvoiceNumber {
		t.Fatalf("expected pending invoice reuse (createCalls=%d, inv1=%s, inv2=%s)", gw.createCalls, inv.InvoiceNumber, inv2.InvoiceNumber)
	}

	// GetInvoiceByNumber should return the invoice and NotFoundError for unknown number
	fetched, err := svc.GetInvoiceByNumber(context.Background(), tenantID, inv.InvoiceNumber)
	if err != nil || fetched.InvoiceNumber != inv.InvoiceNumber {
		t.Fatalf("GetInvoiceByNumber failed: %v", err)
	}
	_, err = svc.GetInvoiceByNumber(context.Background(), tenantID, "INV-UNKNOWN")
	var notFound apperror.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("expected NotFoundError, got %v", err)
	}

	// Fallback active check in GetInvoiceByNumber should activate pending invoice when gateway reports PAID
	gw.statusEvent = &gateway.WebhookEvent{
		InvoiceNumber: inv.InvoiceNumber,
		ExternalID:    "tx-sync-1",
		Status:        models.InvoiceStatusPaid,
		PaidAt:        now,
	}
	synced, err := svc.GetInvoiceByNumber(context.Background(), tenantID, inv.InvoiceNumber)
	if err != nil {
		t.Fatalf("GetInvoiceByNumber sync failed: %v", err)
	}
	if synced.Status != models.InvoiceStatusPaid {
		t.Fatalf("expected synced invoice status PAID, got %s", synced.Status)
	}

	if err := svc.HandlePaymentWebhook(context.Background(), []byte(`{}`)); err != nil {
		t.Fatalf("HandlePaymentWebhook failed: %v", err)
	}
	if repo.activatedInvoice != "INV-SUB-20261219-TEST1234" {
		t.Fatalf("expected invoice activation, got %s", repo.activatedInvoice)
	}

	subRes, err := svc.CancelSubscription(context.Background(), tenantID)
	if err != nil {
		t.Fatalf("CancelSubscription failed: %v", err)
	}
	if !repo.canceledCalled || subRes.Status != models.SubscriptionStatusCanceled {
		t.Fatalf("expected subscription to be canceled, got status=%s", subRes.Status)
	}
}
