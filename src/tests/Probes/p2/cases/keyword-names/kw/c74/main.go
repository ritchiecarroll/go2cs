package main

import (
	"fmt"
	"time"
)

type (
	Abser interface {
		lock() float64
	}

	MyError struct {
		When time.Time
		What string
	}

	MyCustomError struct {
		Message string
		Abser
		MyError
		error
	}

	MyAbser struct {
	}
)

// The following takes precedence over Abser promoted field call to lock()
func (myErr *MyCustomError) lock() float64 {
	return 0.0
}

func (myAbs MyAbser) lock() float64 {
	return 1.0
}

func main() {
	a := MyCustomError{"New One", MyAbser{}, MyError{time.Now(), "Hello"}, nil}
	a.lock()
	a.Message = "New"
	fmt.Println("MyCustomError method =", a.lock())
}
