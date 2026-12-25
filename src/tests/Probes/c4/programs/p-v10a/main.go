package main

import "fmt"

type G[T any] map[string]struct{ V T }

func main() { fmt.Println(G[int]{"a": {1}}) }
