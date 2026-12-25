package errors

import "errors"

var ErrX = errors.New("x")
func New(s string) error { return errors.Join(ErrX, errors.New(s)) }
func Is(e error) bool { return errors.Is(e, ErrX) }
