package dto

import (
	"time"

	"github.com/Wenell09/lavendera-api/internal/models"
)

type PlanResponse struct {
	Code         string              `json:"code"`
	Name         string              `json:"name"`
	Description  *string             `json:"description,omitempty"`
	PriceMonthly int64               `json:"price_monthly"`
	PriceYearly  int64               `json:"price_yearly"`
	Limits       models.PlanLimits   `json:"limits"`
	Features     models.PlanFeatures `json:"features"`
}

type UsageResponse struct {
	Outlets         int64 `json:"outlets"`
	Users           int64 `json:"users"`
	Services        int64 `json:"services"`
	OrdersThisMonth int64 `json:"orders_this_month"`
}

type SubscriptionResponse struct {
	Plan               PlanResponse  `json:"plan"`
	Status             string        `json:"status"`
	BillingCycle       string        `json:"billing_cycle"`
	CurrentPeriodStart time.Time     `json:"current_period_start"`
	CurrentPeriodEnd   time.Time     `json:"current_period_end"`
	CanceledAt         *time.Time    `json:"canceled_at,omitempty"`
	Usage              UsageResponse `json:"usage"`
}

type InvoiceResponse struct {
	InvoiceNumber  string     `json:"invoice_number"`
	TargetPlan     string     `json:"target_plan"`
	BillingCycle   string     `json:"billing_cycle"`
	Amount         int64      `json:"amount"`
	Status         string     `json:"status"`
	PaymentGateway *string    `json:"payment_gateway,omitempty"`
	PaymentToken   *string    `json:"payment_token,omitempty"`
	PaymentURL     *string    `json:"payment_url,omitempty"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
	ExpiredAt      *time.Time `json:"expired_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}
