package services

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"bellaboutique/models"
)

var mpHTTPClient = &http.Client{Timeout: 15 * time.Second}

type MPItem struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	CurrencyID  string  `json:"currency_id"`
}

type MPPayer struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type MPBackURLs struct {
	Success string `json:"success"`
	Failure string `json:"failure"`
	Pending string `json:"pending"`
}

type MPPreferenceRequest struct {
	Items             []MPItem   `json:"items"`
	Payer             MPPayer    `json:"payer,omitempty"`
	BackURLs          MPBackURLs `json:"back_urls,omitempty"`
	AutoReturn        string     `json:"auto_return,omitempty"`
	ExternalReference string     `json:"external_reference"`
	NotificationURL   string     `json:"notification_url,omitempty"`
}

type MPPreferenceResponse struct {
	ID               string `json:"id"`
	InitPoint        string `json:"init_point"`
	SandboxInitPoint string `json:"sandbox_init_point"`
}

type MPPaymentResponse struct {
	ID                int64   `json:"id"`
	Status            string  `json:"status"`
	StatusDetail      string  `json:"status_detail"`
	ExternalReference string  `json:"external_reference"`
	TransactionAmount float64 `json:"transaction_amount"`
	CurrencyID        string  `json:"currency_id"`
}

func CreateMPPreference(order *models.Order, items []models.OrderItem, accessToken, frontendURL, backendURL string) (*MPPreferenceResponse, error) {
	mpItems := make([]MPItem, 0, len(items)+1)
	for _, item := range items {
		mpItems = append(mpItems, MPItem{
			ID:          fmt.Sprintf("%d", item.ProductID),
			Title:       item.ProductName,
			Description: fmt.Sprintf("Talle: %s | Color: %s", item.Size, item.Color),
			Quantity:    item.Quantity,
			UnitPrice:   item.Price,
			CurrencyID:  "ARS",
		})
	}
	if order.ShippingCost > 0 {
		mpItems = append(mpItems, MPItem{
			ID: "envio", Title: "Costo de Envio",
			Quantity: 1, UnitPrice: order.ShippingCost, CurrencyID: "ARS",
		})
	}

	orderRef := fmt.Sprintf("%d", order.ID)
	prefReq := MPPreferenceRequest{
		Items:             mpItems,
		ExternalReference: orderRef,
	}

	// back_urls y auto_return solo funcionan con URLs publicas (no localhost)
	if frontendURL != "" && !strings.Contains(frontendURL, "localhost") {
		cleanFrontend := strings.TrimRight(frontendURL, "/")
		prefReq.BackURLs = MPBackURLs{
			Success: cleanFrontend + "/pago/exitoso?order=" + orderRef,
			Failure: cleanFrontend + "/pago/fallido?order=" + orderRef,
			Pending: cleanFrontend + "/pago/pendiente?order=" + orderRef,
		}
		prefReq.AutoReturn = "approved"
	}

	if backendURL != "" && !strings.Contains(backendURL, "localhost") {
		prefReq.NotificationURL = strings.TrimRight(backendURL, "/") + "/api/payments/webhook"
	}

	body, err := json.Marshal(prefReq)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", "https://api.mercadopago.com/checkout/preferences", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := mpHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("error MercadoPago (%d): %s", resp.StatusCode, string(respBody))
	}

	var prefResp MPPreferenceResponse
	if err := json.Unmarshal(respBody, &prefResp); err != nil {
		return nil, err
	}
	return &prefResp, nil
}

func GetMPPayment(paymentID, accessToken string) (*MPPaymentResponse, error) {
	if strings.TrimSpace(paymentID) == "" {
		return nil, fmt.Errorf("paymentID vacio")
	}
	endpoint := fmt.Sprintf("https://api.mercadopago.com/v1/payments/%s", url.PathEscape(paymentID))
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := mpHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("error al consultar pago en MercadoPago (%d): %s", resp.StatusCode, string(respBody))
	}

	var payment MPPaymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&payment); err != nil {
		return nil, fmt.Errorf("error al decodificar respuesta de MercadoPago: %w", err)
	}
	return &payment, nil
}

// VerifyMPWebhookSignature validates MercadoPago's x-signature HMAC-SHA256 header.
func VerifyMPWebhookSignature(xSignature, xRequestID, dataID, secret string) bool {
	if secret == "" || dataID == "" || xSignature == "" {
		return false
	}

	var ts, v1 string
	for _, part := range strings.Split(xSignature, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.TrimSpace(kv[0])
		v := strings.TrimSpace(kv[1])
		switch k {
		case "ts":
			ts = v
		case "v1":
			v1 = v
		}
	}

	if ts == "" || v1 == "" {
		return false
	}

	var manifest strings.Builder
	manifest.WriteString("id:")
	manifest.WriteString(strings.ToLower(dataID))
	manifest.WriteString(";")
	if xRequestID != "" {
		manifest.WriteString("request-id:")
		manifest.WriteString(xRequestID)
		manifest.WriteString(";")
	}
	manifest.WriteString("ts:")
	manifest.WriteString(ts)
	manifest.WriteString(";")

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(manifest.String()))
	expected := mac.Sum(nil)

	sigBytes, err := hex.DecodeString(strings.ToLower(v1))
	if err != nil {
		return false
	}
	return hmac.Equal(expected, sigBytes)
}
