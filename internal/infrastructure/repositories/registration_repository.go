package repositories

import (
	"simple-e-health-registration/internal/domain/models"
	"simple-e-health-registration/internal/domain/repositories"

	"github.com/jmoiron/sqlx"
)

type registrationRepository struct {
	db *sqlx.DB
}

func NewRegistrationRepository(db *sqlx.DB) repositories.RegistrationRepository {
	return &registrationRepository{
		db: db,
	}
}

func (r *registrationRepository) FindAll() ([]models.Registration, error) {
	query := `
		SELECT id, number, patient_name, status, polyclinic, doctor_name, 
		       arrival_time, created_at, updated_at
		FROM registrations
		ORDER BY created_at DESC
	`

	var registrations []models.Registration
	err := r.db.Select(&registrations, query)
	if err != nil {
		return nil, err
	}

	return registrations, nil
}

func (r *registrationRepository) Create(registration *models.Registration) error {
	query := `
		INSERT INTO registrations (number, patient_name, status, polyclinic, doctor_name, arrival_time)
		VALUES (:number, :patient_name, :status, :polyclinic, :doctor_name, :arrival_time)
		RETURNING id, created_at, updated_at
	`

	rows, err := r.db.NamedQuery(query, registration)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		err = rows.Scan(&registration.ID, &registration.CreatedAt, &registration.UpdatedAt)
		if err != nil {
			return err
		}
	}

	return nil
}
