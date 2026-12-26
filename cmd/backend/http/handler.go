package http

import (
	"encoding/json"
	"net/http"
	"proxy/models"
	"strconv"
	"strings"
)

type Handler struct {
	catalog *models.Catalog
}

func NewHandler(catalog *models.Catalog) *Handler {
	return &Handler{
		catalog: catalog,
	}
}

func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("id")

	id, err := strconv.Atoi(rawID)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid id, expected positive value ", http.StatusBadRequest)
		return
	}

	if response, ok := h.catalog.ByID[id]; !ok {

		w.Write([]byte("Item with id: " + rawID + " not found"))

	} else {
		bResponse, err := json.Marshal(response)
		if err != nil {
			http.Error(w, "Response marshall error", http.StatusInternalServerError)
			return
		}
		w.Write(bResponse)
	}

}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {

	query := r.URL.Query()
	name := strings.TrimSpace(query.Get("name"))
	if name == "" {
		http.Error(w, "param name is strictly required", http.StatusBadRequest)
		return
	}
	description := strings.Trim(strings.TrimSpace(query.Get("description")), ".")
	if description == "" {
		http.Error(w, "param description is strictly required", http.StatusBadRequest)
		return
	}
	rt := []models.Item{}
	for _, v := range h.catalog.Items {
		if strings.Trim(v.Description, ".") == description && v.Name == name {
			rt = append(rt, v)
		}
	}
	bResult, err := json.Marshal(rt)
	if err != nil {
		http.Error(w, "Response marshall error", http.StatusInternalServerError)
		return
	}
	w.Write(bResult)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)

}
