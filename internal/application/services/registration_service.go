package services

import (
	"errors"
	"simple-e-health-registration/internal/domain/models"
	"simple-e-health-registration/internal/domain/repositories"
	"time"

	"github.com/google/uuid"
)

type RegistrationService struct {
	registrationRepo repositories.RegistrationRepository
}

func NewRegistrationService(registrationRepo repositories.RegistrationRepository) *RegistrationService {
	return &RegistrationService{
		registrationRepo: registrationRepo,
	}
}

func (s *RegistrationService) ListRegistrations() ([]models.Registration, error) {
	return s.registrationRepo.FindAll()
}

func (s *RegistrationService) CreateRegistration(req CreateRegistrationRequest) (*models.Registration, error) {
	// Validate required fields
	if req.Number == "" {
		return nil, errors.New("number is required")
	}
	if req.PatientName == "" {
		return nil, errors.New("patient_name is required")
	}
	if req.Polyclinic == "" {
		return nil, errors.New("polyclinic is required")
	}
	if req.DoctorName == "" {
		return nil, errors.New("doctor_name is required")
	}
	if req.ArrivalTime.IsZero() {
		return nil, errors.New("arrival_time is required")
	}

	// Set default status if not provided
	status := req.Status
	if status == "" {
		status = "pending"
	}

	registration := &models.Registration{
		ID:          uuid.New(),
		Number:      req.Number,
		PatientName: req.PatientName,
		Status:      status,
		Polyclinic:  req.Polyclinic,
		DoctorName:  req.DoctorName,
		ArrivalTime: req.ArrivalTime,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := s.registrationRepo.Create(registration)
	if err != nil {
		return nil, err
	}

	return registration, nil
}

type CreateRegistrationRequest struct {
	Number      string
	PatientName string
	Status      string
	Polyclinic  string
	DoctorName  string
	ArrivalTime time.Time
}
