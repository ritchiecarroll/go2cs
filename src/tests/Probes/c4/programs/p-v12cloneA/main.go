package main

import "fmt"

type A2 [2]int
type Cell[T any] struct{ V T }

func main() { m := map[string]Cell[A2]{}; x := Cell[A2]{V: A2{1, 2}}; m["k"] = x; y := m["k"]; y.V[0] = 9; fmt.Println(m, x, y) }
