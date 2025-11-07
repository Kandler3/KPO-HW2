package proxy

import (
	"sync"
	"time"

	"kpohw2/internal/domain/entity"
	"kpohw2/internal/domain/repository"

	"github.com/google/uuid"
)

// CachedProvider is a proxy over a storage provider with read-through and write-through cache.
type CachedProvider struct {
	base repository.StorageProvider

	mu         sync.RWMutex
	accounts   map[uuid.UUID]*entity.BankAccount
	categories map[uuid.UUID]*entity.Category
	operations map[uuid.UUID]*entity.Operation

	accRepo *accountRepoProxy
	catRepo *categoryRepoProxy
	opRepo  *operationRepoProxy
}

func NewCachedProvider(base repository.StorageProvider) (repository.StorageProvider, error) {
	p := &CachedProvider{
		base:       base,
		accounts:   make(map[uuid.UUID]*entity.BankAccount),
		categories: make(map[uuid.UUID]*entity.Category),
		operations: make(map[uuid.UUID]*entity.Operation),
	}
	// Preload accounts and categories
	if accs, err := base.Accounts().List(); err == nil {
		for _, a := range accs {
			p.accounts[a.ID] = a
		}
		// Preload operations per account
		for _, a := range accs {
			if ops, err := base.Operations().ListByAccount(a.ID); err == nil {
				for _, o := range ops {
					p.operations[o.ID] = o
				}
			}
		}
	}
	if cats, err := base.Categories().List(); err == nil {
		for _, c := range cats {
			p.categories[c.ID] = c
		}
	}

	p.accRepo = &accountRepoProxy{p: p}
	p.catRepo = &categoryRepoProxy{p: p}
	p.opRepo = &operationRepoProxy{p: p}
	return p, nil
}

func (p *CachedProvider) Accounts() repository.BankAccountRepo { return p.accRepo }
func (p *CachedProvider) Categories() repository.CategoryRepo  { return p.catRepo }
func (p *CachedProvider) Operations() repository.OperationRepo { return p.opRepo }
func (p *CachedProvider) UOW() repository.UnitOfWork           { return p.base.UOW() }

// ---- Accounts proxy ----
type accountRepoProxy struct{ p *CachedProvider }

func (r *accountRepoProxy) Create(a *entity.BankAccount) error {
	if err := r.p.base.Accounts().Create(a); err != nil {
		return err
	}
	r.p.mu.Lock()
	r.p.accounts[a.ID] = a
	r.p.mu.Unlock()
	return nil
}
func (r *accountRepoProxy) Update(a *entity.BankAccount) error {
	if err := r.p.base.Accounts().Update(a); err != nil {
		return err
	}
	r.p.mu.Lock()
	r.p.accounts[a.ID] = a
	r.p.mu.Unlock()
	return nil
}
func (r *accountRepoProxy) Delete(id uuid.UUID) error {
	if err := r.p.base.Accounts().Delete(id); err != nil {
		return err
	}
	r.p.mu.Lock()
	delete(r.p.accounts, id)
	r.p.mu.Unlock()
	return nil
}
func (r *accountRepoProxy) GetByID(id uuid.UUID) (*entity.BankAccount, bool, error) {
	r.p.mu.RLock()
	a, ok := r.p.accounts[id]
	r.p.mu.RUnlock()
	if ok {
		return a, true, nil
	}
	a, ok, err := r.p.base.Accounts().GetByID(id)
	if err != nil || !ok {
		return a, ok, err
	}
	r.p.mu.Lock()
	r.p.accounts[id] = a
	r.p.mu.Unlock()
	return a, true, nil
}
func (r *accountRepoProxy) List() ([]*entity.BankAccount, error) {
	r.p.mu.RLock()
	defer r.p.mu.RUnlock()
	out := make([]*entity.BankAccount, 0, len(r.p.accounts))
	for _, v := range r.p.accounts {
		out = append(out, v)
	}
	return out, nil
}

// ---- Categories proxy ----
type categoryRepoProxy struct{ p *CachedProvider }

