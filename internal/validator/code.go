package validator

import (
	"errors"
	"fmt"
)

const CodeIsoLength = 3

func ValidCurrencyCode(code string) error {
	if code == "" {
		return errors.New("code cannot be empty")
	}

	if len(code) != CodeIsoLength {
		return errors.New(fmt.Sprintf("currency code length must be exactly %d symbols", CodeIsoLength))
	}

	for i := range CodeIsoLength {
		if code[i] < 'A' || code[i] > 'Z' {
			return errors.New("currency code must contain only uppercase English letters")
		}
	}

	return nil
}
