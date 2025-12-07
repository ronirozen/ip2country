package handler

import (
	"encoding/json"
	"net/http"

	"ip2country/internal/service"
)

type LocationHandler struct {
	svc *service.IPService
}

func NewLocationHandler(svc *service.IPService) *LocationHandler {
	return &LocationHandler{svc: svc}
}

func (h *LocationHandler) FindCountry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	ip := r.URL.Query().Get("ip")
	if ip == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Missing IP parameter"})
		return
	}

	loc, err := h.svc.GetLocation(ip)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	response := map[string]string{
		"country": loc.Country,
		"city":    loc.City,
	}
	json.NewEncoder(w).Encode(response)
}