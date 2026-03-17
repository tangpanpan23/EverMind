package service

import "errors"

var (
	ErrNotFound      = errors.New("not found")
	ErrForbidden     = errors.New("forbidden")
	ErrQuotaExceeded = errors.New("daily chat quota exceeded")
	ErrPersonDormant = errors.New("digital person is dormant (subscription expired)")
)
