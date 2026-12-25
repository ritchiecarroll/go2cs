package main

import (
	"errors"
	"fmt"
)

type failure interface{ error }

type APIError struct{ Msg string }

func (a *APIError) Error() string { return "api: " + a.Msg }

// Go 1.26's own function with the same constraint
func std(err error) {
	a, ok := errors.AsType[*APIError](err)
	fmt.Println(ok, a.Msg)
}

// the constraint through a named interface of the package
func show[T failure](e T) string { return e.Error() }

func zero[T failure]() error {
	var e T
	return e
}

func main() {
	std(fmt.Errorf("x: %w", &APIError{"a"}))
	fmt.Println(show(&APIError{"b"}))
	err := zero[*APIError]()
	fmt.Printf("%T %v\n", err, err == nil)
}
