package services

import (
	"simple-e-health-registration/internal/domain/models"
	"simple-e-health-registration/internal/domain/repositories"
)

type PolyclinicService struct {
	polyclinicRepo repositories.PolyclinicRepository
}

func NewPolyclinicService(polyclinicRepo repositories.PolyclinicRepository) *PolyclinicService {
	return &PolyclinicService{
		polyclinicRepo: polyclinicRepo,
	}
}

func (s *PolyclinicService) ListPolyclinics() ([]models.Polyclinic, error) {
	return s.polyclinicRepo.FindAll()
}
