package service

import "errors"

var (
	ErrInvalidField = errors.New("invalid field")
	ErrForbidden    = errors.New("forbidden")
)
