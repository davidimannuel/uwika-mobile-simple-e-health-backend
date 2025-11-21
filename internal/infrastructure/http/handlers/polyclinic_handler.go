package handlers

import (
	"encoding/json"
	"net/http"

	"simple-e-health-registration/internal/application/services"
)

type PolyclinicHandler struct {
	polyclinicService *services.PolyclinicService
}

func NewPolyclinicHandler(polyclinicService *services.PolyclinicService) *PolyclinicHandler {
	return &PolyclinicHandler{
		polyclinicService: polyclinicService,
	}
}

type PolyclinicResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (h *PolyclinicHandler) ListPolyclinics(w http.ResponseWriter, r *http.Request) {
	polyclinics, err := h.polyclinicService.ListPolyclinics()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := make([]PolyclinicResponse, len(polyclinics))
	for i, polyclinic := range polyclinics {
		response[i] = PolyclinicResponse{
			ID:   polyclinic.ID.String(),
			Name: polyclinic.Name,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
