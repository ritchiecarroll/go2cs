package main

import "fmt"

type box[T any] struct{ v T }

type G[T any] map[string]struct{ B box[T] }

func main() {
	g := G[int]{"a": {B: box[int]{7}}}
	fmt.Println(g["a"].B.v)
}
