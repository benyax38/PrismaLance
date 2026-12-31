package domain

import "errors"

var ErrInvalidCredentials = errors.New("invalid credentials")
var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("user not found")
)
