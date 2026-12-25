package http

import (
	"net/http"
	"proxy/models"
)

func NewRouter(catalog *models.Catalog) {
	mux := http.NewServeMux()
	handler := NewHandler(catalog)
	mux.HandleFunc("GET /items/{id}", handler.getByID)
}
