package handlers

import (
	"encoding/json"
	"net/http"

	"simple-e-health-registration/internal/application/services"
)

type DoctorHandler struct {
	doctorService *services.DoctorService
}

func NewDoctorHandler(doctorService *services.DoctorService) *DoctorHandler {
	return &DoctorHandler{
		doctorService: doctorService,
	}
}

type DoctorResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (h *DoctorHandler) ListDoctors(w http.ResponseWriter, r *http.Request) {
	doctors, err := h.doctorService.ListDoctors()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := make([]DoctorResponse, len(doctors))
	for i, doctor := range doctors {
		response[i] = DoctorResponse{
			ID:   doctor.ID.String(),
			Name: doctor.Name,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
