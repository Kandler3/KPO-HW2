package repository

import (
	"time"

	"kpohw2/internal/domain/entity"

	"github.com/google/uuid"
)

type BankAccountRepo interface {
	Create(account *entity.BankAccount) error
	Update(account *entity.BankAccount) error
	Delete(id uuid.UUID) error
	GetByID(id uuid.UUID) (*entity.BankAccount, bool, error)
	List() ([]*entity.BankAccount, error)
}

type CategoryRepo interface {
	Create(category *entity.Category) error
	Update(category *entity.Category) error
	Delete(id uuid.UUID) error
	GetByID(id uuid.UUID) (*entity.Category, bool, error)
	List() ([]*entity.Category, error)
}

type OperationRepo interface {
	Create(op *entity.Operation) error
	Update(op *entity.Operation) error
	Delete(id uuid.UUID) error
	GetByID(id uuid.UUID) (*entity.Operation, bool, error)
	ListByAccount(accountID uuid.UUID) ([]*entity.Operation, error)
	ListByPeriod(from, to time.Time) ([]*entity.Operation, error)
}

type UnitOfWork interface {
	Do(fn func() error) error
}

// StorageProvider aggregates repos for DI.
type StorageProvider interface {
	Accounts() BankAccountRepo
	Categories() CategoryRepo
	Operations() OperationRepo
	UOW() UnitOfWork
}
