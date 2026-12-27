package parser

import (
	"errors"
	"strconv"
)

func ParseRate(strRate string) (float64, error) {
	parsed, err := strconv.ParseFloat(strRate, 64)
	if err != nil {
		return 0, errors.New("rate isn't decimal number")
	}
	if parsed < 0 {
		return 0, errors.New("rate can't be negative")
	}

	return parsed, nil
}
