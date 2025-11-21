package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"simple-e-health-registration/internal/application/services"
)

type RegistrationHandler struct {
	registrationService *services.RegistrationService
}

func NewRegistrationHandler(registrationService *services.RegistrationService) *RegistrationHandler {
	return &RegistrationHandler{
		registrationService: registrationService,
	}
}

type RegistrationResponse struct {
	ID          string    `json:"id"`
	Number      string    `json:"number"`
	PatientName string    `json:"patient_name"`
	Status      string    `json:"status"`
	Polyclinic  string    `json:"polyclinic"`
	DoctorName  string    `json:"doctor_name"`
	ArrivalTime time.Time `json:"arrival_time"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (h *RegistrationHandler) ListRegistrations(w http.ResponseWriter, r *http.Request) {
	registrations, err := h.registrationService.ListRegistrations()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := make([]RegistrationResponse, len(registrations))
	for i, reg := range registrations {
		response[i] = RegistrationResponse{
			ID:          reg.ID.String(),
			Number:      reg.Number,
			PatientName: reg.PatientName,
			Status:      reg.Status,
			Polyclinic:  reg.Polyclinic,
			DoctorName:  reg.DoctorName,
			ArrivalTime: reg.ArrivalTime,
			CreatedAt:   reg.CreatedAt,
			UpdatedAt:   reg.UpdatedAt,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

type CreateRegistrationRequest struct {
	Number      string    `json:"number"`
	PatientName string    `json:"patient_name"`
	Status      string    `json:"status,omitempty"`
	Polyclinic  string    `json:"polyclinic"`
	DoctorName  string    `json:"doctor_name"`
	ArrivalTime time.Time `json:"arrival_time"`
}

func (h *RegistrationHandler) CreateRegistration(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateRegistrationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	registration, err := h.registrationService.CreateRegistration(services.CreateRegistrationRequest{
		Number:      req.Number,
		PatientName: req.PatientName,
		Status:      req.Status,
		Polyclinic:  req.Polyclinic,
		DoctorName:  req.DoctorName,
		ArrivalTime: req.ArrivalTime,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := RegistrationResponse{
		ID:          registration.ID.String(),
		Number:      registration.Number,
		PatientName: registration.PatientName,
		Status:      registration.Status,
		Polyclinic:  registration.Polyclinic,
		DoctorName:  registration.DoctorName,
		ArrivalTime: registration.ArrivalTime,
		CreatedAt:   registration.CreatedAt,
		UpdatedAt:   registration.UpdatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
