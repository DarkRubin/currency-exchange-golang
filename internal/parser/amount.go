package parser

import (
	"errors"
	"strconv"
)

func ParseAmount(rawAmount string) (float64, error) {
	amount, err := strconv.ParseFloat(rawAmount, 64)
	if err != nil {
		return 0, errors.New("amount must be a non-zero decimal number")
	}
	if amount == 0 {
		return 0, errors.New("amount can't be zero")
	}

	return amount, nil
}
