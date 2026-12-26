package http

import (
	"net/http"
	"proxy/models"
)

func NewRouter(catalog *models.Catalog) *http.ServeMux {
	mux := http.NewServeMux()
	handler := NewHandler(catalog)
	mux.HandleFunc("GET /items/{id}", handler.getByID)
	mux.HandleFunc("GET /search", handler.search)
	mux.HandleFunc("GET /healthz", handler.health)

	return mux
}
