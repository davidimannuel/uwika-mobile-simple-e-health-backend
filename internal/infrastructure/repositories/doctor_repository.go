package repositories

import (
	"simple-e-health-registration/internal/domain/models"
	"simple-e-health-registration/internal/domain/repositories"

	"github.com/google/uuid"
)

type doctorRepository struct {
	doctors []models.Doctor
}

func NewDoctorRepository() repositories.DoctorRepository {
	return &doctorRepository{
		doctors: []models.Doctor{
			{ID: uuid.MustParse("123e4567-e89b-12d3-a456-426614174000"), Name: "Dr. John Doe"},
			{ID: uuid.MustParse("123e4567-e89b-12d3-a456-426614174001"), Name: "Dr. Jane Doe"},
			{ID: uuid.MustParse("123e4567-e89b-12d3-a456-426614174002"), Name: "Dr. Jim Beam"},
		},
	}
}

func (r *doctorRepository) FindAll() ([]models.Doctor, error) {
	return r.doctors, nil
}
