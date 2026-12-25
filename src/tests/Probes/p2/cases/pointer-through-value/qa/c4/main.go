package main

import (
	"errors"
	"fmt"
)

type coded interface {
	error
	Code() int
}
type myErr struct{ c int }

func (e *myErr) Error() string { return fmt.Sprint("code ", e.c) }
func (e *myErr) Code() int     { return e.c }

func find[E coded](err error, e E) (E, bool) {
	ok := errors.As(err, &e)
	return e, ok
}

func main() {
	e, ok := find(fmt.Errorf("w: %w", &myErr{7}), &myErr{1})
	fmt.Println(e.Code(), ok)
	e, ok = find(errors.New("x"), &myErr{1})
	fmt.Println(e.Code(), ok)
}
