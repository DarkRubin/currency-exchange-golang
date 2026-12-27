package parser

import (
	"currency-exchange/internal/validator"
	"errors"
	"fmt"
)

const codePairLength = validator.CodeIsoLength * 2

func ParseCodePair(codes string) (string, string, error) {
	if codes == "" {
		return "", "", errors.New("codes can't be empty")
	}
	if len(codes) != codePairLength {
		return "", "", errors.New(fmt.Sprintf("length of codes must be exactly %d symbols", codePairLength))
	}

	first := codes[:validator.CodeIsoLength]
	second := codes[validator.CodeIsoLength:]
	if first == second {
		return "", "", errors.New("codes can't be the same")
	}
	if err := validator.ValidCurrencyCode(first); err != nil {
		return "", "", err
	}
	if err := validator.ValidCurrencyCode(second); err != nil {
		return "", "", err
	}

	return first, second, nil
}
