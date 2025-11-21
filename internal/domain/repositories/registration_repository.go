package repositories

import "simple-e-health-registration/internal/domain/models"

type RegistrationRepository interface {
	FindAll() ([]models.Registration, error)
	Create(registration *models.Registration) error
}
