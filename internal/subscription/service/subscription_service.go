package service

import (
	"context"

	"github.com/Wenell09/lavendera-api/internal/subscription/dto"
	"github.com/google/uuid"
)

type SubscriptionService interface {
	GetPlans(ctx context.Context) ([]dto.PlanResponse, error)
	GetCurrentSubscription(ctx context.Context, tenantID uuid.UUID) (*dto.SubscriptionResponse, error)
	Upgrade(ctx context.Context, tenantID uuid.UUID, req dto.UpgradeRequest) (*dto.InvoiceResponse, error)
	GetInvoices(ctx context.Context, tenantID uuid.UUID, filter dto.InvoiceFilter) ([]dto.InvoiceResponse, int64, error)
	GetInvoiceByNumber(ctx context.Context, tenantID uuid.UUID, invoiceNumber string) (*dto.InvoiceResponse, error)
	CancelSubscription(ctx context.Context, tenantID uuid.UUID) (*dto.SubscriptionResponse, error)
	HandlePaymentWebhook(ctx context.Context, rawBody []byte) error
	ExpireOverdueSubscriptions(ctx context.Context) (int64, error)
	CheckFeature(ctx context.Context, tenantID uuid.UUID, featureKey string) error
	CheckQuota(ctx context.Context, tenantID uuid.UUID, resource string, currentUsage int64) error
	CheckResourceQuota(ctx context.Context, tenantID uuid.UUID, resource string) error
	CountMonthlyOrders(ctx context.Context, tenantID uuid.UUID) (int64, error)
}
