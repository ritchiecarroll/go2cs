package main

import (
	"fmt"

	uerr "example.com/errd/error"
)

func get() error { return uerr.New("no") }

func main() {
	err := get()
	e, ok := err.(uerr.Error)
	fmt.Println(err, ok, e.Code())
}
