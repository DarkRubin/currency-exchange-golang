package repository

import (
	"currency-exchange/internal"
	"currency-exchange/internal/entity"
	"database/sql"
	"errors"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type RateRepository struct {
	db *sql.DB
}

func NewRateRepository(db *sql.DB) *RateRepository {
	return &RateRepository{db}
}

func (r *RateRepository) GetAll() ([]entity.ExchangeRate, error) {
	var rates []entity.ExchangeRate

	const query = `SELECT er.id, 
       					  er.base_currency_id, c_b.code, c_b.full_name, c_b.sign, 
       					  er.target_currency_id, c_t.code, c_t.full_name, c_t.sign,
       					  rate
				   FROM exchange_rates er 
    			   JOIN currencies c_b ON c_b.id = er.base_currency_id
    			   JOIN currencies c_t ON c_t.id = er.target_currency_id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, internal.ErrRepository
	}
	defer rows.Close()

	var base entity.Currency
	var target entity.Currency
	var rate entity.ExchangeRate
	for rows.Next() {
		err = rows.Scan(
			&rate.ID,
			&base.ID, &base.Code, &base.Name, &base.Sign,
			&target.ID, &target.Code, &target.Name, &target.Sign,
			&rate.Rate,
		)
		if err != nil {
			return nil, internal.ErrRepository
		}

		rate.BaseCurrency = base
		rate.TargetCurrency = target
		rates = append(rates, rate)
	}

	return rates, nil
}

func (r *RateRepository) GetByCodes(baseCode, targetCode string) (*entity.ExchangeRate, error) {
	const query = `SELECT er.id, 
       					  er.base_currency_id, c_b.code, c_b.full_name, c_b.sign, 
       					  er.target_currency_id, c_t.code, c_t.full_name, c_t.sign,
       					  rate
				   FROM exchange_rates er 
    			   JOIN currencies c_b ON c_b.id = er.base_currency_id
    			   JOIN currencies c_t ON c_t.id = er.target_currency_id
    			   WHERE c_b.code = ? AND c_t.code = ?`

	row := r.db.QueryRow(query, baseCode, targetCode)

	rate, err := mapToExchangeRate(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, internal.ErrNotFound
		}
		return nil, internal.ErrRepository
	}

	return rate, nil
}

func (r *RateRepository) UpdateRateByCodes(base, target *entity.Currency, newRate float64) (*entity.ExchangeRate, error) {
	const query = `UPDATE exchange_rates 
				   SET rate = ? 
                   WHERE base_currency_id = ?
                     AND target_currency_id = ?
				   RETURNING id`
	row := r.db.QueryRow(query, newRate, base.ID, target.ID)

	rate := entity.ExchangeRate{
		BaseCurrency:   *base,
		TargetCurrency: *target,
		Rate:           newRate,
	}
	err := row.Scan(&rate.ID)
	if err != nil {
		return nil, internal.ErrRepository
	}

	return &rate, nil
}

func (r *RateRepository) Create(rate entity.ExchangeRate) (*entity.ExchangeRate, error) {
	result, err := r.db.Exec(
		`INSERT INTO exchange_rates (base_currency_id, target_currency_id, rate) VALUES (?, ?, ?) RETURNING id`,
		rate.BaseCurrency.ID, rate.TargetCurrency.ID, rate.Rate,
	)
	if err != nil {
		if sqliteErr, ok := errors.AsType[*sqlite.Error](err); ok {
			code := sqliteErr.Code()
			if code == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
				return nil, internal.ErrAlreadyExist
			}
		}
		return nil, internal.ErrRepository
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, internal.ErrRepository
	}
	rate.ID = int(id)

	return &rate, nil
}

func mapToExchangeRate(row *sql.Row) (*entity.ExchangeRate, error) {
	var base entity.Currency
	var target entity.Currency
	var e entity.ExchangeRate

	err := row.Scan(
		&e.ID,
		&base.ID, &base.Code, &base.Name, &base.Sign,
		&target.ID, &target.Code, &target.Name, &target.Sign,
		&e.Rate,
	)
	if err != nil {
		return nil, err
	}
	e.BaseCurrency = base
	e.TargetCurrency = target

	return &e, nil
}
