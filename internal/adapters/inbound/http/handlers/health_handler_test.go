package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"validade-facil/backend/internal/config"
)

func TestHealthHandler(t *testing.T) {
	handler := NewHealthHandler(config.Config{AppEnv: "test"})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	res := httptest.NewRecorder()

	handler.Health(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}

	if !strings.Contains(res.Body.String(), `"status":"ok"`) {
		t.Fatalf("expected health response body, got %s", res.Body.String())
	}
}
