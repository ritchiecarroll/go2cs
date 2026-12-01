package main

import "fmt"

func id(x [2]int) [2]int { return x }

func get(m map[string][2]int, k string) [2]int { return m[k] }

func main() {
	a := [2]int{1, 2}
	b := id(a)
	b[0] = 9
	m := map[string][2]int{"a": {1, 2}}
	v := get(m, "a")
	v[0] = 9
	fmt.Println(a, b, m["a"], v, get(m, "z"))
}
