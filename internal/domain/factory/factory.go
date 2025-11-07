package factory

import (
	"errors"
	"time"

	"kpohw2/internal/domain/entity"

	"github.com/google/uuid"
)

type Factory struct{}

func New() *Factory { return &Factory{} }

func (f *Factory) NewBankAccount(name string, balance int64) (*entity.BankAccount, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}
	if balance < 0 {
		return nil, errors.New("balance must be non-negative")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	return &entity.BankAccount{ID: id, Name: name, Balance: balance}, nil
}

func (f *Factory) NewCategory(t entity.CategoryType, name string) (*entity.Category, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}
	if t != entity.CategoryTypeIncome && t != entity.CategoryTypeExpense {
		return nil, errors.New("invalid category type")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	return &entity.Category{ID: id, Type: t, Name: name}, nil
}

func (f *Factory) NewOperation(t entity.OperationType, accountID uuid.UUID, amount int64, date time.Time, desc string, categoryID uuid.UUID) (*entity.Operation, error) {
	if accountID == uuid.Nil || categoryID == uuid.Nil {
		return nil, errors.New("accountID and categoryID are required")
	}
	if t != entity.OperationTypeIncome && t != entity.OperationTypeExpense {
		return nil, errors.New("invalid operation type")
	}
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	return &entity.Operation{
		ID:            id,
		Type:          t,
		BankAccountID: accountID,
		Amount:        amount,
		Date:          date,
		Description:   desc,
		CategoryID:    categoryID,
	}, nil
}
