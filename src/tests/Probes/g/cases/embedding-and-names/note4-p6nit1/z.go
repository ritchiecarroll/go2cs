package main

import "fmt"

func above() int {
	m := map[string]struct{ X int }{"a": {X: 1}}
	return m["a"].X
}

type M map[string]struct{ X int }

func main() {
	m := M{"b": {X: 2}}
	fmt.Println(above(), m["b"].X)
}
