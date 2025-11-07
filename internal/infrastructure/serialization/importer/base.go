package importer

import (
	"io"
	"time"

	"kpohw2/internal/domain/entity"
	"kpohw2/internal/domain/factory"
	"kpohw2/internal/domain/repository"

	"github.com/google/uuid"
)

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

// Importer defines the Template Method entrypoint.
type Importer interface {
	ImportAll(r io.Reader, fac *factory.Factory, store repository.StorageProvider) error
}

// baseImporter implements the shared algorithm; concrete importers implement parse.
type baseImporter struct{}

func (b *baseImporter) parse(r io.Reader) (DataDump, error) { return DataDump{}, nil }

// run executes the import algorithm using provided parse function.
func (b *baseImporter) run(r io.Reader, fac *factory.Factory, store repository.StorageProvider, parse func(io.Reader) (DataDump, error)) error {
	dump, err := parse(r)
	if err != nil {
		return err
	}

	// Accounts
	for _, a := range dump.Accounts {
		acc, err := fac.NewBankAccount(a.Name, a.Balance)
		if err != nil {
			return err
		}
		if a.ID != "" {
			if uid, err := uuid.Parse(a.ID); err == nil {
				acc.ID = uid
			}
		}
		if err := store.Accounts().Create(acc); err != nil {
			return err
		}
	}

	// Categories
	for _, c := range dump.Categories {
		cat, err := fac.NewCategory(c.Type, c.Name)
		if err != nil {
			return err
		}
		if c.ID != "" {
			if uid, err := uuid.Parse(c.ID); err == nil {
				cat.ID = uid
			}
		}
		if err := store.Categories().Create(cat); err != nil {
			return err
		}
	}

	// Operations
	for _, o := range dump.Operations {
		accID, err := uuid.Parse(o.BankAccountID)
		if err != nil {
			return err
		}
		catID, err := uuid.Parse(o.CategoryID)
		if err != nil {
			return err
		}
		dt, err := time.Parse(time.RFC3339, o.Date)
		if err != nil {
			return err
		}
		op, err := fac.NewOperation(o.Type, accID, o.Amount, dt, o.Description, catID)
		if err != nil {
			return err
		}
		if o.ID != "" {
			if uid, err := uuid.Parse(o.ID); err == nil {
				op.ID = uid
			}
		}
		if err := store.Operations().Create(op); err != nil {
			return err
		}
	}
	return nil
}
