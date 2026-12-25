package main

import "fmt"

type Getter[K, V any] interface{ Get() V }
type One[V any] struct{ v V }

func (o One[V]) Get() V { return o.v }

func some[K, V any](v V) Getter[K, V] { return One[V]{v} }

func main() { fmt.Println(some[string](1).Get()) }
