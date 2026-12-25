package main

import "fmt"

type Table map[string]int

func pick[M ~map[K]V, K comparable, V any](in M, keep func(K, V) bool) M {
	r := M{}
	for k, v := range in {
		if keep(k, v) {
			r[k] = v
		}
	}
	return r
}

func made[M ~map[K]V, K comparable, V any](k K, v V) M { m := make(M); m[k] = v; return m }

func main() {
	fmt.Println(pick(map[string]int{"a": 1, "b": 2}, func(_ string, v int) bool { return v > 1 }))
	fmt.Println(made[Table]("x", 3))
	fmt.Println(pick(Table{"a": 1, "b": 2}, func(_ string, v int) bool { return v > 1 }))
}
