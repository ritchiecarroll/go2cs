package main

import (
	"errors"
	"fmt"
)

func run(f func()) error {
	f()
	return errors.New("outer call failed")
}

func main() {
	var err error
	if err := run(func() { err = errors.New("inner") }); err != nil {
		fmt.Println("if", err)
	}
	fmt.Println(err)
}
