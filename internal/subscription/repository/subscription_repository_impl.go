package repository

import (
	"context"
	"time"

	"github.com/Wenell09/lavendera-api/internal/models"
	"github.com/Wenell09/lavendera-api/internal/subscription/dto"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SubscriptionRepositoryImpl struct {
	DB *gorm.DB
}

func NewSubscriptionRepository(db *gorm.DB) SubscriptionRepository {
	return &SubscriptionRepositoryImpl{DB: db}
}

func (r *SubscriptionRepositoryImpl) FindActivePlans(ctx context.Context) ([]models.Plan, error) {
	var plans []models.Plan
	err := r.DB.WithContext(ctx).
		Where("is_active = ?", true).
		Order("price_monthly ASC").
		Find(&plans).Error
	return plans, err
}

func (r *SubscriptionRepositoryImpl) FindPlanByCode(ctx context.Context, code string) (*models.Plan, error) {
	var plan models.Plan
	err := r.DB.WithContext(ctx).
		Where("code = ? AND is_active = ?", code, true).
		First(&plan).Error
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

func (r *SubscriptionRepositoryImpl) FindSubscriptionByTenantID(ctx context.Context, tenantID uuid.UUID) (*models.Subscription, error) {
	var sub models.Subscription
	err := r.DB.WithContext(ctx).
		Preload("Plan").
		Where("tenant_id = ?", tenantID).
		First(&sub).Error
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *SubscriptionRepositoryImpl) CountMonthlyOrders(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	var count int64
	err := r.DB.WithContext(ctx).
		Model(&models.Order{}).
		Where("tenant_id = ? AND created_at >= ?", tenantID, startOfMonth).
		Count(&count).Error
	return count, err
}

func (r *SubscriptionRepositoryImpl) CountTenantResource(ctx context.Context, tenantID uuid.UUID, resource string) (int64, error) {
	if resource == "orders_monthly" {
		return r.CountMonthlyOrders(ctx, tenantID)
	}

	modelMap := map[string]interface{}{
		"outlets":  &models.Outlet{},
		"users":    &models.User{},
		"services": &models.Service{},
	}
	model, ok := modelMap[resource]
	if !ok {
		return 0, nil
	}

	var count int64
	err := r.DB.WithContext(ctx).Model(model).Where("tenant_id = ?", tenantID).Count(&count).Error
	return count, err
}

func (r *SubscriptionRepositoryImpl) FindTenantByID(ctx context.Context, tenantID uuid.UUID) (*models.Tenant, error) {
	var tenant models.Tenant
	if err := r.DB.WithContext(ctx).Where("id = ?", tenantID).First(&tenant).Error; err != nil {
		return nil, err
	}
	return &tenant, nil
}

func (r *SubscriptionRepositoryImpl) CreateInvoice(ctx context.Context, invoice *models.SubscriptionInvoice) error {
	return r.DB.WithContext(ctx).Create(invoice).Error
}

func (r *SubscriptionRepositoryImpl) FindPendingInvoice(ctx context.Context, tenantID uuid.UUID, targetPlanID uuid.UUID, billingCycle string, now time.Time) (*models.SubscriptionInvoice, error) {
	var inv models.SubscriptionInvoice
	err := r.DB.WithContext(ctx).
		Preload("TargetPlan").
		Where("tenant_id = ? AND target_plan_id = ? AND billing_cycle = ? AND status = ? AND (expired_at IS NULL OR expired_at > ?)",
			tenantID, targetPlanID, billingCycle, models.InvoiceStatusPending, now).
		Order("created_at DESC").
		First(&inv).Error
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *SubscriptionRepositoryImpl) FindInvoiceByNumber(ctx context.Context, tenantID uuid.UUID, invoiceNumber string) (*models.SubscriptionInvoice, error) {
	var inv models.SubscriptionInvoice
	err := r.DB.WithContext(ctx).
		Preload("TargetPlan").
		Where("tenant_id = ? AND invoice_number = ?", tenantID, invoiceNumber).
		First(&inv).Error
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *SubscriptionRepositoryImpl) FindInvoicesByTenantID(ctx context.Context, tenantID uuid.UUID, page, limit int) ([]models.SubscriptionInvoice, int64, error) {
	var invoices []models.SubscriptionInvoice
	var total int64

	query := r.DB.WithContext(ctx).Model(&models.SubscriptionInvoice{}).Where("tenant_id = ?", tenantID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.
		Preload("TargetPlan").
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&invoices).Error
	return invoices, total, err
}

func (r *SubscriptionRepositoryImpl) CancelSubscription(ctx context.Context, tenantID uuid.UUID, canceledAt time.Time) (*models.Subscription, error) {
	var sub models.Subscription
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Preload("Plan").
			Where("tenant_id = ?", tenantID).
			First(&sub).Error; err != nil {
			return err
		}
		if err := tx.Model(&sub).Updates(map[string]interface{}{
			"status":      models.SubscriptionStatusCanceled,
			"canceled_at": canceledAt,
		}).Error; err != nil {
			return err
		}
		sub.Status = models.SubscriptionStatusCanceled
		sub.CanceledAt = &canceledAt
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *SubscriptionRepositoryImpl) ActivateSubscriptionFromWebhook(ctx context.Context, invoiceNumber string, externalID string, paidAt time.Time) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var inv models.SubscriptionInvoice
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("invoice_number = ?", invoiceNumber).
			First(&inv).Error; err != nil {
			return err
		}

		// Idempotency: jika invoice sudah PAID, abaikan webhook duplikat.
		if inv.Status == models.InvoiceStatusPaid {
			return nil
		}

		invUpdates := map[string]interface{}{
			"status":  models.InvoiceStatusPaid,
			"paid_at": paidAt,
		}
		if externalID != "" {
			invUpdates["external_id"] = externalID
		}
		if err := tx.Model(&inv).Updates(invUpdates).Error; err != nil {
			return err
		}

		var sub models.Subscription
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", inv.SubscriptionID).
			First(&sub).Error; err != nil {
			return err
		}

		periodEnd := paidAt.AddDate(0, 1, 0)
		if inv.BillingCycle == models.BillingCycleYearly {
			periodEnd = paidAt.AddDate(1, 0, 0)
		}

		return tx.Model(&sub).Updates(map[string]interface{}{
			"plan_id":              inv.TargetPlanID,
			"status":               models.SubscriptionStatusActive,
			"billing_cycle":        inv.BillingCycle,
			"current_period_start": paidAt,
			"current_period_end":   periodEnd,
			"canceled_at":          nil,
		}).Error
	})
}

