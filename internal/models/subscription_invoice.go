package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	InvoiceStatusPending = "PENDING"
	InvoiceStatusPaid    = "PAID"
	InvoiceStatusFailed  = "FAILED"
	InvoiceStatusExpired = "EXPIRED"
)

type SubscriptionInvoice struct {
	ID             uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	TenantID       uuid.UUID `gorm:"type:uuid;not null;index"`
	SubscriptionID uuid.UUID `gorm:"type:uuid;not null;index"`
	TargetPlanID   uuid.UUID `gorm:"type:uuid;not null"`
	InvoiceNumber  string    `gorm:"uniqueIndex;not null"`
	BillingCycle   string    `gorm:"not null"`
	Amount         int64     `gorm:"not null"`
	Status         string    `gorm:"not null;index"`
	PaymentGateway *string
	ExternalID     *string
	PaymentURL     *string
	PaidAt         *time.Time
	ExpiredAt      *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Tenant         Tenant
	Subscription   Subscription
	TargetPlan     Plan `gorm:"foreignKey:TargetPlanID"`
}
