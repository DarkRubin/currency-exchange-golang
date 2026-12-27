package service

import (
	"currency-exchange/internal/entity"
	"currency-exchange/internal/repository"
)

type CurrencyService struct {
	repo *repository.CurrencyRepository
}

func NewCurrencyService(r *repository.CurrencyRepository) *CurrencyService {
	return &CurrencyService{repo: r}
}

func (c *CurrencyService) GetAll() ([]entity.Currency, error) {
	return c.repo.GetAll()
}

func (c *CurrencyService) GetByCode(code string) (*entity.Currency, error) {
	return c.repo.FindByCode(code)
}

func (c *CurrencyService) Create(name string, code string, sign string) (*entity.Currency, error) {
	return c.repo.Save(entity.Currency{
		Name: name,
		Code: code,
		Sign: sign,
	})
}
