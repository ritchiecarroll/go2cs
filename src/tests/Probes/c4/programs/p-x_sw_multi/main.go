package main

import "fmt"

type B[T any] struct{ v T }

func id[T any](v T) T { return v }

func mk() any { return []struct{ X int }{{1}} }

func main() {
	switch mk().(type) { case int, []struct{X int}, map[string]struct{X int}: fmt.Println(1) }
}
