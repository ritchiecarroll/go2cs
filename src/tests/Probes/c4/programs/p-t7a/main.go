package main

import "fmt"

func run[T any](v T) { type L[K any] struct{ K K }; l := L[T]{v}; fmt.Println(l.K) }

func main() { run(3) }
