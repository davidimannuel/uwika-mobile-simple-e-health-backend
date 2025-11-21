package repositories

import "simple-e-health-registration/internal/domain/models"

type DoctorRepository interface {
	FindAll() ([]models.Doctor, error)
}
