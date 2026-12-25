package main

import "fmt"

type GS[T any] []map[string]struct{ V T }

func main() {
	g := GS[int]{{"a": {V: 7}}}
	fmt.Println(g[0]["a"].V)
}
