package gateway

import (
	"context"
	"time"
)

type CreateInvoiceRequest struct {
	InvoiceNumber string
	Amount        int64
	CustomerName  string
	CustomerEmail string
	PlanName      string
	BillingCycle  string
	CallbackURL   string
}

type CreateInvoiceResult struct {
	ExternalID string
	PaymentURL string
	ExpiredAt  time.Time
}

type WebhookEvent struct {
	InvoiceNumber string
	ExternalID    string
	Status        string // PAID, FAILED, EXPIRED, PENDING
	PaidAt        time.Time
}

// PaymentGateway mengabstraksikan integrasi payment gateway (Midtrans, Xendit, dll).
type PaymentGateway interface {
	Name() string
	CreateInvoice(ctx context.Context, req CreateInvoiceRequest) (*CreateInvoiceResult, error)
	VerifyWebhook(ctx context.Context, payload []byte) (*WebhookEvent, error)
	CheckTransactionStatus(ctx context.Context, invoiceNumber string) (*WebhookEvent, error)
}
