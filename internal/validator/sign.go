package validator

import (
	"errors"
	"fmt"
)

const signMaxLength = 8

func ValidSign(sign string) error {
	if sign == "" {
		return errors.New("sign can't be empty")
	}
	if len(sign) > signMaxLength {
		return errors.New(fmt.Sprintf("sign can't be longer than %d symbols", signMaxLength))
	}

	return nil
}
