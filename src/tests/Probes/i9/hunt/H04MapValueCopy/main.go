package main

import "fmt"

type P struct {
	X int
	A [2]int
}

func main() {
	m := map[string]P{"a": {1, [2]int{1, 2}}}
	v := m["a"]
	v.X = 9
	v.A[0] = 9
	fmt.Println(m["a"], v)
	m["a"] = v
	fmt.Println(m["a"])
	ma := map[int][2]int{1: {5, 6}}
	x := ma[1]
	x[1] = 0
	fmt.Println(ma[1], x)
	mp := map[int]*P{1: {X: 1}}
	mp[1].X = 2
	fmt.Println(mp[1].X)
	z := m["missing"]
	fmt.Printf("%+v\n", z)
}
