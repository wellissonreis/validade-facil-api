package ports

import (
	"context"

	"validade-facil/backend/internal/core/domain"
)

type ProductRepository interface {
	List(context.Context, string, domain.ProductFilter) ([]domain.Product, error)
	Summary(context.Context, string) (domain.ProductSummary, error)
	Get(context.Context, string, string) (domain.Product, error)
	Create(context.Context, string, domain.CreateProductInput) (domain.Product, error)
	Update(context.Context, string, string, domain.UpdateProductInput) (domain.Product, error)
	Archive(context.Context, string, string) error
	AddStock(context.Context, string, string, domain.StockEntryInput) (domain.Product, error)
	RemoveStock(context.Context, string, string, domain.StockOutputInput) (domain.Product, error)
	UpdateLotValidity(context.Context, string, string, string) error
	DiscardExpired(context.Context, string, string, string) error
	ListMovements(context.Context, string, domain.MovementFilter) ([]domain.StockMovement, error)
	CurrentBalance(context.Context, string, domain.MovementFilter) (int, error)
}
