package domain

import "time"

type Product struct {
	ID         string       `json:"id"`
	Barcode    string       `json:"codigoBarras"`
	Name       string       `json:"nome"`
	Quantity   int          `json:"quantidade"`
	ValidUntil string       `json:"validade"`
	LotCode    string       `json:"lote,omitempty"`
	Lots       []ProductLot `json:"lotes"`
	ImageURL   string       `json:"imageUri,omitempty"`
	CreatedAt  time.Time    `json:"criadoEm"`
	UpdatedAt  time.Time    `json:"atualizadoEm"`
	ArchivedAt *time.Time   `json:"arquivadoEm,omitempty"`
}

type ProductLot struct {
	ID         string    `json:"id"`
	Code       string    `json:"codigo"`
	Quantity   int       `json:"quantidade"`
	ValidUntil string    `json:"validade"`
	CreatedAt  time.Time `json:"criadoEm"`
	UpdatedAt  time.Time `json:"atualizadoEm"`
}

type MovementType string

const (
	MovementEntry            MovementType = "entrada"
	MovementExit             MovementType = "saida"
	MovementAdjustment       MovementType = "ajuste"
	MovementExpiredRemoval   MovementType = "remocao_vencimento"
	MovementManualCorrection MovementType = "correcao_manual"
)

type StockMovement struct {
	ID                  string       `json:"id"`
	CreatedAt           time.Time    `json:"createdAt"`
	ProductID           string       `json:"productId"`
	ProductName         string       `json:"productName"`
	LotID               string       `json:"lotId,omitempty"`
	LotCode             string       `json:"lotCode,omitempty"`
	LotValidity         string       `json:"lotValidity,omitempty"`
	Quantity            int          `json:"quantity"`
	QuantityDelta       int          `json:"quantityDelta"`
	Type                MovementType `json:"type"`
	Reason              string       `json:"reason"`
	BalanceAfterProduct int          `json:"balanceAfterProduct"`
	BalanceAfterLot     *int         `json:"balanceAfterLot,omitempty"`
}

type StockPositionLot struct {
	LotID       string `json:"lotId"`
	LotCode     string `json:"lotCode"`
	ProductID   string `json:"productId"`
	ProductName string `json:"productName"`
	Quantity    int    `json:"quantity"`
	ValidUntil  string `json:"validUntil"`
	Status      string `json:"status"`
}

type StockPosition struct {
	ProductID   string             `json:"productId"`
	ProductName string             `json:"productName"`
	Barcode     string             `json:"barcode,omitempty"`
	ImageURL    string             `json:"imageUri,omitempty"`
	Quantity    int                `json:"quantity"`
	ValidUntil  string             `json:"validUntil"`
	Status      string             `json:"status"`
	Lots        []StockPositionLot `json:"lots"`
}

type StockComparison struct {
	CurrentBalance int             `json:"currentBalance"`
	Entries        int             `json:"entries"`
	Exits          int             `json:"exits"`
	FinalBalance   int             `json:"finalBalance"`
	Divergence     int             `json:"divergence"`
	Movements      []StockMovement `json:"movements"`
}

type ProductSummary struct {
	TotalProducts    int `json:"totalProducts"`
	TotalUnits       int `json:"totalUnits"`
	Expired          int `json:"expired"`
	ExpiringIn7Days  int `json:"expiringIn7Days"`
	ExpiringIn15Days int `json:"expiringIn15Days"`
	LowStock         int `json:"lowStock"`
}

type ProductFilter struct {
	Query   string
	Barcode string
}

type CreateProductInput struct {
	Barcode    string
	Name       string
	Quantity   int
	ValidUntil string
	LotCode    string
	ImageURL   string
}

type UpdateProductInput struct {
	Barcode    *string
	Name       *string
	Quantity   *int
	ValidUntil *string
	LotCode    *string
	ImageURL   *string
}

type StockEntryInput struct {
	Quantity   int
	ValidUntil string
	LotCode    string
	Reason     string
}

type StockOutputInput struct {
	Quantity int
	LotID    string
	Reason   string
}

type MovementFilter struct {
	ProductID string
	LotID     string
	StartDate string
	EndDate   string
}
