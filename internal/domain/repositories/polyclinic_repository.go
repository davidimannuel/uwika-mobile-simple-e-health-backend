package repositories

import "simple-e-health-registration/internal/domain/models"

type PolyclinicRepository interface {
	FindAll() ([]models.Polyclinic, error)
}
