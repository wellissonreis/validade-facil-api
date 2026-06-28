package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"validade-facil/backend/internal/core/domain"
	"validade-facil/backend/internal/core/services"
)

type ImageHandler struct {
	service   *services.ProductService
	uploadDir string
	maxBytes  int64
}

func NewImageHandler(service *services.ProductService, uploadDir string, maxBytes int64) *ImageHandler {
	return &ImageHandler{service: service, uploadDir: uploadDir, maxBytes: maxBytes}
}

func (h *ImageHandler) Upload(w http.ResponseWriter, r *http.Request) {
	user, ok := requestUser(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, h.maxBytes+1024*1024)
	if err := r.ParseMultipartForm(h.maxBytes); err != nil {
		writeError(w, domain.ErrValidation)
		return
	}
	file, _, err := r.FormFile("image")
	if err != nil {
		writeError(w, domain.ErrValidation)
		return
	}
	defer file.Close()
	header := make([]byte, 512)
	n, err := io.ReadFull(file, header)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		writeError(w, domain.ErrValidation)
		return
	}
	header = header[:n]
	extension, ok := imageExtension(http.DetectContentType(header))
	if !ok {
		writeError(w, domain.ErrValidation)
		return
	}
	if err := os.MkdirAll(h.uploadDir, 0750); err != nil {
		slog.ErrorContext(r.Context(), "create upload directory failed", "error", err)
		writeError(w, err)
		return
	}
	name, err := randomFileName(extension)
	if err != nil {
		writeError(w, err)
		return
	}
	path := filepath.Join(h.uploadDir, name)
	destination, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0640)
	if err != nil {
		writeError(w, err)
		return
	}
	defer destination.Close()
	if _, err = destination.Write(header); err == nil {
		_, err = io.Copy(destination, io.LimitReader(file, h.maxBytes-int64(len(header))+1))
	}
	if err != nil {
		_ = os.Remove(path)
		writeError(w, err)
		return
	}
	if info, statErr := destination.Stat(); statErr != nil || info.Size() > h.maxBytes {
		_ = os.Remove(path)
		writeError(w, domain.ErrValidation)
		return
	}
	url := "/uploads/" + name
	product, err := h.service.UpdateProduct(r.Context(), user.ID, r.PathValue("id"), domain.UpdateProductInput{ImageURL: &url})
	if err != nil {
		_ = os.Remove(path)
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"imageUri": url, "product": product})
}

func imageExtension(contentType string) (string, bool) {
	switch contentType {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	default:
		return "", false
	}
}
func randomFileName(extension string) (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes) + extension, nil
}
