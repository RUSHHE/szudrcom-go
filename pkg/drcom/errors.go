package drcom

import "errors"

var (
	ErrResultCannotFound = errors.New("result cannot be parsed from drcom response")
	ErrIPCannotFound     = errors.New("client IP cannot be detected")
	ErrMissingCredential = errors.New("username or password is empty")
)
