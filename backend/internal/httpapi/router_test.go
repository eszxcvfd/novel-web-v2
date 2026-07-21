package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eszxcvfd/novel-web-v2/backend/internal/catalog"
)

func TestHealthEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	recorder := httptest.NewRecorder()

	NewRouter(catalog.NewDemoCatalog()).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("expected JSON content type, got %q", contentType)
	}

	var response healthResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode health response: %v", err)
	}

	if response.Status != "ok" || response.Service != "novel-web-api" {
		t.Fatalf("unexpected health response: %+v", response)
	}
}

func TestOptionsRequestReturnsNoContent(t *testing.T) {
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/health", nil)
	recorder := httptest.NewRecorder()

	NewRouter(catalog.NewDemoCatalog()).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, recorder.Code)
	}
}

func TestListNovelsEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/novels?genre=romance", nil)
	recorder := httptest.NewRecorder()

	NewRouter(catalog.NewDemoCatalog()).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var response struct {
		Data []catalog.Novel `json:"data"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode catalog response: %v", err)
	}

	if len(response.Data) != 1 || response.Data[0].ID != "glass-crown" {
		t.Fatalf("unexpected catalog response: %+v", response.Data)
	}
}
