package main

import "fmt"

func gen[T any](v T) T { return v }

func two[K comparable, V any](k K, v V) string { return fmt.Sprint(k, v) }

func double(v int) int { return v * 2 }

func main() {
	a := gen[int](9)
	b := (gen[int])(9)
	c := (two[string, int])("k", 1)
	fmt.Println(a, b, c)
	defer (gen[string])("d")
	j := (func(int) int)(double)(8)
	fmt.Println(j)
}
