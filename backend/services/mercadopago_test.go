package services

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
)

func signMPManifest(id, reqID, ts, secret string) string {
	manifest := fmt.Sprintf("id:%s;request-id:%s;ts:%s;", id, reqID, ts)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(manifest))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyMPWebhookSignature(t *testing.T) {
	secret := "super-webhook-secret-123"
	dataID := "987654321"
	reqID := "req-abc-123"
	ts := "1700000000"
	validSig := signMPManifest(dataID, reqID, ts, secret)
	xSig := fmt.Sprintf("ts=%s,v1=%s", ts, validSig)

	t.Run("valid signature", func(t *testing.T) {
		if !VerifyMPWebhookSignature(xSig, reqID, dataID, secret) {
			t.Fatalf("expected valid signature to pass")
		}
	})

	t.Run("tampered dataID", func(t *testing.T) {
		if VerifyMPWebhookSignature(xSig, reqID, "111111111", secret) {
			t.Fatalf("expected tampered dataID to fail")
		}
	})

	t.Run("wrong secret", func(t *testing.T) {
		if VerifyMPWebhookSignature(xSig, reqID, dataID, "wrong-secret") {
			t.Fatalf("expected wrong secret to fail")
		}
	})

	t.Run("malformed header", func(t *testing.T) {
		if VerifyMPWebhookSignature("bad-header", reqID, dataID, secret) {
			t.Fatalf("expected malformed header to fail")
		}
		if VerifyMPWebhookSignature("ts=123,v1=not-hex", reqID, dataID, secret) {
			t.Fatalf("expected non-hex v1 to fail")
		}
		if VerifyMPWebhookSignature("", reqID, dataID, secret) {
			t.Fatalf("expected empty header to fail")
		}
	})
}