func (r *SubscriptionRepositoryImpl) UpdateInvoiceStatusByNumber(ctx context.Context, invoiceNumber string, status string, externalID string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if externalID != "" {
		updates["external_id"] = externalID
	}
	return r.DB.WithContext(ctx).
		Model(&models.SubscriptionInvoice{}).
		Where("invoice_number = ? AND status = ?", invoiceNumber, models.InvoiceStatusPending).
		Updates(updates).Error
}

func (r *SubscriptionRepositoryImpl) ExpireOverdueSubscriptions(ctx context.Context, now time.Time, graceDays int) (int64, error) {
	freePlan, err := r.FindPlanByCode(ctx, models.PlanCodeFree)
	if err != nil {
		return 0, err
	}

	graceCutoff := now.AddDate(0, 0, -graceDays)
	res := r.DB.WithContext(ctx).
		Model(&models.Subscription{}).
		Where("plan_id <> ? AND status IN ? AND ((status IN ? AND current_period_end < ?) OR (status IN ? AND current_period_end < ?))",
			freePlan.ID,
			[]string{models.SubscriptionStatusTrial, models.SubscriptionStatusCanceled, models.SubscriptionStatusActive, models.SubscriptionStatusPastDue},
			[]string{models.SubscriptionStatusTrial, models.SubscriptionStatusCanceled}, now,
			[]string{models.SubscriptionStatusActive, models.SubscriptionStatusPastDue}, graceCutoff,
		).
		Updates(map[string]interface{}{
			"status": models.SubscriptionStatusExpired,
		})
	return res.RowsAffected, res.Error
}

func (r *SubscriptionRepositoryImpl) GetTenantUsage(ctx context.Context, tenantID uuid.UUID) (*dto.UsageResponse, error) {
	var outletsCount, usersCount, servicesCount int64

	if err := r.DB.WithContext(ctx).Model(&models.Outlet{}).Where("tenant_id = ?", tenantID).Count(&outletsCount).Error; err != nil {
		return nil, err
	}
	if err := r.DB.WithContext(ctx).Model(&models.User{}).Where("tenant_id = ?", tenantID).Count(&usersCount).Error; err != nil {
		return nil, err
	}
	if err := r.DB.WithContext(ctx).Model(&models.Service{}).Where("tenant_id = ?", tenantID).Count(&servicesCount).Error; err != nil {
		return nil, err
	}
	ordersCount, err := r.CountMonthlyOrders(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	return &dto.UsageResponse{
		Outlets:         outletsCount,
		Users:           usersCount,
		Services:        servicesCount,
		OrdersThisMonth: ordersCount,
	}, nil
}
