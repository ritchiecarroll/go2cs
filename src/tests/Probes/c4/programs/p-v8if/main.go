package main

import "fmt"

type G[V any] fmt.Stringer
type S struct{}

func (S) String() string { return "s" }

func main() { var g G[int] = S{}; fmt.Println(g.String()) }
