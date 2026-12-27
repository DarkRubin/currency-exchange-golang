package validator

import (
	"errors"
	"fmt"
)

const nameMaxLength = 64

func ValidName(name string) error {
	if name == "" {
		return errors.New("name can't be empty")
	}
	if len(name) > nameMaxLength {
		return errors.New(fmt.Sprintf("name can't be longer than %d", nameMaxLength))
	}

	return nil
}
