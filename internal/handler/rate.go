package handler

import (
	"currency-exchange/internal"
	"currency-exchange/internal/parser"
	"currency-exchange/internal/response"
	"currency-exchange/internal/service"
	"currency-exchange/internal/validator"
	"errors"
	"fmt"
	"net/http"
)

type ExchangeRatesHandler struct {
	service *service.ExchangeRateService
}

func (e *ExchangeRatesHandler) GetExchangeRates(_ *http.Request) (any, int) {
	rates, err := e.service.GetAll()
	if err != nil {
		return response.UnknownError(), http.StatusInternalServerError
	}
	return rates, http.StatusOK
}

func (e *ExchangeRatesHandler) PatchExchangeRate(r *http.Request) (any, int) {
	codes := r.PathValue("codes")
	baseCode, targetCode, err := parser.ParseCodePair(codes)
	if err != nil {
		return response.InvalidParameter("codes", err.Error()), http.StatusBadRequest
	}

	rate, err := parser.ParseRate(r.FormValue("rate"))
	if err != nil {
		return response.InvalidParameter("rate", err.Error()), http.StatusBadRequest
	}

	exchangeRate, err := e.service.Update(baseCode, targetCode, rate)
	if err != nil {
		if errors.Is(err, internal.ErrNotFound) {
			message := fmt.Sprintf("Exchange rate for provided code pair '%s' not found", codes)
			return response.FromStr(message), http.StatusNotFound
		}
		return response.UnknownError(), http.StatusInternalServerError
	}

	return exchangeRate, http.StatusOK
}

func (e *ExchangeRatesHandler) GetExchangeRate(r *http.Request) (any, int) {
	codes := r.PathValue("codes")
	baseCode, targetCode, err := parser.ParseCodePair(codes)
	if err != nil {
		return response.InvalidParameter("codes", err.Error()), http.StatusBadRequest
	}

	exchangeRate, err := e.service.GetByCodes(baseCode, targetCode)
	if err != nil {
		if errors.Is(err, internal.ErrNotFound) {
			message := fmt.Sprintf("Exchange rate for provided code pair '%s' not found", codes)
			return response.FromStr(message), http.StatusNotFound
		}
		return response.UnknownError(), http.StatusInternalServerError
	}

	return exchangeRate, http.StatusOK
}

func (e *ExchangeRatesHandler) PostExchangeRate(r *http.Request) (any, int) {
	rate, err := parser.ParseRate(r.FormValue("rate"))
	if err != nil {
		return response.InvalidParameter("rate", err.Error()), http.StatusBadRequest
	}

	baseCode := r.FormValue("baseCurrencyCode")
	err = validator.ValidCurrencyCode(baseCode)
	if err != nil {
		return response.InvalidParameter("baseCurrencyCode", err.Error()), http.StatusBadRequest
	}

	targetCode := r.FormValue("targetCurrencyCode")
	err = validator.ValidCurrencyCode(targetCode)
	if err != nil {
		return response.InvalidParameter("targetCurrencyCode", err.Error()), http.StatusBadRequest
	}

	exchangeRate, err := e.service.Create(baseCode, targetCode, rate)
	if err != nil {
		if errors.Is(err, internal.ErrAlreadyExist) {
			return response.FromStr("Exchange rate for this code pair already exists"), http.StatusConflict
		}
		if errors.Is(err, internal.ErrNotFound) {
			message := fmt.Sprintf("Currency for one of the codes '%s%s' is missing", baseCode, targetCode)
			return response.FromStr(message), http.StatusNotFound
		}
		return response.UnknownError(), http.StatusInternalServerError
	}

	return exchangeRate, http.StatusCreated
}

func NewExchangeRatesHandler(s *service.ExchangeRateService) *ExchangeRatesHandler {
	return &ExchangeRatesHandler{s}
}
