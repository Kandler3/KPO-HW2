package service

import (
	"fmt"
	"time"

	"kpohw2/internal/domain/entity"
	"kpohw2/internal/domain/repository"

	"github.com/google/uuid"
)

type OperationFacade struct {
	repos repository.StorageProvider
}

func NewOperationFacade(p repository.StorageProvider) *OperationFacade {
	return &OperationFacade{repos: p}
}

func (f *OperationFacade) Create(op *entity.Operation) error {
	return f.repos.UOW().Do(func() error {
		if err := f.repos.Operations().Create(op); err != nil {
			return err
		}
		acc, ok, err := f.repos.Accounts().GetByID(op.BankAccountID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("account %s not found", op.BankAccountID.String())
		}
		if op.Type == entity.OperationTypeIncome {
			acc.Balance += op.Amount
		} else {
			acc.Balance -= op.Amount
		}
		return f.repos.Accounts().Update(acc)
	})
}

func (f *OperationFacade) Update(updated *entity.Operation) error {
	return f.repos.UOW().Do(func() error {
		// Load previous state
		prev, ok, err := f.repos.Operations().GetByID(updated.ID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("operation %s not found", updated.ID.String())
		}

		// If account changed, reverse on old account and apply to new account
		if prev.BankAccountID != updated.BankAccountID {
			oldAcc, ok, err := f.repos.Accounts().GetByID(prev.BankAccountID)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("account %s not found", prev.BankAccountID.String())
			}
			if prev.Type == entity.OperationTypeIncome {
				oldAcc.Balance -= prev.Amount
			} else {
				oldAcc.Balance += prev.Amount
			}
			if err := f.repos.Accounts().Update(oldAcc); err != nil {
				return err
			}

			newAcc, ok, err := f.repos.Accounts().GetByID(updated.BankAccountID)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("account %s not found", updated.BankAccountID.String())
			}
			if updated.Type == entity.OperationTypeIncome {
				newAcc.Balance += updated.Amount
			} else {
				newAcc.Balance -= updated.Amount
			}
			if err := f.repos.Accounts().Update(newAcc); err != nil {
				return err
			}
		} else {
			// Same account: adjust by delta
			acc, ok, err := f.repos.Accounts().GetByID(updated.BankAccountID)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("account %s not found", updated.BankAccountID.String())
			}
			// remove previous effect
			if prev.Type == entity.OperationTypeIncome {
				acc.Balance -= prev.Amount
			} else {
				acc.Balance += prev.Amount
			}
			// apply new effect
			if updated.Type == entity.OperationTypeIncome {
				acc.Balance += updated.Amount
			} else {
				acc.Balance -= updated.Amount
			}
			if err := f.repos.Accounts().Update(acc); err != nil {
				return err
			}
		}

		return f.repos.Operations().Update(updated)
	})
}

func (f *OperationFacade) Delete(id uuid.UUID) error {
	return f.repos.UOW().Do(func() error {
		op, ok, err := f.repos.Operations().GetByID(id)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("operation %s not found", id.String())
		}
		if err := f.repos.Operations().Delete(id); err != nil {
			return err
		}
		acc, ok, err := f.repos.Accounts().GetByID(op.BankAccountID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("account %s not found", op.BankAccountID.String())
		}
		if op.Type == entity.OperationTypeIncome {
			acc.Balance -= op.Amount
		} else {
			acc.Balance += op.Amount
		}
		return f.repos.Accounts().Update(acc)
	})
}

func (f *OperationFacade) GetByID(id uuid.UUID) (*entity.Operation, bool, error) {
	return f.repos.Operations().GetByID(id)
}
func (f *OperationFacade) ListByAccount(accountID uuid.UUID) ([]*entity.Operation, error) {
	return f.repos.Operations().ListByAccount(accountID)
}
func (f *OperationFacade) ListByPeriod(from, to time.Time) ([]*entity.Operation, error) {
	return f.repos.Operations().ListByPeriod(from, to)
}
