package main

import "fmt"

type Cell[T any] struct{ V T }

func main() { m := map[string]Cell[[2]int]{}; x := Cell[[2]int]{V: [2]int{1, 2}}; m["k"] = x; y := m["k"]; y.V[0] = 9; fmt.Println(m, x, y) }
