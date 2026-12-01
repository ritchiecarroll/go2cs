package main

import "fmt"

func get[T any](m map[string]T, k string) (T, bool) {
	v, ok := m[k]
	return v, ok
}

func main() {
	m := map[string][2]int{}
	v, ok := get(m, "z")
	fmt.Println(v, ok, len(v))
}
