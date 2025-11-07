package memory

import (
	"errors"
	"sync"
	"time"

	"kpohw2/internal/domain/entity"
	"kpohw2/internal/domain/repository"

	"github.com/google/uuid"
)

type memUOW struct{}

func (m memUOW) Do(fn func() error) error { return fn() }

type MemoryProvider struct {
	accounts   *accountRepo
	categories *categoryRepo
	operations *operationRepo
	uow        memUOW
}

func NewMemoryProvider() repository.StorageProvider {
	return &MemoryProvider{
		accounts:   &accountRepo{data: make(map[uuid.UUID]*entity.BankAccount)},
		categories: &categoryRepo{data: make(map[uuid.UUID]*entity.Category)},
		operations: &operationRepo{data: make(map[uuid.UUID]*entity.Operation)},
		uow:        memUOW{},
	}
}

func (p *MemoryProvider) Accounts() repository.BankAccountRepo { return p.accounts }
func (p *MemoryProvider) Categories() repository.CategoryRepo  { return p.categories }
func (p *MemoryProvider) Operations() repository.OperationRepo { return p.operations }
func (p *MemoryProvider) UOW() repository.UnitOfWork           { return p.uow }

type accountRepo struct {
	mu   sync.RWMutex
	data map[uuid.UUID]*entity.BankAccount
}

func (r *accountRepo) Create(a *entity.BankAccount) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[a.ID]; ok {
		return errors.New("account exists")
	}
	// store pointer as-is
	r.data[a.ID] = a
	return nil
}

func (r *accountRepo) Update(a *entity.BankAccount) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[a.ID]; !ok {
		return errors.New("account not found")
	}
	r.data[a.ID] = a
	return nil
}

func (r *accountRepo) Delete(id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.data, id)
	return nil
}

func (r *accountRepo) GetByID(id uuid.UUID) (*entity.BankAccount, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.data[id]
	return a, ok, nil
}

func (r *accountRepo) List() ([]*entity.BankAccount, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*entity.BankAccount, 0, len(r.data))
	for _, v := range r.data {
		out = append(out, v)
	}
	return out, nil
}

type categoryRepo struct {
	mu   sync.RWMutex
	data map[uuid.UUID]*entity.Category
}

func (r *categoryRepo) Create(c *entity.Category) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[c.ID]; ok {
		return errors.New("category exists")
	}
	r.data[c.ID] = c
	return nil
}

func (r *categoryRepo) Update(c *entity.Category) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[c.ID]; !ok {
		return errors.New("category not found")
	}
	r.data[c.ID] = c
	return nil
}

func (r *categoryRepo) Delete(id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.data, id)
	return nil
}

func (r *categoryRepo) GetByID(id uuid.UUID) (*entity.Category, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.data[id]
	return v, ok, nil
}

func (r *categoryRepo) List() ([]*entity.Category, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*entity.Category, 0, len(r.data))
	for _, v := range r.data {
		out = append(out, v)
	}
	return out, nil
}

type operationRepo struct {
	mu   sync.RWMutex
	data map[uuid.UUID]*entity.Operation
}

func (r *operationRepo) Create(o *entity.Operation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[o.ID]; ok {
		return errors.New("operation exists")
	}
	r.data[o.ID] = o
	return nil
}

func (r *operationRepo) Update(o *entity.Operation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[o.ID]; !ok {
		return errors.New("operation not found")
	}
	r.data[o.ID] = o
	return nil
}

func (r *operationRepo) Delete(id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.data, id)
	return nil
}

func (r *operationRepo) GetByID(id uuid.UUID) (*entity.Operation, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.data[id]
	return v, ok, nil
}

func (r *operationRepo) ListByAccount(accountID uuid.UUID) ([]*entity.Operation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []*entity.Operation{}
	for _, v := range r.data {
		if v.BankAccountID == accountID {
			out = append(out, v)
		}
	}
	return out, nil
}

func (r *operationRepo) ListByPeriod(from, to time.Time) ([]*entity.Operation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []*entity.Operation{}
	for _, v := range r.data {
		if !v.Date.Before(from) && !v.Date.After(to) {
			out = append(out, v)
		}
	}
	return out, nil
}
