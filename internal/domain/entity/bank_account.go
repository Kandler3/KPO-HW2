package entity

import "github.com/google/uuid"

// BankAccount represents a user's account. Balance is stored in minor units (e.g., cents).
type BankAccount struct {
	ID      uuid.UUID
	Name    string
	Balance int64
}
