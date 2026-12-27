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

type ExchangeHandler struct {
	service *service.ExchangeService
}

func (e *ExchangeHandler) GetExchange(r *http.Request) (any, int) {
	amount, err := parser.ParseAmount(r.FormValue("amount"))
	if err != nil {
		return response.InvalidParameter("amount", err.Error()), http.StatusBadRequest
	}

	from := r.FormValue("from")
	err = validator.ValidCurrencyCode(from)
	if err != nil {
		return response.InvalidParameter("from", err.Error()), http.StatusBadRequest
	}
	to := r.FormValue("to")
	err = validator.ValidCurrencyCode(from)
	if err != nil {
		return response.InvalidParameter("to", err.Error()), http.StatusBadRequest
	}
	if from == to {
		return response.FromStr("Source and target currency can't be same"), http.StatusBadRequest
	}

	exchange, err := e.service.Calculate(from, to, amount)
	if err != nil {
		if errors.Is(err, internal.ErrNotFound) {
			message := fmt.Sprintf("Exchange rate not found for code pair: '%s%s'", from, to)
			return response.FromStr(message), http.StatusNotFound
		}
		return response.UnknownError(), http.StatusInternalServerError
	}
	return exchange, http.StatusOK
}

func NewExchangeHandler(s *service.ExchangeService) *ExchangeHandler {
	return &ExchangeHandler{s}
}
