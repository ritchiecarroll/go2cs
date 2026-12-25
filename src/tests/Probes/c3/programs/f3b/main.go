package main

import "fmt"

type S struct {
	m  map[string][2]int
	mr map[string]R
}
type R struct{ a [2]int }

var g = map[string][2]int{}

func get() map[string][2]int { return g }

func main() {
	t := [2]int{1, 2}
	r := R{t}
	s := S{map[string][2]int{}, map[string]R{}}
	ps := &s
	s.m["a"] = t
	ps.m["b"] = t
	s.mr["a"] = r
	ps.mr["b"] = r
	g["a"] = t
	get()["b"] = t
	ms := []map[string][2]int{{}}
	ms[0]["a"] = t
	mr := []map[string]R{{}}
	mr[0]["a"] = r
	mm := map[string]map[string][2]int{"x": {}}
	mm["x"]["a"] = t
	mmr := map[string]map[string]R{"x": {}}
	mmr["x"]["a"] = r
	pm := &g
	(*pm)["c"] = t
	am := [1]map[int][2]int{{}}
	am[0][1] = t
	ss := []S{{map[string][2]int{}, nil}}
	ss[0].m["a"] = t
	mk := []map[[2]int]int{{}}
	mk[0][t] = 1
	mk1 := map[[2]int]int{}
	mk1[t] = 1
	mka := map[string]map[string]any{"x": {}}
	mka["x"]["a"] = t
	ms[0]["b"], ms[0]["c"] = t, t
	t[0], r.a[0] = 9, 9
	fmt.Println("1", s, g)
	fmt.Println("2", ms[0]["a"], ms[0]["b"], ms[0]["c"])
	fmt.Println("3", mr)
	fmt.Println("4", mm)
	fmt.Println("5", mmr)
	fmt.Println("6", am, ss[0].m)
	fmt.Println("7", mk, mk1, mka)
}
