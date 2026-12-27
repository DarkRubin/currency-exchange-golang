package service

import (
	"currency-exchange/internal"
	"currency-exchange/internal/entity"
	"currency-exchange/internal/response"
	"errors"
	"math"
)

const transientCurrencyCode = "USD"

type ExchangeService struct {
	rateService *ExchangeRateService
}

func NewExchangeService(s *ExchangeRateService) *ExchangeService {
	return &ExchangeService{rateService: s}
}

func (e ExchangeService) Calculate(baseCode, targetCode string, amount float64) (*response.Exchange, error) {
	directRate, err := e.rateService.GetByCodes(baseCode, targetCode)
	if err == nil {
		return calculateByDirectRate(directRate, amount), nil
	}
	if !errors.Is(err, internal.ErrNotFound) {
		return nil, err
	}

	oppositeRate, err := e.rateService.GetByCodes(targetCode, baseCode)
	if err == nil {
		return calculateByOppositeRate(oppositeRate, amount), nil
	}
	if !errors.Is(err, internal.ErrNotFound) {
		return nil, err
	}

	transientToBase, err := e.rateService.GetByCodes(transientCurrencyCode, baseCode)
	if err != nil {
		return nil, err
	}
	transientToTarget, err := e.rateService.GetByCodes(transientCurrencyCode, targetCode)
	if err != nil {
		return nil, err
	}

	return calculateByTransient(transientToBase, transientToTarget, amount), nil
}

func calculateByDirectRate(directRate *entity.ExchangeRate, amount float64) *response.Exchange {
	rate := directRate.Rate
	converted := math.Round(amount*rate*100) / 100

	return &response.Exchange{
		BaseCurrency:    directRate.BaseCurrency,
		TargetCurrency:  directRate.TargetCurrency,
		Rate:            directRate.Rate,
		Amount:          amount,
		ConvertedAmount: converted,
	}
}

func calculateByOppositeRate(oppositeRate *entity.ExchangeRate, amount float64) *response.Exchange {
	rate := math.Pow(oppositeRate.Rate, -1)
	return &response.Exchange{
		BaseCurrency:    oppositeRate.TargetCurrency,
		TargetCurrency:  oppositeRate.BaseCurrency,
		Rate:            rate,
		Amount:          amount,
		ConvertedAmount: amount * rate,
	}
}

func calculateByTransient(transientToBase, transientToTarget *entity.ExchangeRate, amount float64) *response.Exchange {
	rate := transientToBase.Rate * transientToTarget.Rate
	return &response.Exchange{
		BaseCurrency:    transientToBase.TargetCurrency,
		TargetCurrency:  transientToTarget.TargetCurrency,
		Rate:            rate,
		Amount:          amount,
		ConvertedAmount: amount * rate,
	}
}