func (r *categoryRepoProxy) Create(c *entity.Category) error {
	if err := r.p.base.Categories().Create(c); err != nil {
		return err
	}
	r.p.mu.Lock()
	r.p.categories[c.ID] = c
	r.p.mu.Unlock()
	return nil
}
func (r *categoryRepoProxy) Update(c *entity.Category) error {
	if err := r.p.base.Categories().Update(c); err != nil {
		return err
	}
	r.p.mu.Lock()
	r.p.categories[c.ID] = c
	r.p.mu.Unlock()
	return nil
}
func (r *categoryRepoProxy) Delete(id uuid.UUID) error {
	if err := r.p.base.Categories().Delete(id); err != nil {
		return err
	}
	r.p.mu.Lock()
	delete(r.p.categories, id)
	r.p.mu.Unlock()
	return nil
}
func (r *categoryRepoProxy) GetByID(id uuid.UUID) (*entity.Category, bool, error) {
	r.p.mu.RLock()
	c, ok := r.p.categories[id]
	r.p.mu.RUnlock()
	if ok {
		return c, true, nil
	}
	c, ok, err := r.p.base.Categories().GetByID(id)
	if err != nil || !ok {
		return c, ok, err
	}
	r.p.mu.Lock()
	r.p.categories[id] = c
	r.p.mu.Unlock()
	return c, true, nil
}
func (r *categoryRepoProxy) List() ([]*entity.Category, error) {
	r.p.mu.RLock()
	defer r.p.mu.RUnlock()
	out := make([]*entity.Category, 0, len(r.p.categories))
	for _, v := range r.p.categories {
		out = append(out, v)
	}
	return out, nil
}

// ---- Operations proxy ----
type operationRepoProxy struct{ p *CachedProvider }

func (r *operationRepoProxy) Create(o *entity.Operation) error {
	if err := r.p.base.Operations().Create(o); err != nil {
		return err
	}
	r.p.mu.Lock()
	r.p.operations[o.ID] = o
	r.p.mu.Unlock()
	return nil
}
func (r *operationRepoProxy) Update(o *entity.Operation) error {
	if err := r.p.base.Operations().Update(o); err != nil {
		return err
	}
	r.p.mu.Lock()
	r.p.operations[o.ID] = o
	r.p.mu.Unlock()
	return nil
}
func (r *operationRepoProxy) Delete(id uuid.UUID) error {
	if err := r.p.base.Operations().Delete(id); err != nil {
		return err
	}
	r.p.mu.Lock()
	delete(r.p.operations, id)
	r.p.mu.Unlock()
	return nil
}
func (r *operationRepoProxy) GetByID(id uuid.UUID) (*entity.Operation, bool, error) {
	r.p.mu.RLock()
	op, ok := r.p.operations[id]
	r.p.mu.RUnlock()
	if ok {
		return op, true, nil
	}
	op, ok, err := r.p.base.Operations().GetByID(id)
	if err != nil || !ok {
		return op, ok, err
	}
	r.p.mu.Lock()
	r.p.operations[id] = op
	r.p.mu.Unlock()
	return op, true, nil
}
func (r *operationRepoProxy) ListByAccount(accountID uuid.UUID) ([]*entity.Operation, error) {
	// Prefer cache; if empty, prime from base for this account
	r.p.mu.RLock()
	hasAny := len(r.p.operations) > 0
	r.p.mu.RUnlock()
	if !hasAny {
		if ops, err := r.p.base.Operations().ListByAccount(accountID); err == nil {
			r.p.mu.Lock()
			for _, o := range ops {
				r.p.operations[o.ID] = o
			}
			r.p.mu.Unlock()
		}
	}
	r.p.mu.RLock()
	defer r.p.mu.RUnlock()
	out := []*entity.Operation{}
	for _, v := range r.p.operations {
		if v.BankAccountID == accountID {
			out = append(out, v)
		}
	}
	return out, nil
}
func (r *operationRepoProxy) ListByPeriod(from, to time.Time) ([]*entity.Operation, error) {
	r.p.mu.RLock()
	defer r.p.mu.RUnlock()
	out := []*entity.Operation{}
	for _, v := range r.p.operations {
		if !v.Date.Before(from) && !v.Date.After(to) {
			out = append(out, v)
		}
	}
	return out, nil
}
