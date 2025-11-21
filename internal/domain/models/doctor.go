package models

import "github.com/google/uuid"

type Doctor struct {
	ID   uuid.UUID
	Name string
}
