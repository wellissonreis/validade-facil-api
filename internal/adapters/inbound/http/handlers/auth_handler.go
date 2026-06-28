package handlers

import (
	"log/slog"
	"net/http"

	"validade-facil/backend/internal/adapters/inbound/http/middlewares"
	"validade-facil/backend/internal/core/services"
)

type AuthHandler struct{ service *services.AuthService }

func NewAuthHandler(service *services.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

type credentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var request credentialsRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, servicesValidationError())
		return
	}
	result, err := h.service.Register(r.Context(), request.Username, request.Password)
	if err != nil {
		if !services.IsDomainError(err) {
			slog.ErrorContext(r.Context(), "register failed", "error", err)
		}
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var request credentialsRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, servicesValidationError())
		return
	}
	result, err := h.service.Login(r.Context(), request.Username, request.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Logout(r.Context(), middlewares.BearerToken(r)); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := middlewares.UserFromContext(r.Context())
	if !ok {
		writeError(w, servicesUnauthorizedError())
		return
	}
	writeJSON(w, http.StatusOK, user)
}
