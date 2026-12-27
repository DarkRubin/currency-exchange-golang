package handler

import (
	"currency-exchange/internal"
	"currency-exchange/internal/response"
	"currency-exchange/internal/service"
	"currency-exchange/internal/validator"
	"errors"
	"fmt"
	"net/http"
)

type CurrenciesHandler struct {
	service *service.CurrencyService
}

func (c *CurrenciesHandler) GetCurrencies(_ *http.Request) (any, int) {
	currencies, err := c.service.GetAll()
	if err != nil {
		return response.UnknownError(), http.StatusInternalServerError
	}
	return currencies, http.StatusOK
}

func (c *CurrenciesHandler) GetCurrency(r *http.Request) (any, int) {
	code := r.PathValue("code")
	err := validator.ValidCurrencyCode(code)
	if err != nil {
		return response.InvalidParameter("code", err.Error()), http.StatusBadRequest
	}

	currency, err := c.service.GetByCode(code)
	if err != nil {
		if errors.Is(err, internal.ErrNotFound) {
			message := fmt.Sprintf("Currency with code '%s' not found", code)
			return response.FromStr(message), http.StatusNotFound
		}
		return response.UnknownError(), http.StatusInternalServerError
	}

	return currency, http.StatusOK
}

func (c *CurrenciesHandler) PostCurrency(r *http.Request) (any, int) {
	name := r.FormValue("name")
	err := validator.ValidName(name)
	if err != nil {
		return response.InvalidParameter("name", err.Error()), http.StatusBadRequest
	}

	code := r.FormValue("code")
	err = validator.ValidCurrencyCode(code)
	if err != nil {
		return response.InvalidParameter("code", err.Error()), http.StatusBadRequest
	}

	sign := r.FormValue("sign")
	err = validator.ValidSign(sign)
	if err != nil {
		return response.InvalidParameter("sign", err.Error()), http.StatusBadRequest
	}

	currency, err := c.service.Create(name, code, sign)
	if err != nil {
		if errors.Is(err, internal.ErrAlreadyExist) {
			message := fmt.Sprintf("Currency '%s' already exists", code)
			return response.FromStr(message), http.StatusConflict
		}
		return response.UnknownError(), http.StatusInternalServerError
	}

	return currency, http.StatusCreated
}

func NewCurrenciesHandler(s *service.CurrencyService) *CurrenciesHandler {
	return &CurrenciesHandler{s}
}
