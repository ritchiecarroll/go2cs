package main

import (
	"fmt"
	"sort"
)

type S struct {
	A [3]int
	N int
}

func main() {
	m := map[string]S{}
	s := S{[3]int{1, 2, 3}, 1}
	m["a"] = s
	s.A[0] = 100
	fmt.Println(m["a"].A, m["a"].A[0])
	v := m["a"]
	v.A[2] = 30
	m["b"] = v
	v.A[1] = 20
	fmt.Println(m["a"], m["b"], v)
	mm := map[string]map[string]S{"x": {"y": s}}
	inner := mm["x"]["y"]
	inner.A[0] = -1
	fmt.Println(mm["x"]["y"].A[0])
	keys := make([]string, 0, len(m))
	for k, val := range m {
		val.N = 99
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Println(k, m[k].N)
	}
	arr := m["a"].A
	arr[1] = 0
	fmt.Println(m["a"].A, arr)
	ma := map[int][2][2]int{1: {{1, 2}, {3, 4}}}
	row := ma[1][1]
	row[0] = 0
	fmt.Println(ma[1], row)
}
