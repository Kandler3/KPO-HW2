package sqlite

import (
	"database/sql"
	"errors"
	"time"

	_ "modernc.org/sqlite"

	"kpohw2/internal/domain/entity"
	"kpohw2/internal/domain/repository"

	"github.com/google/uuid"
)

type sqliteProvider struct {
	db         *sql.DB
	accounts   repository.BankAccountRepo
	categories repository.CategoryRepo
	operations repository.OperationRepo
	uow        *uow
}

func NewSQLiteProvider(path string) (repository.StorageProvider, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		return nil, err
	}

	p := &sqliteProvider{db: db}
	p.accounts = &accountRepo{db: db}
	p.categories = &categoryRepo{db: db}
	p.operations = &operationRepo{db: db}
	p.uow = &uow{p: p}
	return p, nil
}

func (p *sqliteProvider) Accounts() repository.BankAccountRepo { return p.accounts }
func (p *sqliteProvider) Categories() repository.CategoryRepo  { return p.categories }
func (p *sqliteProvider) Operations() repository.OperationRepo { return p.operations }
func (p *sqliteProvider) UOW() repository.UnitOfWork           { return p.uow }

// Unit of Work swaps repos to tx-bound implementations for the duration of fn.
type uow struct{ p *sqliteProvider }

func (u *uow) Do(fn func() error) error {
	tx, err := u.p.db.Begin()
	if err != nil {
		return err
	}

	// save originals
	origAcc, origCat, origOp := u.p.accounts, u.p.categories, u.p.operations
	// swap to tx-bound repos
	u.p.accounts = &accountTxRepo{tx: tx}
	u.p.categories = &categoryTxRepo{tx: tx}
	u.p.operations = &operationTxRepo{tx: tx}

	defer func() {
		u.p.accounts, u.p.categories, u.p.operations = origAcc, origCat, origOp
	}()

	if err := fn(); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func migrate(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS accounts (
            id TEXT PRIMARY KEY,
            name TEXT NOT NULL,
            balance INTEGER NOT NULL
        );`,
		`CREATE TABLE IF NOT EXISTS categories (
            id TEXT PRIMARY KEY,
            type TEXT NOT NULL,
            name TEXT NOT NULL
        );`,
		`CREATE TABLE IF NOT EXISTS operations (
            id TEXT PRIMARY KEY,
            type TEXT NOT NULL,
            bank_account_id TEXT NOT NULL,
            amount INTEGER NOT NULL,
            date TEXT NOT NULL,
            description TEXT,
            category_id TEXT NOT NULL
        );`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return err
		}
	}
	return nil
}

// ---- BankAccount repo ----
type accountRepo struct{ db *sql.DB }
type accountTxRepo struct{ tx *sql.Tx }

func (r *accountRepo) Create(a *entity.BankAccount) error {
	_, err := r.db.Exec(`INSERT INTO accounts(id, name, balance) VALUES(?, ?, ?)`, a.ID.String(), a.Name, a.Balance)
	return err
}
func (r *accountTxRepo) Create(a *entity.BankAccount) error {
	_, err := r.tx.Exec(`INSERT INTO accounts(id, name, balance) VALUES(?, ?, ?)`, a.ID.String(), a.Name, a.Balance)
	return err
}

func (r *accountRepo) Update(a *entity.BankAccount) error {
	res, err := r.db.Exec(`UPDATE accounts SET name=?, balance=? WHERE id=?`, a.Name, a.Balance, a.ID.String())
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("account not found")
	}
	return nil
}
func (r *accountTxRepo) Update(a *entity.BankAccount) error {
	res, err := r.tx.Exec(`UPDATE accounts SET name=?, balance=? WHERE id=?`, a.Name, a.Balance, a.ID.String())
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("account not found")
	}
	return nil
}

func (r *accountRepo) Delete(id uuid.UUID) error {
	_, err := r.db.Exec(`DELETE FROM accounts WHERE id=?`, id.String())
	return err
}
func (r *accountTxRepo) Delete(id uuid.UUID) error {
	_, err := r.tx.Exec(`DELETE FROM accounts WHERE id=?`, id.String())
	return err
}

func (r *accountRepo) GetByID(id uuid.UUID) (*entity.BankAccount, bool, error) {
	row := r.db.QueryRow(`SELECT id, name, balance FROM accounts WHERE id=?`, id.String())
	var sid, name string
	var balance int64
	if err := row.Scan(&sid, &name, &balance); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, err
	}
	uid, _ := uuid.Parse(sid)
	return &entity.BankAccount{ID: uid, Name: name, Balance: balance}, true, nil
}
func (r *accountTxRepo) GetByID(id uuid.UUID) (*entity.BankAccount, bool, error) {
	row := r.tx.QueryRow(`SELECT id, name, balance FROM accounts WHERE id=?`, id.String())
	var sid, name string
	var balance int64
	if err := row.Scan(&sid, &name, &balance); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, err
	}
	uid, _ := uuid.Parse(sid)
	return &entity.BankAccount{ID: uid, Name: name, Balance: balance}, true, nil
}

func (r *accountRepo) List() ([]*entity.BankAccount, error) {
	rows, err := r.db.Query(`SELECT id, name, balance FROM accounts`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.BankAccount
	for rows.Next() {
		var sid, name string
		var balance int64
		if err := rows.Scan(&sid, &name, &balance); err != nil {
			return nil, err
		}
		uid, _ := uuid.Parse(sid)
		out = append(out, &entity.BankAccount{ID: uid, Name: name, Balance: balance})
	}
	return out, nil
}
func (r *accountTxRepo) List() ([]*entity.BankAccount, error) {
	rows, err := r.tx.Query(`SELECT id, name, balance FROM accounts`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.BankAccount
	for rows.Next() {
		var sid, name string
		var balance int64
		if err := rows.Scan(&sid, &name, &balance); err != nil {
			return nil, err
		}
		uid, _ := uuid.Parse(sid)
		out = append(out, &entity.BankAccount{ID: uid, Name: name, Balance: balance})
	}
	return out, nil
}

// ---- Category repo ----
type categoryRepo struct{ db *sql.DB }
type categoryTxRepo struct{ tx *sql.Tx }

func (r *categoryRepo) Create(c *entity.Category) error {
	_, err := r.db.Exec(`INSERT INTO categories(id, type, name) VALUES(?, ?, ?)`, c.ID.String(), string(c.Type), c.Name)
	return err
}
func (r *categoryTxRepo) Create(c *entity.Category) error {
	_, err := r.tx.Exec(`INSERT INTO categories(id, type, name) VALUES(?, ?, ?)`, c.ID.String(), string(c.Type), c.Name)
	return err
}

func (r *categoryRepo) Update(c *entity.Category) error {
	res, err := r.db.Exec(`UPDATE categories SET type=?, name=? WHERE id=?`, string(c.Type), c.Name, c.ID.String())
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("category not found")
	}
	return nil
}
func (r *categoryTxRepo) Update(c *entity.Category) error {
	res, err := r.tx.Exec(`UPDATE categories SET type=?, name=? WHERE id=?`, string(c.Type), c.Name, c.ID.String())
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("category not found")
	}
	return nil
}

func (r *categoryRepo) Delete(id uuid.UUID) error {
	_, err := r.db.Exec(`DELETE FROM categories WHERE id=?`, id.String())
	return err
}
func (r *categoryTxRepo) Delete(id uuid.UUID) error {
	_, err := r.tx.Exec(`DELETE FROM categories WHERE id=?`, id.String())
	return err
}

func (r *categoryRepo) GetByID(id uuid.UUID) (*entity.Category, bool, error) {
	row := r.db.QueryRow(`SELECT id, type, name FROM categories WHERE id=?`, id.String())
	var sid, t, name string
	if err := row.Scan(&sid, &t, &name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, err
	}
	uid, _ := uuid.Parse(sid)
	return &entity.Category{ID: uid, Type: entity.CategoryType(t), Name: name}, true, nil
}
func (r *categoryTxRepo) GetByID(id uuid.UUID) (*entity.Category, bool, error) {
	row := r.tx.QueryRow(`SELECT id, type, name FROM categories WHERE id=?`, id.String())
	var sid, t, name string
	if err := row.Scan(&sid, &t, &name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, err
	}
	uid, _ := uuid.Parse(sid)
	return &entity.Category{ID: uid, Type: entity.CategoryType(t), Name: name}, true, nil
}

func (r *categoryRepo) List() ([]*entity.Category, error) {
	rows, err := r.db.Query(`SELECT id, type, name FROM categories`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.Category
	for rows.Next() {
		var sid, t, name string
		if err := rows.Scan(&sid, &t, &name); err != nil {
			return nil, err
		}
		uid, _ := uuid.Parse(sid)
		out = append(out, &entity.Category{ID: uid, Type: entity.CategoryType(t), Name: name})
	}
	return out, nil
}
func (r *categoryTxRepo) List() ([]*entity.Category, error) {
	rows, err := r.tx.Query(`SELECT id, type, name FROM categories`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.Category
	for rows.Next() {
		var sid, t, name string
		if err := rows.Scan(&sid, &t, &name); err != nil {
			return nil, err
		}
		uid, _ := uuid.Parse(sid)
		out = append(out, &entity.Category{ID: uid, Type: entity.CategoryType(t), Name: name})
	}
	return out, nil
}

// ---- Operation repo ----
type operationRepo struct{ db *sql.DB }
type operationTxRepo struct{ tx *sql.Tx }

func (r *operationRepo) Create(o *entity.Operation) error {
	_, err := r.db.Exec(`INSERT INTO operations(id, type, bank_account_id, amount, date, description, category_id) VALUES(?, ?, ?, ?, ?, ?, ?)`,
		o.ID.String(), string(o.Type), o.BankAccountID.String(), o.Amount, o.Date.Format(time.RFC3339), o.Description, o.CategoryID.String())
	return err
}
func (r *operationTxRepo) Create(o *entity.Operation) error {
	_, err := r.tx.Exec(`INSERT INTO operations(id, type, bank_account_id, amount, date, description, category_id) VALUES(?, ?, ?, ?, ?, ?, ?)`,
		o.ID.String(), string(o.Type), o.BankAccountID.String(), o.Amount, o.Date.Format(time.RFC3339), o.Description, o.CategoryID.String())
	return err
}

func (r *operationRepo) Update(o *entity.Operation) error {
	res, err := r.db.Exec(`UPDATE operations SET type=?, bank_account_id=?, amount=?, date=?, description=?, category_id=? WHERE id=?`,
		string(o.Type), o.BankAccountID.String(), o.Amount, o.Date.Format(time.RFC3339), o.Description, o.CategoryID.String(), o.ID.String())
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("operation not found")
	}
	return nil
}
func (r *operationTxRepo) Update(o *entity.Operation) error {
	res, err := r.tx.Exec(`UPDATE operations SET type=?, bank_account_id=?, amount=?, date=?, description=?, category_id=? WHERE id=?`,
		string(o.Type), o.BankAccountID.String(), o.Amount, o.Date.Format(time.RFC3339), o.Description, o.CategoryID.String(), o.ID.String())
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("operation not found")
	}
	return nil
}

func (r *operationRepo) Delete(id uuid.UUID) error {
	_, err := r.db.Exec(`DELETE FROM operations WHERE id=?`, id.String())
	return err
}
func (r *operationTxRepo) Delete(id uuid.UUID) error {
	_, err := r.tx.Exec(`DELETE FROM operations WHERE id=?`, id.String())
	return err
}

func (r *operationRepo) GetByID(id uuid.UUID) (*entity.Operation, bool, error) {
	row := r.db.QueryRow(`SELECT id, type, bank_account_id, amount, date, description, category_id FROM operations WHERE id=?`, id.String())
	var sid, t, acc, dateStr, desc, cat string
	var amount int64
	if err := row.Scan(&sid, &t, &acc, &amount, &dateStr, &desc, &cat); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, err
	}
	uid, _ := uuid.Parse(sid)
	accID, _ := uuid.Parse(acc)
	catID, _ := uuid.Parse(cat)
	dt, _ := time.Parse(time.RFC3339, dateStr)
	return &entity.Operation{ID: uid, Type: entity.OperationType(t), BankAccountID: accID, Amount: amount, Date: dt, Description: desc, CategoryID: catID}, true, nil
}
func (r *operationTxRepo) GetByID(id uuid.UUID) (*entity.Operation, bool, error) {
	row := r.tx.QueryRow(`SELECT id, type, bank_account_id, amount, date, description, category_id FROM operations WHERE id=?`, id.String())
	var sid, t, acc, dateStr, desc, cat string
	var amount int64
	if err := row.Scan(&sid, &t, &acc, &amount, &dateStr, &desc, &cat); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, err
	}
	uid, _ := uuid.Parse(sid)
	accID, _ := uuid.Parse(acc)
	catID, _ := uuid.Parse(cat)
	dt, _ := time.Parse(time.RFC3339, dateStr)
	return &entity.Operation{ID: uid, Type: entity.OperationType(t), BankAccountID: accID, Amount: amount, Date: dt, Description: desc, CategoryID: catID}, true, nil
}

func (r *operationRepo) ListByAccount(accountID uuid.UUID) ([]*entity.Operation, error) {
	rows, err := r.db.Query(`SELECT id, type, bank_account_id, amount, date, description, category_id FROM operations WHERE bank_account_id=?`, accountID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.Operation
	for rows.Next() {
		var sid, t, acc, dateStr, desc, cat string
		var amount int64
		if err := rows.Scan(&sid, &t, &acc, &amount, &dateStr, &desc, &cat); err != nil {
			return nil, err
		}
		uid, _ := uuid.Parse(sid)
		accID, _ := uuid.Parse(acc)
		catID, _ := uuid.Parse(cat)
		dt, _ := time.Parse(time.RFC3339, dateStr)
		out = append(out, &entity.Operation{ID: uid, Type: entity.OperationType(t), BankAccountID: accID, Amount: amount, Date: dt, Description: desc, CategoryID: catID})
	}
	return out, nil
}
func (r *operationTxRepo) ListByAccount(accountID uuid.UUID) ([]*entity.Operation, error) {
	rows, err := r.tx.Query(`SELECT id, type, bank_account_id, amount, date, description, category_id FROM operations WHERE bank_account_id=?`, accountID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.Operation
	for rows.Next() {
		var sid, t, acc, dateStr, desc, cat string
		var amount int64
		if err := rows.Scan(&sid, &t, &acc, &amount, &dateStr, &desc, &cat); err != nil {
			return nil, err
		}
		uid, _ := uuid.Parse(sid)
		accID, _ := uuid.Parse(acc)
		catID, _ := uuid.Parse(cat)
		dt, _ := time.Parse(time.RFC3339, dateStr)
		out = append(out, &entity.Operation{ID: uid, Type: entity.OperationType(t), BankAccountID: accID, Amount: amount, Date: dt, Description: desc, CategoryID: catID})
	}
	return out, nil
}

func (r *operationRepo) ListByPeriod(from, to time.Time) ([]*entity.Operation, error) {
	rows, err := r.db.Query(`SELECT id, type, bank_account_id, amount, date, description, category_id FROM operations WHERE date >= ? AND date <= ?`, from.Format(time.RFC3339), to.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.Operation
	for rows.Next() {
		var sid, t, acc, dateStr, desc, cat string
		var amount int64
		if err := rows.Scan(&sid, &t, &acc, &amount, &dateStr, &desc, &cat); err != nil {
			return nil, err
		}
		uid, _ := uuid.Parse(sid)
		accID, _ := uuid.Parse(acc)
		catID, _ := uuid.Parse(cat)
		dt, _ := time.Parse(time.RFC3339, dateStr)
		out = append(out, &entity.Operation{ID: uid, Type: entity.OperationType(t), BankAccountID: accID, Amount: amount, Date: dt, Description: desc, CategoryID: catID})
	}
	return out, nil
}
func (r *operationTxRepo) ListByPeriod(from, to time.Time) ([]*entity.Operation, error) {
	rows, err := r.tx.Query(`SELECT id, type, bank_account_id, amount, date, description, category_id FROM operations WHERE date >= ? AND date <= ?`, from.Format(time.RFC3339), to.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.Operation
	for rows.Next() {
		var sid, t, acc, dateStr, desc, cat string
		var amount int64
		if err := rows.Scan(&sid, &t, &acc, &amount, &dateStr, &desc, &cat); err != nil {
			return nil, err
		}
		uid, _ := uuid.Parse(sid)
		accID, _ := uuid.Parse(acc)
		catID, _ := uuid.Parse(cat)
		dt, _ := time.Parse(time.RFC3339, dateStr)
		out = append(out, &entity.Operation{ID: uid, Type: entity.OperationType(t), BankAccountID: accID, Amount: amount, Date: dt, Description: desc, CategoryID: catID})
	}
	return out, nil
}
