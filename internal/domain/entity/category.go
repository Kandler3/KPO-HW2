package entity

import "github.com/google/uuid"

type Category struct {
	ID   uuid.UUID
	Type CategoryType
	Name string
}
