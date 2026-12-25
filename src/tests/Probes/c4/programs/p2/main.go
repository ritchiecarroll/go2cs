package main

import (
	"errors"
	"fmt"
)

func init() {
	defer fmt.Println("deferred")
	panic(errors.New("in init"))
}

func main() { fmt.Println("no") }
