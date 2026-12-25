package main

import "fmt"

type failure interface{ Error() string }

type APIError struct{ Msg string }

func (a *APIError) Error() string { return "api: " + a.Msg }

// the constraint is a named interface of the package, not the built-in error
func parse[T failure]() bool {
	var e T
	return any(e) == nil
}

// T error, called with an argument, no zero value
func show[T error](e T) string { return e.Error() }

func main() {
	fmt.Println(parse[*APIError]())
	fmt.Println(show(&APIError{"a"}))
}
