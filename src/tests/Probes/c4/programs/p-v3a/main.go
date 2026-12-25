package main

import "fmt"

type Pair[T any] struct{ a T }

func (p *Pair[T]) M() { fmt.Println("m", p.a) }
func F[T any, PT interface{ *T; M() }]() { var t T; PT(&t).M() }

func main() { F[Pair[int]]() }
