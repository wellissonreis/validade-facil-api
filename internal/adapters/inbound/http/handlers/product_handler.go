package handlers

import (
	"log/slog"
	"net/http"

	"validade-facil/backend/internal/adapters/inbound/http/middlewares"
	"validade-facil/backend/internal/core/domain"
	"validade-facil/backend/internal/core/services"
)

type ProductHandler struct{ service *services.ProductService }

func NewProductHandler(service *services.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

type createProductRequest struct {
	Barcode    string `json:"codigoBarras"`
	Name       string `json:"nome"`
	Quantity   int    `json:"quantidade"`
	ValidUntil string `json:"validade"`
	LotCode    string `json:"lote"`
	ImageURL   string `json:"imageUri"`
}
type updateProductRequest struct {
	Barcode    *string `json:"codigoBarras"`
	Name       *string `json:"nome"`
	Quantity   *int    `json:"quantidade"`
	ValidUntil *string `json:"validade"`
	LotCode    *string `json:"lote"`
	ImageURL   *string `json:"imageUri"`
}
type stockEntryRequest struct {
	Quantity   int    `json:"quantidade"`
	ValidUntil string `json:"validade"`
	LotCode    string `json:"lote"`
	Reason     string `json:"motivo"`
}
type stockOutputRequest struct {
	Quantity int    `json:"quantidade"`
	LotID    string `json:"lotId"`
	Reason   string `json:"motivo"`
}
type validityRequest struct {
	ValidUntil string `json:"validade"`
}
type discardRequest struct {
	LotID string `json:"lotId"`
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	products, err := h.service.ListProducts(r.Context(), user.ID, domain.ProductFilter{Query: r.URL.Query().Get("query"), Barcode: r.URL.Query().Get("barcode")})
	if err != nil {
		h.handleError(w, r, "list products", err)
		return
	}
	writeJSON(w, http.StatusOK, products)
}

func (h *ProductHandler) Summary(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	summary, err := h.service.ProductSummary(r.Context(), user.ID)
	if err != nil {
		h.handleError(w, r, "summarize products", err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	product, err := h.service.GetProduct(r.Context(), user.ID, r.PathValue("id"))
	if err != nil {
		h.handleError(w, r, "get product", err)
		return
	}
	writeJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	var request createProductRequest
	if decodeJSON(w, r, &request) != nil {
		writeError(w, servicesValidationError())
		return
	}
	product, err := h.service.CreateProduct(r.Context(), user.ID, domain.CreateProductInput{Barcode: request.Barcode, Name: request.Name, Quantity: request.Quantity, ValidUntil: request.ValidUntil, LotCode: request.LotCode, ImageURL: request.ImageURL})
	if err != nil {
		h.handleError(w, r, "create product", err)
		return
	}
	w.Header().Set("Location", "/products/"+product.ID)
	writeJSON(w, http.StatusCreated, product)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	var request updateProductRequest
	if decodeJSON(w, r, &request) != nil {
		writeError(w, servicesValidationError())
		return
	}
	product, err := h.service.UpdateProduct(r.Context(), user.ID, r.PathValue("id"), domain.UpdateProductInput{Barcode: request.Barcode, Name: request.Name, Quantity: request.Quantity, ValidUntil: request.ValidUntil, LotCode: request.LotCode, ImageURL: request.ImageURL})
	if err != nil {
		h.handleError(w, r, "update product", err)
		return
	}
	writeJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) Archive(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	if err := h.service.ArchiveProduct(r.Context(), user.ID, r.PathValue("id")); err != nil {
		h.handleError(w, r, "archive product", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ProductHandler) AddStock(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	var request stockEntryRequest
	if decodeJSON(w, r, &request) != nil {
		writeError(w, servicesValidationError())
		return
	}
	product, err := h.service.AddStock(r.Context(), user.ID, r.PathValue("id"), domain.StockEntryInput{Quantity: request.Quantity, ValidUntil: request.ValidUntil, LotCode: request.LotCode, Reason: request.Reason})
	if err != nil {
		h.handleError(w, r, "add stock", err)
		return
	}
	writeJSON(w, http.StatusCreated, product)
}

func (h *ProductHandler) RemoveStock(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	var request stockOutputRequest
	if decodeJSON(w, r, &request) != nil {
		writeError(w, servicesValidationError())
		return
	}
	product, err := h.service.RemoveStock(r.Context(), user.ID, r.PathValue("id"), domain.StockOutputInput{Quantity: request.Quantity, LotID: request.LotID, Reason: request.Reason})
	if err != nil {
		h.handleError(w, r, "remove stock", err)
		return
	}
	writeJSON(w, http.StatusCreated, product)
}

func (h *ProductHandler) UpdateLot(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	var request validityRequest
	if decodeJSON(w, r, &request) != nil {
		writeError(w, servicesValidationError())
		return
	}
	if err := h.service.UpdateLotValidity(r.Context(), user.ID, r.PathValue("id"), request.ValidUntil); err != nil {
		h.handleError(w, r, "update lot", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ProductHandler) DiscardExpired(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	var request discardRequest
	if decodeJSON(w, r, &request) != nil {
		writeError(w, servicesValidationError())
		return
	}
	if err := h.service.DiscardExpired(r.Context(), user.ID, r.PathValue("id"), request.LotID); err != nil {
		h.handleError(w, r, "discard expired", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ProductHandler) Movements(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	filter := movementFilter(r)
	items, err := h.service.ListMovements(r.Context(), user.ID, filter)
	if err != nil {
		h.handleError(w, r, "list movements", err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *ProductHandler) Positions(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	items, err := h.service.StockPositions(r.Context(), user.ID)
	if err != nil {
		h.handleError(w, r, "list positions", err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *ProductHandler) Comparison(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	item, err := h.service.StockComparison(r.Context(), user.ID, movementFilter(r))
	if err != nil {
		h.handleError(w, r, "compare stock", err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func movementFilter(r *http.Request) domain.MovementFilter {
	query := r.URL.Query()
	return domain.MovementFilter{ProductID: query.Get("productId"), LotID: query.Get("lotId"), StartDate: query.Get("startDate"), EndDate: query.Get("endDate")}
}
func requestUser(w http.ResponseWriter, r *http.Request) (domain.User, bool) {
	user, ok := middlewares.UserFromContext(r.Context())
	if !ok {
		writeError(w, servicesUnauthorizedError())
	}
	return user, ok
}
func (h *ProductHandler) handleError(w http.ResponseWriter, r *http.Request, operation string, err error) {
	if !services.IsDomainError(err) {
		slog.ErrorContext(r.Context(), operation+" failed", "error", err)
	}
	writeError(w, err)
}
