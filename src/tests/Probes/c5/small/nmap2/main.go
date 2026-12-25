package main

import "fmt"

type node struct {
	edges map[string]int
	name  string
}
type counts map[string]int

func (c counts) self() counts             { return c }
func get(m map[string]int) map[string]int { return m }
func getN(n node) node                    { return n }
func two() (int, error)                   { return 7, nil }

func main() {
	g := map[string]node{"a": {map[string]int{}, "a"}}
	g["a"].edges["b"] = 1
	g["a"].edges["b"]++
	g["a"].edges["c"] += 2
	n := node{edges: map[string]int{}}
	getN(n).edges["q"] = 1
	getN(n).edges["q"]++
	get(n.edges)["w"] = 4
	get(n.edges)["w"] += 4
	c := counts{}
	c.self()["s"] = 1
	c.self()["s"]++
	m := map[string]map[string]int{"x": {}}
	(m["x"])["y"] = 3
	(m["x"])["y"]++
	m["x"]["a"], m["x"]["b"] = 1, 2
	m["x"]["a"], m["x"]["b"] = m["x"]["b"], m["x"]["a"]
	var err error
	m["x"]["t"], err = two()
	for m["x"]["i"] = 0; m["x"]["i"] < 3; m["x"]["i"]++ {
	}
	for m["x"]["r"] = range []int{5, 6} {
	}
	var ok bool
	m["x"]["g"], ok = get(m["x"])["a"]
	as := map[string]map[string][2]int{"x": {}}
	as["x"]["y"] = [2]int{1, 2}
	ps := map[string]*node{"a": {edges: map[string]int{}}}
	ps["a"].edges["b"]++
	ps["a"].edges["b"] += 3
	var any1 any = m["x"]
	any1.(map[string]int)["z"] = 1
	any1.(map[string]int)["z"]++
	pm := &n.edges
	(*pm)["pp"]++
	(*pm)["pp"] += 2
	map[string]int{}["lit"]++
	fmt.Println(g, n, c, m, err, ok, as, ps["a"].edges)
}
