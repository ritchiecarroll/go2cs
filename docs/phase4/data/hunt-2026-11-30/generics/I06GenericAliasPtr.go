package main

import "fmt"

type Box[T any] struct{ V T }

type PBox[T any] = *Box[T]

func main() {
	var p PBox[string] = &Box[string]{"x"}
	p.V = "y"
	fmt.Println(p.V)
}
