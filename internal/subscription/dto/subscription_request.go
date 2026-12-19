package dto

type UpgradeRequest struct {
	PlanCode     string `json:"plan_code" validate:"required"`
	BillingCycle string `json:"billing_cycle" validate:"required,oneof=MONTHLY YEARLY"`
}

type InvoiceFilter struct {
	Page  int `form:"page"`
	Limit int `form:"limit"`
}
