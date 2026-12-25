package main

import "fmt"

func main() {
	m := map[string][]int{"a": {1, 2, 3}}
	s := m["a"]
	s[0] = 9
	fmt.Println(m["a"])
	m["a"] = append(m["a"], 4)
	s[1] = 8
	fmt.Println(m["a"], s)
	ms := map[string]struct{ L []int }{"k": {[]int{1}}}
	v := ms["k"]
	v.L[0] = 5
	fmt.Println(ms["k"].L)
	var nm map[string][]int
	fmt.Println(nm["x"] == nil, len(nm["x"]))
	m["b"] = append(m["b"], 1)
	fmt.Println(len(m), m["b"])
}
