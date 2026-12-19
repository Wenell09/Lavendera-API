package gateway

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Wenell09/lavendera-api/internal/models"
	"github.com/Wenell09/lavendera-api/internal/shared/apperror"
	"github.com/Wenell09/lavendera-api/internal/shared/config"
)

func TestMidtransVerifyWebhook(t *testing.T) {
	serverKey := "test-server-key"
	gw := NewMidtransGateway(config.MidtransConfig{ServerKey: serverKey, IsProduction: false})

	orderID := "INV-SUB-20261219-ABCD1234"
	statusCode := "200"
	grossAmount := "99000.00"
	hash := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	sig := hex.EncodeToString(hash[:])

	t.Run("valid settlement signature returns PAID event", func(t *testing.T) {
		payload, _ := json.Marshal(map[string]string{
			"order_id":           orderID,
			"status_code":        statusCode,
			"gross_amount":       grossAmount,
			"signature_key":      sig,
			"transaction_status": "settlement",
			"transaction_id":     "tx-123",
		})
		ev, err := gw.VerifyWebhook(context.Background(), payload)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ev.Status != models.InvoiceStatusPaid || ev.InvoiceNumber != orderID || ev.ExternalID != "tx-123" {
			t.Fatalf("unexpected event: %+v", ev)
		}
	})

	t.Run("invalid signature returns UnauthorizedError", func(t *testing.T) {
		payload, _ := json.Marshal(map[string]string{
			"order_id":           orderID,
			"status_code":        statusCode,
			"gross_amount":       grossAmount,
			"signature_key":      "invalid-signature",
			"transaction_status": "settlement",
		})
		_, err := gw.VerifyWebhook(context.Background(), payload)
		var unauth apperror.UnauthorizedError
		if !errors.As(err, &unauth) {
			t.Fatalf("expected UnauthorizedError, got %v", err)
		}
	})
}
