package forms

import (
	"errors"
	"strings"
)

func validateIsNotEmpty(fieldName string) func(s string) error {
	return func(s string) error {
		if strings.TrimSpace(s) == "" {
			return errors.New(fieldName + " is required.")
		}
		return nil
	}
}
