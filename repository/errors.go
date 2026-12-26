package repository

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrDuplicateField = errors.New("duplicate field")
	ErrDuplicateEmail = errors.New("duplicate email")
)

func translateError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "email"):
			return ErrDuplicateEmail
		default:
			return ErrDuplicateField
		}
	}

	return err
}
