package repository

import (
	"context"
	"time"

	"github.com/Wenell09/lavendera-api/internal/models"
	"github.com/Wenell09/lavendera-api/internal/subscription/dto"
	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	FindActivePlans(ctx context.Context) ([]models.Plan, error)
	FindPlanByCode(ctx context.Context, code string) (*models.Plan, error)
	FindTenantByID(ctx context.Context, tenantID uuid.UUID) (*models.Tenant, error)
	FindSubscriptionByTenantID(ctx context.Context, tenantID uuid.UUID) (*models.Subscription, error)
	GetTenantUsage(ctx context.Context, tenantID uuid.UUID) (*dto.UsageResponse, error)
	CountMonthlyOrders(ctx context.Context, tenantID uuid.UUID) (int64, error)
	CountTenantResource(ctx context.Context, tenantID uuid.UUID, resource string) (int64, error)
	CreateInvoice(ctx context.Context, invoice *models.SubscriptionInvoice) error
	FindPendingInvoice(ctx context.Context, tenantID uuid.UUID, targetPlanID uuid.UUID, billingCycle string, now time.Time) (*models.SubscriptionInvoice, error)
	FindInvoiceByNumber(ctx context.Context, tenantID uuid.UUID, invoiceNumber string) (*models.SubscriptionInvoice, error)
	FindInvoicesByTenantID(ctx context.Context, tenantID uuid.UUID, page, limit int) ([]models.SubscriptionInvoice, int64, error)
	CancelSubscription(ctx context.Context, tenantID uuid.UUID, canceledAt time.Time) (*models.Subscription, error)
	ActivateSubscriptionFromWebhook(ctx context.Context, invoiceNumber string, externalID string, paidAt time.Time) error
	UpdateInvoiceStatusByNumber(ctx context.Context, invoiceNumber string, status string, externalID string) error
	ExpireOverdueSubscriptions(ctx context.Context, now time.Time, graceDays int) (int64, error)
}
