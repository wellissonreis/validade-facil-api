package routes

import (
	"net/http"

	"validade-facil/backend/internal/adapters/inbound/http/handlers"
)

type Dependencies struct {
	HealthHandler  *handlers.HealthHandler
	AuthHandler    *handlers.AuthHandler
	ProductHandler *handlers.ProductHandler
	ImageHandler   *handlers.ImageHandler
	Authenticate   func(http.Handler) http.Handler
	UploadDir      string
}

func NewRouter(deps Dependencies) http.Handler {
	root := http.NewServeMux()
	root.HandleFunc("GET /health", deps.HealthHandler.Health)
	root.HandleFunc("POST /auth/register", deps.AuthHandler.Register)
	root.HandleFunc("POST /auth/login", deps.AuthHandler.Login)
	root.Handle("GET /uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(deps.UploadDir))))

	protected := http.NewServeMux()
	protected.HandleFunc("GET /auth/me", deps.AuthHandler.Me)
	protected.HandleFunc("POST /auth/logout", deps.AuthHandler.Logout)
	protected.HandleFunc("GET /products/summary", deps.ProductHandler.Summary)
	protected.HandleFunc("GET /products", deps.ProductHandler.List)
	protected.HandleFunc("POST /products", deps.ProductHandler.Create)
	protected.HandleFunc("GET /products/{id}", deps.ProductHandler.Get)
	protected.HandleFunc("PATCH /products/{id}", deps.ProductHandler.Update)
	protected.HandleFunc("DELETE /products/{id}", deps.ProductHandler.Archive)
	protected.HandleFunc("POST /products/{id}/stock-entries", deps.ProductHandler.AddStock)
	protected.HandleFunc("POST /products/{id}/stock-outputs", deps.ProductHandler.RemoveStock)
	protected.HandleFunc("POST /products/{id}/discard-expired", deps.ProductHandler.DiscardExpired)
	protected.HandleFunc("POST /products/{id}/image", deps.ImageHandler.Upload)
	protected.HandleFunc("PATCH /lots/{id}", deps.ProductHandler.UpdateLot)
	protected.HandleFunc("GET /stock/positions", deps.ProductHandler.Positions)
	protected.HandleFunc("GET /stock/movements", deps.ProductHandler.Movements)
	protected.HandleFunc("GET /stock/comparison", deps.ProductHandler.Comparison)
	root.Handle("/", deps.Authenticate(protected))
	return root
}
