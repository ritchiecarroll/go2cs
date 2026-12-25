package main

import (
	"errors"
	"fmt"
)

type myErr struct{ c int }

func (e *myErr) Error() string { return fmt.Sprint("code ", e.c) }

func as[E error](err error) (E, bool) {
	var e E
	ok := errors.As(err, &e)
	return e, ok
}

func main() {
	e, ok := as[*myErr](fmt.Errorf("w: %w", &myErr{7}))
	fmt.Println(e.c, ok)
}
