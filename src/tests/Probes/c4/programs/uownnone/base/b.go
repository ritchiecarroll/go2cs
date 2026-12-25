package base

import "errors"

type B struct {
	error
	N int
}

func (b B) Error() string { return "own " + b.error.Error() }

func Make() B { return B{errors.New("x"), 1} }
