package gateway

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Wenell09/lavendera-api/internal/models"
	"github.com/Wenell09/lavendera-api/internal/shared/apperror"
	"github.com/Wenell09/lavendera-api/internal/shared/config"
)

const (
	midtransSandboxURL          = "https://app.sandbox.midtrans.com/snap/v1/transactions"
	midtransProductionURL       = "https://app.midtrans.com/snap/v1/transactions"
	midtransSandboxStatusURL    = "https://api.sandbox.midtrans.com/v2/%s/status"
	midtransProductionStatusURL = "https://api.midtrans.com/v2/%s/status"
)

type MidtransGateway struct {
	ServerKey    string
	IsProduction bool
	FinishURL    string
	HTTPClient   *http.Client
}

func NewMidtransGateway(cfg config.MidtransConfig) PaymentGateway {
	return &MidtransGateway{
		ServerKey:    cfg.ServerKey,
		IsProduction: cfg.IsProduction,
		FinishURL:    cfg.FinishURL,
		HTTPClient:   &http.Client{Timeout: 15 * time.Second},
	}
}

func (m *MidtransGateway) Name() string {
	return "midtrans"
}

func (m *MidtransGateway) CreateInvoice(ctx context.Context, req CreateInvoiceRequest) (*CreateInvoiceResult, error) {
	if m.ServerKey == "" {
		return nil, errors.New("MIDTRANS_SERVER_KEY is not configured")
	}

	endpoint := midtransSandboxURL
	if m.IsProduction {
		endpoint = midtransProductionURL
	}

	expiredAt := time.Now().Add(24 * time.Hour)
	payload := map[string]interface{}{
		"transaction_details": map[string]interface{}{
			"order_id":     req.InvoiceNumber,
			"gross_amount": req.Amount,
		},
		"item_details": []map[string]interface{}{
			{
				"id":       req.PlanName,
				"price":    req.Amount,
				"quantity": 1,
				"name":     fmt.Sprintf("Lavendera %s (%s)", req.PlanName, req.BillingCycle),
			},
		},
		"customer_details": map[string]interface{}{
			"first_name": req.CustomerName,
			"email":      req.CustomerEmail,
		},
		"expiry": map[string]interface{}{
			"unit":     "hours",
			"duration": 24,
		},
	}

	finishURL := req.CallbackURL
	if finishURL == "" {
		finishURL = m.FinishURL
	}
	if finishURL != "" {
		payload["callbacks"] = map[string]interface{}{
			"finish": finishURL,
		}
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	authToken := base64.StdEncoding.EncodeToString([]byte(m.ServerKey + ":"))
	httpReq.Header.Set("Authorization", "Basic "+authToken)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := m.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("midtrans snap error (%d): %s", resp.StatusCode, string(respBody))
	}

	var snapResp struct {
		Token       string `json:"token"`
		RedirectURL string `json:"redirect_url"`
	}
	if err := json.Unmarshal(respBody, &snapResp); err != nil {
		return nil, err
	}
	if snapResp.RedirectURL == "" {
		return nil, errors.New("midtrans snap returned empty redirect_url")
	}

	return &CreateInvoiceResult{
		ExternalID: snapResp.Token,
		PaymentURL: snapResp.RedirectURL,
		ExpiredAt:  expiredAt,
	}, nil
}

type midtransWebhookPayload struct {
	OrderID           string `json:"order_id"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	TransactionID     string `json:"transaction_id"`
}

func (m *MidtransGateway) VerifyWebhook(ctx context.Context, payload []byte) (*WebhookEvent, error) {
	if m.ServerKey == "" {
		return nil, errors.New("MIDTRANS_SERVER_KEY is not configured")
	}

	var notif midtransWebhookPayload
	if err := json.Unmarshal(payload, &notif); err != nil {
		return nil, apperror.ValidationError{Msg: "invalid webhook payload"}
	}
	if notif.OrderID == "" || notif.StatusCode == "" || notif.GrossAmount == "" || notif.SignatureKey == "" {
		return nil, apperror.ValidationError{Msg: "missing required webhook fields"}
	}

	// Midtrans signature: SHA512(order_id + status_code + gross_amount + ServerKey)
	raw := notif.OrderID + notif.StatusCode + notif.GrossAmount + m.ServerKey
	hash := sha512.Sum512([]byte(raw))
	expectedSig := hex.EncodeToString(hash[:])
	if !hmac.Equal([]byte(expectedSig), []byte(notif.SignatureKey)) {
		return nil, apperror.UnauthorizedError{Msg: "invalid webhook signature"}
	}

	status := mapMidtransStatus(notif.TransactionStatus, notif.FraudStatus)
	return &WebhookEvent{
		InvoiceNumber: notif.OrderID,
		ExternalID:    notif.TransactionID,
		Status:        status,
		PaidAt:        time.Now(),
	}, nil
}

func (m *MidtransGateway) CheckTransactionStatus(ctx context.Context, invoiceNumber string) (*WebhookEvent, error) {
	if m.ServerKey == "" {
		return nil, errors.New("MIDTRANS_SERVER_KEY is not configured")
	}

	endpointFmt := midtransSandboxStatusURL
	if m.IsProduction {
		endpointFmt = midtransProductionStatusURL
	}
	endpoint := fmt.Sprintf(endpointFmt, invoiceNumber)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	authToken := base64.StdEncoding.EncodeToString([]byte(m.ServerKey + ":"))
	httpReq.Header.Set("Authorization", "Basic "+authToken)
	httpReq.Header.Set("Accept", "application/json")

	resp, err := m.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("midtrans status error (%d): %s", resp.StatusCode, string(respBody))
	}

	var statusResp struct {
		StatusCode        string `json:"status_code"`
		OrderID           string `json:"order_id"`
		TransactionID     string `json:"transaction_id"`
		TransactionStatus string `json:"transaction_status"`
		FraudStatus       string `json:"fraud_status"`
		SettlementTime    string `json:"settlement_time"`
	}
	if err := json.Unmarshal(respBody, &statusResp); err != nil {
		return nil, err
	}
	// Midtrans /v2/{order_id}/status mengembalikan HTTP 200 dengan status_code "404" jika user belum memilih metode bayar di Snap.
	if statusResp.StatusCode == "404" || statusResp.TransactionStatus == "" {
		return nil, nil
	}

	paidAt := time.Now()
	if statusResp.SettlementTime != "" {
		if parsed, err := time.ParseInLocation("2006-01-02 15:04:05", statusResp.SettlementTime, time.Local); err == nil {
			paidAt = parsed
		}
	}

	orderID := statusResp.OrderID
	if orderID == "" {
		orderID = invoiceNumber
	}

	return &WebhookEvent{
		InvoiceNumber: orderID,
		ExternalID:    statusResp.TransactionID,
		Status:        mapMidtransStatus(statusResp.TransactionStatus, statusResp.FraudStatus),
		PaidAt:        paidAt,
	}, nil
}

func mapMidtransStatus(txStatus, fraudStatus string) string {
	switch txStatus {
	case "settlement":
		return models.InvoiceStatusPaid
	case "capture":
		if fraudStatus == "" || fraudStatus == "accept" {
			return models.InvoiceStatusPaid
		}
		return models.InvoiceStatusFailed
	case "expire":
		return models.InvoiceStatusExpired
	case "cancel", "deny", "failure":
		return models.InvoiceStatusFailed
	default:
		return models.InvoiceStatusPending
	}
}
