package main

import "fmt"

type Bx[T any] struct{ v T }

func (b Bx[T]) Get() T { return b.v }
func f[T any](b Bx[T]) T { return interface{ Get() T }(b).Get() }

func main() { fmt.Println(f(Bx[int]{1})) }
