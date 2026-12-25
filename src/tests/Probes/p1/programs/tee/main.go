package main

import (
	"errors"
	"fmt"

	"example.com/tee/lib"
)

type APIError struct{ Msg string }

func (a *APIError) Error() string { return "api: " + a.Msg }

func As[T error](err error) (T, bool) {
	var t T
	ok := errors.As(err, &t)
	return t, ok
}

func Find[T error](errs []error) (T, bool) {
	for _, e := range errs {
		if t, ok := e.(T); ok {
			return t, true
		}
	}
	var zero T
	return zero, false
}

func Is[T error](err error) bool {
	var t T
	return errors.As(err, &t)
}

func main() {
	w := fmt.Errorf("x: %w", &APIError{"a"})
	a, ok := As[*APIError](w)
	fmt.Println(a.Msg, ok)
	a, ok = Find[*APIError]([]error{w, &APIError{"b"}})
	fmt.Println(a.Msg, ok)
	fmt.Println(Is[*APIError](w))
	a, ok = lib.As[*APIError](w)
	fmt.Println(a.Msg, ok)
	a, ok = lib.Find[*APIError]([]error{w, &APIError{"c"}})
	fmt.Println(a.Msg, ok)
}
