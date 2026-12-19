package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	PlanCodeFree       = "FREE"
	PlanCodePro        = "PRO"
	PlanCodeEnterprise = "ENTERPRISE"
)

// PlanLimits mendefinisikan kuota resource per paket (-1 berarti unlimited).
type PlanLimits struct {
	MaxOutlets       int `json:"max_outlets"`
	MaxUsers         int `json:"max_users"`
	MaxServices      int `json:"max_services"`
	MaxOrdersMonthly int `json:"max_orders_monthly"`
}

func (l PlanLimits) Value() (driver.Value, error) {
	return json.Marshal(l)
}

func (l *PlanLimits) Scan(value interface{}) error {
	return scanJSONB(value, l)
}

// PlanFeatures mendefinisikan akses fitur boolean per paket.
type PlanFeatures struct {
	FinancialReport     bool `json:"financial_report"`
	Discounts           bool `json:"discounts"`
	PublicOrder         bool `json:"public_order"`
	OutletPaymentMethod bool `json:"outlet_payment_method"`
	AuditLogs           bool `json:"audit_logs"`
	AutoNotifications   bool `json:"auto_notifications"`
}

func (f PlanFeatures) Value() (driver.Value, error) {
	return json.Marshal(f)
}

func (f *PlanFeatures) Scan(value interface{}) error {
	return scanJSONB(value, f)
}

func scanJSONB(value interface{}, target interface{}) error {
	if value == nil {
		return nil
	}
	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return errors.New("unsupported type for JSONB column")
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, target)
}

type Plan struct {
	ID           uuid.UUID    `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Code         string       `gorm:"uniqueIndex;not null"`
	Name         string       `gorm:"not null"`
	Description  *string
	PriceMonthly int64        `gorm:"not null;default:0"`
	PriceYearly  int64        `gorm:"not null;default:0"`
	Limits       PlanLimits   `gorm:"type:jsonb;not null;default:'{}'"`
	Features     PlanFeatures `gorm:"type:jsonb;not null;default:'{}'"`
	IsActive     bool         `gorm:"not null;default:true"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
