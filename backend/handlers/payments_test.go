package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"bellaboutique/config"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestDemoSimulateDisabledInProduction(t *testing.T) {
	h := NewPaymentHandler(nil, &config.Config{DemoMode: false})
	r := gin.New()
	r.POST("/api/payments/demo-simulate", h.DemoSimulate)

	body := bytes.NewBufferString(`{"order_id":1,"public_token":"abc","outcome":"approved"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/payments/demo-simulate", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when DemoMode is false, got %d", w.Code)
	}
}

func TestDemoSimulateInvalidOutcome(t *testing.T) {
	h := NewPaymentHandler(nil, &config.Config{DemoMode: true})
	r := gin.New()
	r.POST("/api/payments/demo-simulate", h.DemoSimulate)

	body := bytes.NewBufferString(`{"order_id":1,"public_token":"abc","outcome":"hacked"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/payments/demo-simulate", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid outcome, got %d", w.Code)
	}
}
