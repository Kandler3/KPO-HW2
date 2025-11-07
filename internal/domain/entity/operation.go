package entity

import (
	"time"

	"github.com/google/uuid"
)

type Operation struct {
	ID            uuid.UUID
	Type          OperationType
	BankAccountID uuid.UUID
	Amount        int64
	Date          time.Time
	Description   string
	CategoryID    uuid.UUID
}
