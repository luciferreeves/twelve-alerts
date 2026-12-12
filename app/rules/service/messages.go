package service

import "errors"

var ErrMissing = errors.New("rule not found")

type Invalid struct {
	error
}

func (invalid Invalid) Unwrap() error {
	return invalid.error
}
