package main

import "fmt"

type pair struct{ a int }
type G[T any] *T

func main() { var g G[pair] = &pair{1}; fmt.Println(g.a) }
