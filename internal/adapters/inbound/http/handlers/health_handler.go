package handlers

import (
	"net/http"

	"validade-facil/backend/internal/config"
)

type HealthHandler struct {
	config config.Config
}

func NewHealthHandler(config config.Config) *HealthHandler {
	return &HealthHandler{config: config}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"env":    h.config.AppEnv,
	})
}
