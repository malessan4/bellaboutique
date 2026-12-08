package services

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

var cloudinaryHTTPClient = &http.Client{Timeout: 30 * time.Second}

// SignCloudinaryParams computes Cloudinary's SHA-1 signature over sorted non-empty parameters.
func SignCloudinaryParams(params map[string]string, apiSecret string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if v != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}

	payload := strings.Join(parts, "&") + apiSecret
	sum := sha1.Sum([]byte(payload))
	return hex.EncodeToString(sum[:])
}

// OptimizeCloudinaryURL injects f_auto,q_auto right after /image/upload/ when absent.
func OptimizeCloudinaryURL(secureURL string) string {
	const marker = "/image/upload/"
	idx := strings.Index(secureURL, marker)
	if idx == -1 {
		return secureURL
	}
	prefix := secureURL[:idx+len(marker)]
	rest := secureURL[idx+len(marker):]
	if strings.HasPrefix(rest, "f_auto,q_auto/") || strings.Contains(rest, "f_auto") {
		return secureURL
	}
	return prefix + "f_auto,q_auto/" + rest
}

// ExtractCloudinaryPublicID extracts the Cloudinary public_id from a delivery URL.
func ExtractCloudinaryPublicID(imageURL, cloudName string) string {
	if cloudName == "" || imageURL == "" {
		return ""
	}
	prefix := fmt.Sprintf("https://res.cloudinary.com/%s/image/upload/", cloudName)
	if !strings.HasPrefix(imageURL, prefix) {
		return ""
	}
	rest := strings.TrimPrefix(imageURL, prefix)
	if qIdx := strings.IndexAny(rest, "?#"); qIdx != -1 {
		rest = rest[:qIdx]
	}

	segments := strings.Split(rest, "/")
	start := 0
	for start < len(segments) {
		seg := segments[start]
		if seg == "" {
			start++
			continue
		}
		if len(seg) > 1 && seg[0] == 'v' && isDigits(seg[1:]) {
			start++
			break
		}
		if strings.Contains(seg, ",") || strings.HasPrefix(seg, "f_") || strings.HasPrefix(seg, "q_") || strings.HasPrefix(seg, "w_") || strings.HasPrefix(seg, "h_") || strings.HasPrefix(seg, "c_") {
			start++
			continue
		}
		break
	}

	if start >= len(segments) {
		return ""
	}
	joined := strings.Join(segments[start:], "/")
	if dot := strings.LastIndex(joined, "."); dot != -1 {
		if slash := strings.LastIndex(joined, "/"); dot > slash {
			joined = joined[:dot]
		}
	}
	return joined
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// UploadToCloudinary uploads raw image bytes to Cloudinary and returns an optimized HTTPS URL.
func UploadToCloudinary(fileBytes []byte, filename, cloudName, apiKey, apiSecret, folder string) (string, error) {
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	signParams := map[string]string{
		"timestamp": ts,
	}
	if folder != "" {
		signParams["folder"] = folder
	}
	sig := SignCloudinaryParams(signParams, apiSecret)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(fileBytes); err != nil {
		return "", err
	}
	_ = writer.WriteField("api_key", apiKey)
	_ = writer.WriteField("timestamp", ts)
	_ = writer.WriteField("signature", sig)
	if folder != "" {
		_ = writer.WriteField("folder", folder)
	}
	if err := writer.Close(); err != nil {
		return "", err
	}

	endpoint := fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/image/upload", cloudName)
	req, err := http.NewRequest(http.MethodPost, endpoint, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := cloudinaryHTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("cloudinary error (%d): %s", resp.StatusCode, string(respBytes))
	}

	var result struct {
		SecureURL string `json:"secure_url"`
	}
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return "", err
	}
	if result.SecureURL == "" {
		return "", fmt.Errorf("cloudinary no devolvio secure_url")
	}
	return OptimizeCloudinaryURL(result.SecureURL), nil
}

// DeleteFromCloudinary removes an image from Cloudinary by public_id.
func DeleteFromCloudinary(publicID, cloudName, apiKey, apiSecret string) error {
	if publicID == "" || cloudName == "" {
		return nil
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	sig := SignCloudinaryParams(map[string]string{
		"public_id": publicID,
		"timestamp": ts,
	}, apiSecret)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("public_id", publicID)
	_ = writer.WriteField("api_key", apiKey)
	_ = writer.WriteField("timestamp", ts)
	_ = writer.WriteField("signature", sig)
	if err := writer.Close(); err != nil {
		return err
	}

	endpoint := fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/image/destroy", cloudName)
	req, err := http.NewRequest(http.MethodPost, endpoint, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := cloudinaryHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("cloudinary destroy error (%d): %s", resp.StatusCode, string(respBytes))
	}
	return nil
}
