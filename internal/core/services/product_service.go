package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"validade-facil/backend/internal/core/domain"
	"validade-facil/backend/internal/core/ports"
)

type ProductService struct {
	repository ports.ProductRepository
}

func NewProductService(repository ports.ProductRepository) *ProductService {
	return &ProductService{repository: repository}
}

func (s *ProductService) ListProducts(ctx context.Context, userID string, filter domain.ProductFilter) ([]domain.Product, error) {
	filter.Query = strings.TrimSpace(filter.Query)
	filter.Barcode = strings.TrimSpace(filter.Barcode)
	return s.repository.List(ctx, userID, filter)
}

func (s *ProductService) ProductSummary(ctx context.Context, userID string) (domain.ProductSummary, error) {
	return s.repository.Summary(ctx, userID)
}

func (s *ProductService) GetProduct(ctx context.Context, userID, productID string) (domain.Product, error) {
	return s.repository.Get(ctx, userID, productID)
}

func (s *ProductService) CreateProduct(ctx context.Context, userID string, input domain.CreateProductInput) (domain.Product, error) {
	input.Barcode = strings.TrimSpace(input.Barcode)
	input.Name = strings.TrimSpace(input.Name)
	input.LotCode = strings.TrimSpace(input.LotCode)
	if input.Barcode == "" || input.Name == "" || input.Quantity < 0 || !validDate(input.ValidUntil) {
		return domain.Product{}, domain.ErrValidation
	}
	return s.repository.Create(ctx, userID, input)
}

func (s *ProductService) UpdateProduct(ctx context.Context, userID, productID string, input domain.UpdateProductInput) (domain.Product, error) {
	if input.Barcode != nil {
		value := strings.TrimSpace(*input.Barcode)
		if value == "" {
			return domain.Product{}, domain.ErrValidation
		}
		input.Barcode = &value
	}
	if input.Name != nil {
		value := strings.TrimSpace(*input.Name)
		if value == "" {
			return domain.Product{}, domain.ErrValidation
		}
		input.Name = &value
	}
	if input.Quantity != nil && *input.Quantity < 0 {
		return domain.Product{}, domain.ErrValidation
	}
	if input.ValidUntil != nil && !validDate(*input.ValidUntil) {
		return domain.Product{}, domain.ErrValidation
	}
	if input.LotCode != nil {
		value := strings.TrimSpace(*input.LotCode)
		input.LotCode = &value
	}
	return s.repository.Update(ctx, userID, productID, input)
}

func (s *ProductService) ArchiveProduct(ctx context.Context, userID, productID string) error {
	return s.repository.Archive(ctx, userID, productID)
}

func (s *ProductService) AddStock(ctx context.Context, userID, productID string, input domain.StockEntryInput) (domain.Product, error) {
	input.LotCode = strings.TrimSpace(input.LotCode)
	input.Reason = strings.TrimSpace(input.Reason)
	if input.Quantity <= 0 || !validDate(input.ValidUntil) {
		return domain.Product{}, domain.ErrValidation
	}
	if input.Reason == "" {
		input.Reason = "Entrada rápida de estoque"
	}
	return s.repository.AddStock(ctx, userID, productID, input)
}

func (s *ProductService) RemoveStock(ctx context.Context, userID, productID string, input domain.StockOutputInput) (domain.Product, error) {
	input.Reason = strings.TrimSpace(input.Reason)
	if input.Quantity <= 0 {
		return domain.Product{}, domain.ErrValidation
	}
	if input.Reason == "" {
		input.Reason = "Saída rápida de estoque"
	}
	return s.repository.RemoveStock(ctx, userID, productID, input)
}

func (s *ProductService) UpdateLotValidity(ctx context.Context, userID, lotID, validity string) error {
	if !validDate(validity) {
		return domain.ErrValidation
	}
	return s.repository.UpdateLotValidity(ctx, userID, lotID, validity)
}

func (s *ProductService) DiscardExpired(ctx context.Context, userID, productID, lotID string) error {
	return s.repository.DiscardExpired(ctx, userID, productID, lotID)
}

func (s *ProductService) ListMovements(ctx context.Context, userID string, filter domain.MovementFilter) ([]domain.StockMovement, error) {
	if (filter.StartDate != "" && !validDate(filter.StartDate)) || (filter.EndDate != "" && !validDate(filter.EndDate)) {
		return nil, domain.ErrValidation
	}
	return s.repository.ListMovements(ctx, userID, filter)
}

func (s *ProductService) StockPositions(ctx context.Context, userID string) ([]domain.StockPosition, error) {
	products, err := s.repository.List(ctx, userID, domain.ProductFilter{})
	if err != nil {
		return nil, err
	}
	positions := make([]domain.StockPosition, 0, len(products))
	for _, product := range products {
		lots := make([]domain.StockPositionLot, 0, len(product.Lots))
		for _, lot := range product.Lots {
			lots = append(lots, domain.StockPositionLot{LotID: lot.ID, LotCode: lot.Code, ProductID: product.ID, ProductName: product.Name, Quantity: lot.Quantity, ValidUntil: lot.ValidUntil, Status: stockStatus(lot.Quantity, lot.ValidUntil)})
		}
		positions = append(positions, domain.StockPosition{ProductID: product.ID, ProductName: product.Name, Barcode: product.Barcode, ImageURL: product.ImageURL, Quantity: product.Quantity, ValidUntil: product.ValidUntil, Status: stockStatus(product.Quantity, product.ValidUntil), Lots: lots})
	}
	return positions, nil
}

func (s *ProductService) StockComparison(ctx context.Context, userID string, filter domain.MovementFilter) (domain.StockComparison, error) {
	movements, err := s.ListMovements(ctx, userID, filter)
	if err != nil {
		return domain.StockComparison{}, err
	}
	current, err := s.repository.CurrentBalance(ctx, userID, filter)
	if err != nil {
		return domain.StockComparison{}, err
	}
	result := domain.StockComparison{CurrentBalance: current, Movements: movements}
	for _, movement := range movements {
		if movement.QuantityDelta > 0 {
			result.Entries += movement.QuantityDelta
		} else {
			result.Exits -= movement.QuantityDelta
		}
	}
	result.FinalBalance = result.Entries - result.Exits
	result.Divergence = result.CurrentBalance - result.FinalBalance
	return result, nil
}

func validDate(value string) bool {
	if value == "" {
		return false
	}
	parsed, err := time.Parse("2006-01-02", value)
	return err == nil && parsed.Format("2006-01-02") == value
}

func stockStatus(quantity int, validity string) string {
	if quantity <= 0 {
		return "sem_estoque"
	}
	date, err := time.Parse("2006-01-02", validity)
	if err != nil {
		return "disponivel"
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if date.Before(today) {
		return "vencido"
	}
	if date.Sub(today) <= 7*24*time.Hour {
		return "proximo"
	}
	return "disponivel"
}

func IsDomainError(err error) bool {
	return errors.Is(err, domain.ErrConflict) || errors.Is(err, domain.ErrForbidden) || errors.Is(err, domain.ErrInsufficientStock) || errors.Is(err, domain.ErrInvalidCredentials) || errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrUnauthorized) || errors.Is(err, domain.ErrValidation)
}
