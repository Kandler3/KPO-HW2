package exporter

import (
	"io"
	"time"

	"kpohw2/internal/domain/entity"

	"github.com/google/uuid"
)

// Visitor интерфейс для экспорта коллекций доменных объектов.
type Visitor interface {
	Visit(accounts []*entity.BankAccount, categories []*entity.Category, operations []*entity.Operation) error
}

// Helpers to convert to DTO-like structures used by formatters.
type AccountDTO struct {
	ID      string `json:"id" yaml:"id" csv:"id"`
	Name    string `json:"name" yaml:"name" csv:"name"`
	Balance int64  `json:"balance" yaml:"balance" csv:"balance"`
}

type CategoryDTO struct {
	ID   string              `json:"id" yaml:"id" csv:"id"`
	Type entity.CategoryType `json:"type" yaml:"type" csv:"type"`
	Name string              `json:"name" yaml:"name" csv:"name"`
}

type OperationDTO struct {
	ID            string               `json:"id" yaml:"id" csv:"id"`
	Type          entity.OperationType `json:"type" yaml:"type" csv:"type"`
	BankAccountID string               `json:"bank_account_id" yaml:"bank_account_id" csv:"bank_account_id"`
	Amount        int64                `json:"amount" yaml:"amount" csv:"amount"`
	Date          string               `json:"date" yaml:"date" csv:"date"` // RFC3339
	Description   string               `json:"description" yaml:"description" csv:"description"`
	CategoryID    string               `json:"category_id" yaml:"category_id" csv:"category_id"`
}

type DataDump struct {
	Accounts   []AccountDTO   `json:"accounts" yaml:"accounts"`
	Categories []CategoryDTO  `json:"categories" yaml:"categories"`
	Operations []OperationDTO `json:"operations" yaml:"operations"`
}

func toDump(accounts []*entity.BankAccount, categories []*entity.Category, operations []*entity.Operation) DataDump {
	dd := DataDump{Accounts: make([]AccountDTO, 0, len(accounts)), Categories: make([]CategoryDTO, 0, len(categories)), Operations: make([]OperationDTO, 0, len(operations))}
	for _, a := range accounts {
		dd.Accounts = append(dd.Accounts, AccountDTO{ID: a.ID.String(), Name: a.Name, Balance: a.Balance})
	}
	for _, c := range categories {
		dd.Categories = append(dd.Categories, CategoryDTO{ID: c.ID.String(), Type: c.Type, Name: c.Name})
	}
	for _, o := range operations {
		dd.Operations = append(dd.Operations, OperationDTO{
			ID:            o.ID.String(),
			Type:          o.Type,
			BankAccountID: o.BankAccountID.String(),
			Amount:        o.Amount,
			Date:          o.Date.Format(time.RFC3339),
			Description:   o.Description,
			CategoryID:    o.CategoryID.String(),
		})
	}
	return dd
}

// Utility to parse uuid if needed by some exporters (kept for symmetry)
func parseUUIDOrEmpty(s string) uuid.UUID { u, _ := uuid.Parse(s); return u }

// WriterVisitor base type that holds common writer.
type WriterVisitor struct{ W io.Writer }
