package models

import (
	"testing"
)

func TestPlanJSONBValueAndScan(t *testing.T) {
	limits := PlanLimits{
		MaxOutlets:       5,
		MaxUsers:         15,
		MaxServices:      -1,
		MaxOrdersMonthly: -1,
	}
	val, err := limits.Value()
	if err != nil {
		t.Fatalf("PlanLimits.Value() unexpected error: %v", err)
	}

	var decodedLimits PlanLimits
	if err := decodedLimits.Scan(val); err != nil {
		t.Fatalf("PlanLimits.Scan() unexpected error: %v", err)
	}
	if decodedLimits != limits {
		t.Fatalf("PlanLimits mismatch: got %+v, want %+v", decodedLimits, limits)
	}

	features := PlanFeatures{
		FinancialReport:     true,
		Discounts:           true,
		PublicOrder:         true,
		OutletPaymentMethod: true,
		AuditLogs:           false,
		AutoNotifications:   true,
	}
	fVal, err := features.Value()
	if err != nil {
		t.Fatalf("PlanFeatures.Value() unexpected error: %v", err)
	}

	var decodedFeatures PlanFeatures
	if err := decodedFeatures.Scan(fVal); err != nil {
		t.Fatalf("PlanFeatures.Scan() unexpected error: %v", err)
	}
	if decodedFeatures != features {
		t.Fatalf("PlanFeatures mismatch: got %+v, want %+v", decodedFeatures, features)
	}
}
