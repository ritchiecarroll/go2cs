package main

import "fmt"

type Named[T any] interface{ Name() string }
type pair[A, B any] struct{ s string }

func (p *pair[A, B]) Name() string { return p.s }

func AsA[A, B any](s string) Named[A] { return &pair[A, B]{s} }
func AsB[A, B any](s string) Named[B] { return &pair[A, B]{s} }

func main() { fmt.Println(AsA[int, string]("a").Name(), AsB[int, string]("b").Name()) }
