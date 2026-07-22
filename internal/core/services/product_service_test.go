package services

import (
	"context"
	"testing"
	"time"

	"validade-facil/backend/internal/core/domain"
)

type productRepositoryStub struct {
	products []domain.Product
	created  domain.CreateProductInput
}

func TestStockStatusDoesNotExpireToday(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	if status := stockStatus(1, today); status == "vencido" {
		t.Fatalf("product expiring today must not be marked expired")
	}
}

func (s *productRepositoryStub) List(context.Context, string, domain.ProductFilter) ([]domain.Product, error) {
	return s.products, nil
}
func (s *productRepositoryStub) Summary(context.Context, string) (domain.ProductSummary, error) {
	return domain.ProductSummary{TotalProducts: len(s.products)}, nil
}
func (s *productRepositoryStub) Get(context.Context, string, string) (domain.Product, error) {
	return domain.Product{}, nil
}
func (s *productRepositoryStub) Create(_ context.Context, _ string, input domain.CreateProductInput) (domain.Product, error) {
	s.created = input
	return domain.Product{Name: input.Name}, nil
}
func (s *productRepositoryStub) Update(context.Context, string, string, domain.UpdateProductInput) (domain.Product, error) {
	return domain.Product{}, nil
}
func (s *productRepositoryStub) Archive(context.Context, string, string) error { return nil }
func (s *productRepositoryStub) AddStock(context.Context, string, string, domain.StockEntryInput) (domain.Product, error) {
	return domain.Product{}, nil
}
func (s *productRepositoryStub) RemoveStock(context.Context, string, string, domain.StockOutputInput) (domain.Product, error) {
	return domain.Product{}, nil
}
func (s *productRepositoryStub) UpdateLotValidity(context.Context, string, string, string) error {
	return nil
}
func (s *productRepositoryStub) DiscardExpired(context.Context, string, string, string) error {
	return nil
}
func (s *productRepositoryStub) ListMovements(context.Context, string, domain.MovementFilter) ([]domain.StockMovement, error) {
	return []domain.StockMovement{}, nil
}
func (s *productRepositoryStub) CurrentBalance(context.Context, string, domain.MovementFilter) (int, error) {
	return 0, nil
}

func TestProductServiceListProducts(t *testing.T) {
	repository := &productRepositoryStub{products: []domain.Product{{ID: "product-1", Name: "Arroz"}}}
	service := NewProductService(repository)
	products, err := service.ListProducts(context.Background(), "user-1", domain.ProductFilter{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(products) != 1 {
		t.Fatalf("expected 1 product, got %d", len(products))
	}
}

func TestCreateProductValidatesAndNormalizes(t *testing.T) {
	repository := &productRepositoryStub{}
	service := NewProductService(repository)
	_, err := service.CreateProduct(context.Background(), "user-1", domain.CreateProductInput{Barcode: " 789 ", Name: " Arroz ", ValidUntil: "2027-01-31"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if repository.created.Barcode != "789" || repository.created.Name != "Arroz" {
		t.Fatalf("input was not normalized: %#v", repository.created)
	}
	_, err = service.CreateProduct(context.Background(), "user-1", domain.CreateProductInput{Name: "", ValidUntil: "31/01/2027"})
	if err != domain.ErrValidation {
		t.Fatalf("expected validation error, got %v", err)
	}
}
