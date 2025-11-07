package service

import (
	"fmt"

	"kpohw2/internal/domain/entity"
	"kpohw2/internal/domain/repository"

	"github.com/google/uuid"
)

type AccountFacade struct {
	repos repository.StorageProvider
}

func NewAccountFacade(p repository.StorageProvider) *AccountFacade { return &AccountFacade{repos: p} }

func (f *AccountFacade) Create(a *entity.BankAccount) error {
	return f.repos.Accounts().Create(a)
}

func (f *AccountFacade) Update(a *entity.BankAccount) error {
	return f.repos.Accounts().Update(a)
}

func (f *AccountFacade) Delete(id uuid.UUID) error {
	return f.repos.Accounts().Delete(id)
}

func (f *AccountFacade) GetByID(id uuid.UUID) (*entity.BankAccount, bool, error) {
	return f.repos.Accounts().GetByID(id)
}

func (f *AccountFacade) List() ([]*entity.BankAccount, error) { return f.repos.Accounts().List() }

// RecalculateBalance scans operations and recomputes balance.
func (f *AccountFacade) RecalculateBalance(accountID uuid.UUID) error {
	acc, ok, err := f.repos.Accounts().GetByID(accountID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("account %s not found", accountID.String())
	}
	ops, err := f.repos.Operations().ListByAccount(accountID)
	if err != nil {
		return err
	}
	var bal int64
	for _, op := range ops {
		if op.Type == entity.OperationTypeIncome {
			bal += op.Amount
		} else {
			bal -= op.Amount
		}
	}
	acc.Balance = bal
	return f.repos.Accounts().Update(acc)
}
