package main

import (
	"fmt"

	"example.com/tes/lib"
)

type APIError struct{ Msg string }

func (a *APIError) Error() string { return "api: " + a.Msg }

type Code int

func (c Code) Error() string { return fmt.Sprint("code ", int(c)) }

func show[T error](e T) string { return e.Error() }

func main() {
	fmt.Println(show(Code(3)))
	fmt.Println(lib.Show(&APIError{"a"}), lib.Show(Code(4)))
	fmt.Println(lib.Wrap(&APIError{"b"}))
}
