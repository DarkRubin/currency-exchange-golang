package repository

import (
	"currency-exchange/internal"
	"currency-exchange/internal/entity"
	"database/sql"
	"errors"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type CurrencyRepository struct {
	db *sql.DB
}

func (r *CurrencyRepository) GetAll() ([]entity.Currency, error) {
	rows, err := r.db.Query(`SELECT * FROM currencies`)
	if err != nil {
		return nil, internal.ErrRepository
	}
	defer rows.Close()

	var currencies []entity.Currency
	for rows.Next() {
		var c entity.Currency

		if err = rows.Scan(&c.ID, &c.Code, &c.Name, &c.Sign); err != nil {
			return nil, internal.ErrRepository
		}
		currencies = append(currencies, c)
	}

	return currencies, nil
}

func (r *CurrencyRepository) FindByCode(code string) (*entity.Currency, error) {
	var c entity.Currency
	row := r.db.QueryRow(`SELECT * FROM currencies WHERE code = ?;`, code)
	err := row.Scan(&c.ID, &c.Code, &c.Name, &c.Sign)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, internal.ErrNotFound
		}
		return nil, internal.ErrRepository
	}

	return &c, nil
}

func (r *CurrencyRepository) Save(c entity.Currency) (*entity.Currency, error) {
	result, err := r.db.Exec(
		`INSERT INTO currencies (code, full_name, sign) VALUES (?, ?, ?) RETURNING id`,
		c.Code, c.Name, c.Sign,
	)
	if sqliteErr, ok := errors.AsType[*sqlite.Error](err); ok {
		code := sqliteErr.Code()
		if code == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return nil, internal.ErrAlreadyExist
		}
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, internal.ErrRepository
	}
	c.ID = int(id)
	return &c, nil
}

func NewCurrencyRepository(db *sql.DB) *CurrencyRepository {
	return &CurrencyRepository{db: db}
}
