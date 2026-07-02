//go:build integration
// +build integration

package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
)

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type envelope[T any] struct {
	Success bool   `json:"success"`
	Data    T      `json:"data,omitempty"`
	Error   any    `json:"error,omitempty"`
}

func TestGatewayAuthFlow(t *testing.T) {
	gatewayURL := os.Getenv("GATEWAY_URL")
	if gatewayURL == "" {
		t.Skip("GATEWAY_URL is not set")
	}

	client := &http.Client{}

	registerBody := map[string]any{
		"email":    "integration@example.com",
		"password": "password123",
	}
	registerResp := requestJSON(t, client, gatewayURL+"/auth/register", http.MethodPost, registerBody, nil)
	if registerResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected register 201, got %d", registerResp.StatusCode)
	}

	var registerEnvelope envelope[tokenResponse]
	decodeJSON(t, registerResp.Body, &registerEnvelope)
	if !registerEnvelope.Success {
		t.Fatalf("register failed: %+v", registerEnvelope.Error)
	}

	loginResp := requestJSON(t, client, gatewayURL+"/auth/login", http.MethodPost, registerBody, nil)
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("expected login 200, got %d", loginResp.StatusCode)
	}

	var loginEnvelope envelope[tokenResponse]
	decodeJSON(t, loginResp.Body, &loginEnvelope)
	if !loginEnvelope.Success {
		t.Fatalf("login failed: %+v", loginEnvelope.Error)
	}

	refreshBody := map[string]any{"refresh_token": loginEnvelope.Data.RefreshToken}
	refreshResp := requestJSON(t, client, gatewayURL+"/auth/refresh", http.MethodPost, refreshBody, nil)
	if refreshResp.StatusCode != http.StatusOK {
		t.Fatalf("expected refresh 200, got %d", refreshResp.StatusCode)
	}

	var refreshEnvelope envelope[tokenResponse]
	decodeJSON(t, refreshResp.Body, &refreshEnvelope)
	if !refreshEnvelope.Success {
		t.Fatalf("refresh failed: %+v", refreshEnvelope.Error)
	}

	logoutBody := map[string]any{"refresh_token": refreshEnvelope.Data.RefreshToken}
	logoutResp := requestJSON(t, client, gatewayURL+"/auth/logout", http.MethodPost, logoutBody, nil)
	if logoutResp.StatusCode != http.StatusOK {
		t.Fatalf("expected logout 200, got %d", logoutResp.StatusCode)
	}
}

func requestJSON(t *testing.T, client *http.Client, url, method string, body any, headers map[string]string) *http.Response {
	t.Helper()
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("failed to marshal body: %v", err)
		}
	}

	req, err := http.NewRequest(method, url, bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	return resp
}

func decodeJSON(t *testing.T, body io.ReadCloser, out any) {
	t.Helper()
	defer body.Close()
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(out); err != nil {
		t.Fatalf("failed to decode json: %v", err)
	}
}
