package repositories

import (
	"simple-e-health-registration/internal/domain/models"
	"simple-e-health-registration/internal/domain/repositories"

	"github.com/google/uuid"
)

type polyclinicRepository struct {
	polyclinics []models.Polyclinic
}

func NewPolyclinicRepository() repositories.PolyclinicRepository {
	return &polyclinicRepository{
		polyclinics: []models.Polyclinic{
			{ID: uuid.MustParse("123e4567-e89b-12d3-a456-426614174000"), Name: "Poli Umum"},
			{ID: uuid.MustParse("123e4567-e89b-12d3-a456-426614174001"), Name: "Poli Gigi"},
			{ID: uuid.MustParse("123e4567-e89b-12d3-a456-426614174002"), Name: "Poli Kandungan"},
			{ID: uuid.MustParse("123e4567-e89b-12d3-a456-426614174003"), Name: "Poli Kesehatan Anak"},
			{ID: uuid.MustParse("123e4567-e89b-12d3-a456-426614174004"), Name: "Poli Kesehatan Jiwa"},
		},
	}
}

func (r *polyclinicRepository) FindAll() ([]models.Polyclinic, error) {
	return r.polyclinics, nil
}
