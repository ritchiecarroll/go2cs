package main

import "fmt"

type G[T comparable] map[struct{ K T }]int

func main() {
	g := G[int]{{K: 1}: 2}
	fmt.Println(g[struct{ K int }{1}])
}
