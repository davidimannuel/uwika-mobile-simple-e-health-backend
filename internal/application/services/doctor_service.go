package services

import (
	"simple-e-health-registration/internal/domain/models"
	"simple-e-health-registration/internal/domain/repositories"
)

type DoctorService struct {
	doctorRepo repositories.DoctorRepository
}

func NewDoctorService(doctorRepo repositories.DoctorRepository) *DoctorService {
	return &DoctorService{
		doctorRepo: doctorRepo,
	}
}

func (s *DoctorService) ListDoctors() ([]models.Doctor, error) {
	return s.doctorRepo.FindAll()
}
