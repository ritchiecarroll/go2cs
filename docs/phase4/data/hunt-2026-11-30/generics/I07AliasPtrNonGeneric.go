package main

import "fmt"

type Box[T any] struct{ V T }

type PB = *Box[string]

func main() {
	var p PB = &Box[string]{"x"}
	p.V = "y"
	fmt.Println(p.V)
}
