package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	SubscriptionStatusTrial    = "TRIAL"
	SubscriptionStatusActive   = "ACTIVE"
	SubscriptionStatusPastDue  = "PAST_DUE"
	SubscriptionStatusCanceled = "CANCELED"
	SubscriptionStatusExpired  = "EXPIRED"

	BillingCycleMonthly = "MONTHLY"
	BillingCycleYearly  = "YEARLY"
)

type Subscription struct {
	ID                 uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	TenantID           uuid.UUID `gorm:"type:uuid;not null;uniqueIndex"`
	PlanID             uuid.UUID `gorm:"type:uuid;not null"`
	Status             string    `gorm:"not null;index"`
	BillingCycle       string    `gorm:"not null"`
	CurrentPeriodStart time.Time `gorm:"not null"`
	CurrentPeriodEnd   time.Time `gorm:"not null"`
	CanceledAt         *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
	Tenant             Tenant
	Plan               Plan
}
