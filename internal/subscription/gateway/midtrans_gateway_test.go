package gateway

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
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

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestMidtransCreateInvoiceIncludesCallbackURL(t *testing.T) {
	var captured map[string]interface{}
	gw := &MidtransGateway{
		ServerKey: "test-server-key",
		FinishURL: "https://app.lavendera.id/subscription/finish",
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				body, _ := io.ReadAll(r.Body)
				_ = json.Unmarshal(body, &captured)
				return &http.Response{
					StatusCode: http.StatusCreated,
					Body:       io.NopCloser(strings.NewReader(`{"token":"snap-123","redirect_url":"https://app.sandbox.midtrans.com/snap/v2/vtweb/snap-123"}`)),
					Header:     make(http.Header),
				}, nil
			}),
		},
	}

	res, err := gw.CreateInvoice(context.Background(), CreateInvoiceRequest{
		InvoiceNumber: "INV-SUB-1",
		Amount:        99000,
		CustomerName:  "Test",
		CustomerEmail: "test@example.com",
		PlanName:      "Pro",
		BillingCycle:  "MONTHLY",
		CallbackURL:   "lavendera://subscription/finish",
	})
	if err != nil {
		t.Fatalf("CreateInvoice failed: %v", err)
	}
	if res.ExternalID != "snap-123" || res.PaymentURL == "" {
		t.Fatalf("unexpected CreateInvoice result: %+v", res)
	}
	callbacks, ok := captured["callbacks"].(map[string]interface{})
	if !ok || callbacks["finish"] != "lavendera://subscription/finish" {
		t.Fatalf("expected callbacks.finish to use request CallbackURL, got %v", captured["callbacks"])
	}
}
