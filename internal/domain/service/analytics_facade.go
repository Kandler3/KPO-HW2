package service

import (
	"time"

	"kpohw2/internal/domain/entity"
	"kpohw2/internal/domain/repository"

	"github.com/google/uuid"
)

type AnalyticsFacade struct {
	repos repository.StorageProvider
}

func NewAnalyticsFacade(p repository.StorageProvider) *AnalyticsFacade {
	return &AnalyticsFacade{repos: p}
}

// BalanceDelta returns sum(income) - sum(expense) for the period [from, to].
func (f *AnalyticsFacade) BalanceDelta(from, to time.Time) (int64, error) {
	ops, err := f.repos.Operations().ListByPeriod(from, to)
	if err != nil {
		return 0, err
	}
	var delta int64
	for _, op := range ops {
		if op.Type == entity.OperationTypeIncome {
			delta += op.Amount
		} else {
			delta -= op.Amount
		}
	}
	return delta, nil
}

type CategoryTotals struct {
	Income  int64
	Expense int64
}

// GroupByCategory aggregates Income and Expense per category for a period.
func (f *AnalyticsFacade) GroupByCategory(from, to time.Time) (map[uuid.UUID]CategoryTotals, error) {
	ops, err := f.repos.Operations().ListByPeriod(from, to)
	if err != nil {
		return nil, err
	}
	totals := make(map[uuid.UUID]CategoryTotals)
	for _, op := range ops {
		t := totals[op.CategoryID]
		if op.Type == entity.OperationTypeIncome {
			t.Income += op.Amount
		} else {
			t.Expense += op.Amount
		}
		totals[op.CategoryID] = t
	}
	return totals, nil
}
