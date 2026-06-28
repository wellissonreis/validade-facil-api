package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"validade-facil/backend/internal/core/services"
)

func TestProductHandlerRequiresAuthenticatedUser(t *testing.T) {
	handler := NewProductHandler((*services.ProductService)(nil))
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	res := httptest.NewRecorder()
	handler.List(res, req)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", res.Code)
	}
	if !strings.Contains(res.Body.String(), `"code":"unauthorized"`) {
		t.Fatalf("unexpected body: %s", res.Body.String())
	}
}
