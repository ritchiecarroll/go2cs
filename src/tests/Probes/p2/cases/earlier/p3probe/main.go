package main

import "fmt"

type I[T any] interface{ M() string }

type m struct{}

func (m) M() string { return "m" }

func use[T any](v I[T]) string {
	type L I[T]
	var l L = v
	return l.M()
}

func main() { fmt.Println(use[int](m{})) }
