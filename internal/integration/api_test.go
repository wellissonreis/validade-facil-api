package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"validade-facil/backend/internal/adapters/inbound/http/handlers"
	"validade-facil/backend/internal/adapters/inbound/http/middlewares"
	"validade-facil/backend/internal/adapters/inbound/http/routes"
	postgresrepo "validade-facil/backend/internal/adapters/outbound/persistence/postgres"
	"validade-facil/backend/internal/config"
	"validade-facil/backend/internal/core/domain"
	"validade-facil/backend/internal/core/services"
	"validade-facil/backend/internal/database"
)

func TestInventoryFlow(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := database.Open(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := database.Ping(context.Background(), db); err != nil {
		t.Fatal(err)
	}

	productService := services.NewProductService(postgresrepo.NewProductRepository(db))
	authService := services.NewAuthService(postgresrepo.NewAuthRepository(db), time.Hour)
	uploadDir := t.TempDir()
	router := routes.NewRouter(routes.Dependencies{
		HealthHandler:  handlers.NewHealthHandler(config.Config{AppEnv: "test"}),
		AuthHandler:    handlers.NewAuthHandler(authService),
		ProductHandler: handlers.NewProductHandler(productService),
		ImageHandler:   handlers.NewImageHandler(productService, uploadDir, 1024*1024),
		Authenticate:   middlewares.Authentication(authService),
		UploadDir:      uploadDir,
	})
	server := httptest.NewServer(router)
	defer server.Close()

	username := fmt.Sprintf("integration-%d", time.Now().UnixNano())
	registerBody := map[string]any{"username": username, "password": "password123"}
	var auth domain.AuthResult
	doJSON(t, http.MethodPost, server.URL+"/auth/register", "", registerBody, http.StatusCreated, &auth)
	defer db.ExecContext(context.Background(), `DELETE FROM validade.users WHERE id=$1`, auth.User.ID)
	if auth.Token == "" {
		t.Fatal("registration returned an empty token")
	}
	var currentUser domain.User
	doJSON(t, http.MethodGet, server.URL+"/auth/me", auth.Token, nil, http.StatusOK, &currentUser)
	if currentUser.ID != auth.User.ID {
		t.Fatalf("unexpected current user: %#v", currentUser)
	}
	doJSON(t, http.MethodPost, server.URL+"/auth/logout", auth.Token, nil, http.StatusNoContent, nil)
	doJSON(t, http.MethodGet, server.URL+"/products", auth.Token, nil, http.StatusUnauthorized, nil)
	doJSON(t, http.MethodPost, server.URL+"/auth/login", "", registerBody, http.StatusOK, &auth)

	createBody := map[string]any{"codigoBarras": "789000000001", "nome": "Arroz", "quantidade": 10, "validade": "2027-01-31", "lote": "LOTE-A"}
	var product domain.Product
	doJSON(t, http.MethodPost, server.URL+"/products", auth.Token, createBody, http.StatusCreated, &product)
	if product.Quantity != 10 || len(product.Lots) != 1 {
		t.Fatalf("unexpected created product: %#v", product)
	}
	imageURL := uploadImage(t, server.URL+"/products/"+product.ID+"/image", auth.Token)
	response, err := http.Get(server.URL + imageURL)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected uploaded image status 200, got %d", response.StatusCode)
	}

	entryBody := map[string]any{"quantidade": 5, "validade": "2026-12-31", "lote": "LOTE-B"}
	doJSON(t, http.MethodPost, server.URL+"/products/"+product.ID+"/stock-entries", auth.Token, entryBody, http.StatusCreated, &product)
	if product.Quantity != 15 || len(product.Lots) != 2 {
		t.Fatalf("unexpected stock after entry: %#v", product)
	}

	outputBody := map[string]any{"quantidade": 7, "motivo": "Teste de saída FEFO"}
	doJSON(t, http.MethodPost, server.URL+"/products/"+product.ID+"/stock-outputs", auth.Token, outputBody, http.StatusCreated, &product)
	if product.Quantity != 8 || len(product.Lots) != 1 || product.Lots[0].Code != "LOTE-A" || product.Lots[0].Quantity != 8 {
		t.Fatalf("unexpected stock after output: %#v", product)
	}

	var summary domain.ProductSummary
	doJSON(t, http.MethodGet, server.URL+"/products/summary", auth.Token, nil, http.StatusOK, &summary)
	if summary.TotalProducts != 1 || summary.TotalUnits != 8 {
		t.Fatalf("unexpected summary: %#v", summary)
	}

	var comparison domain.StockComparison
	doJSON(t, http.MethodGet, server.URL+"/stock/comparison", auth.Token, nil, http.StatusOK, &comparison)
	if comparison.CurrentBalance != 8 || comparison.Entries != 15 || comparison.Exits != 7 || comparison.Divergence != 0 {
		t.Fatalf("unexpected comparison: %#v", comparison)
	}
}

func uploadImage(t *testing.T, url, token string) string {
	t.Helper()
	var payload bytes.Buffer
	writer := multipart.NewWriter(&payload)
	part, err := writer.CreateFormFile("image", "product.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = part.Write([]byte("\x89PNG\r\n\x1a\n")); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequest(http.MethodPost, url, &payload)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("upload expected 201, got %d", response.StatusCode)
	}
	var result struct {
		ImageURL string `json:"imageUri"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.ImageURL == "" {
		t.Fatal("upload returned an empty URL")
	}
	return result.ImageURL
}

func doJSON(t *testing.T, method, url, token string, body any, expected int, destination any) {
	t.Helper()
	var payload bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&payload).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	request, err := http.NewRequest(method, url, &payload)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != expected {
		var errorBody any
		_ = json.NewDecoder(response.Body).Decode(&errorBody)
		t.Fatalf("%s %s: expected %d, got %d: %#v", method, url, expected, response.StatusCode, errorBody)
	}
	if destination != nil {
		if err := json.NewDecoder(response.Body).Decode(destination); err != nil {
			t.Fatal(err)
		}
	}
}
