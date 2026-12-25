package main

import "fmt"

type M map[int]int
type G map[string][]int
type C map[string]int

type P struct{ c C }

func main() {
	m := map[int]M{1: {1: 5}}
	m[1][1]++
	m[1][2] += 3
	m[1][3] = 4
	fmt.Println(m)
	g := map[string]C{"a": {}}
	g["a"]["b"]++
	g["a"]["b"] |= 6
	fmt.Println(g)
	ps := map[string]P{"x": {C{}}}
	ps["x"].c["k"]++
	ps["x"].c["j"] = 2
	fmt.Println(ps)
	sl := []C{{}, {}}
	sl[1]["q"]++
	sl[0]["q"]--
	fmt.Println(sl)
	h := map[string]G{"a": {"b": {1}}}
	h["a"]["b"][0]++
	h["a"]["b"] = append(h["a"]["b"], 2)
	fmt.Println(h)
	n := map[int]map[int]M{1: {1: {1: 1}}}
	n[1][1][1]++
	n[1][1][1], m[1][7] = 9, 8
	fmt.Println(n)
	f := func() map[int]M { return m }
	f()[1][1]++
	fmt.Println(m)
	var nilM map[int]M
	defer func() { fmt.Println(recover()) }()
	nilM[1][1]++
}
