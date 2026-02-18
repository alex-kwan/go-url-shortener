package http

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-url-shortener/internal/service"
)

func TestHealthz(t *testing.T) {
	router := NewRouter(service.NewInMemoryURLService())
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestShortenAndRedirect(t *testing.T) {
	router := NewRouter(service.NewInMemoryURLService())
	payload := map[string]string{"url": "https://example.com/path"}
	body, _ := json.Marshal(payload)

	shortenReq := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", bytes.NewReader(body))
	shortenReq.Header.Set("Content-Type", "application/json")
	shortenReq.Host = "localhost:8080"
	shortenRec := httptest.NewRecorder()

	router.ServeHTTP(shortenRec, shortenReq)

	if shortenRec.Code != http.StatusCreated {
		t.Fatalf("expected %d, got %d", http.StatusCreated, shortenRec.Code)
	}

	respBody, _ := io.ReadAll(shortenRec.Result().Body)
	var payloadResp struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(respBody, &payloadResp)
	if payloadResp.Code == "" {
		t.Fatal("expected code in response")
	}

	redirectReq := httptest.NewRequest(http.MethodGet, "/"+payloadResp.Code, nil)
	redirectRec := httptest.NewRecorder()
	router.ServeHTTP(redirectRec, redirectReq)

	if redirectRec.Code != http.StatusFound {
		t.Fatalf("expected %d, got %d", http.StatusFound, redirectRec.Code)
	}
}
