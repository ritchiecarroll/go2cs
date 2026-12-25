package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type base[T any] struct{ inner; t T }
type G[T any] base[T]

func main() { var g G[int]; f := g.Set; f(3); fmt.Println(g.v) }
