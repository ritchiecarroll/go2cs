package main

import "fmt"

func get[T any](m map[string]T, k string) T { return m[k] }

func main() {
	m := map[string][2]int{"a": {1, 2}}
	v := get(m, "a")
	v[0] = 9
	fmt.Println(m["a"], v)
}
