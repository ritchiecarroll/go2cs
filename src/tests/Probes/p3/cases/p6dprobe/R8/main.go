package main

import "fmt"

type box[T any] struct{ v T }

func (b box[T]) All() []T { return []T{b.v} }

func gv[T any](b box[T]) int { return len(interface{ All() []T }(b).All()) }

func main() { fmt.Println(gv(box[int]{4})) }
