package main

import "fmt"

type B[T any] struct{ v T }

func id[T any](v T) T { return v }

func mk() any { return []struct{ X int }{{1}} }

func main() {
	var b B[[]interface{M()}]; fmt.Println(b.v==nil)
}
