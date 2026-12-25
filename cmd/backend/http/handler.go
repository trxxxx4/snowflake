package http

import (
	"encoding/json"
	"net/http"
	"proxy/models"
	"strconv"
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
