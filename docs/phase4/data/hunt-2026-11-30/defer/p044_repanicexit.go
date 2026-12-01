package main

import (
	"errors"
	"fmt"
)

func main() {
	defer func() {
		r := recover()
		fmt.Println("recovered", r)
		panic(fmt.Errorf("wrapped: %w", errors.New("inner")))
	}()
	defer fmt.Println("second defer")
	panic("first")
}
