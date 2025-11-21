package models

import (
	"time"

	"github.com/google/uuid"
)

type Registration struct {
	ID          uuid.UUID `db:"id"`
	Number      string    `db:"number"`
	PatientName string    `db:"patient_name"`
	Status      string    `db:"status"`
	Polyclinic  string    `db:"polyclinic"`
	DoctorName  string    `db:"doctor_name"`
	ArrivalTime time.Time `db:"arrival_time"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}
