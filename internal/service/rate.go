package service

import (
	"currency-exchange/internal/entity"
	"currency-exchange/internal/repository"
)

type ExchangeRateService struct {
	repo        *repository.RateRepository
	currService *CurrencyService
}

func (e *ExchangeRateService) GetAll() ([]entity.ExchangeRate, error) {
	return e.repo.GetAll()
}

func (e *ExchangeRateService) GetByCodes(baseCode string, targetCode string) (*entity.ExchangeRate, error) {
	return e.repo.GetByCodes(baseCode, targetCode)
}

func (e *ExchangeRateService) Create(baseCode string, targetCode string, rate float64) (*entity.ExchangeRate, error) {
	base, err := e.currService.GetByCode(baseCode)
	if err != nil {
		return nil, err
	}
	target, err := e.currService.GetByCode(targetCode)
	if err != nil {
		return nil, err
	}

	return e.repo.Create(entity.ExchangeRate{
		BaseCurrency:   *base,
		TargetCurrency: *target,
		Rate:           rate,
	})
}

func (e *ExchangeRateService) Update(baseCode string, targetCode string, newRate float64) (*entity.ExchangeRate, error) {
	base, err := e.currService.GetByCode(baseCode)
	if err != nil {
		return nil, err
	}
	target, err := e.currService.GetByCode(targetCode)
	if err != nil {
		return nil, err
	}
	return e.repo.UpdateRateByCodes(base, target, newRate)
}

func NewExchangeRateService(r *repository.RateRepository, s *CurrencyService) *ExchangeRateService {
	return &ExchangeRateService{repo: r, currService: s}
}
