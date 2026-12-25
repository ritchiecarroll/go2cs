package main

import (
	Exception "errors"
	"fmt"
)

func f() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = Exception.New("caught")
		}
	}()
	panic("x")
}

func main() { fmt.Println(f()) }
