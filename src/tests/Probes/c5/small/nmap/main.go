package main

import "fmt"

type counts map[string]int
type holder struct{ m map[string]map[string]int }

func get(m map[string]int) map[string]int { fmt.Print("get "); return m }
func key(s string) string                 { fmt.Print("key ", s, " "); return s }

func main() {
	m := map[string]map[string]int{"x": {"y": 1}}
	m["x"]["z"]++
	m["x"]["y"]--
	m["x"]["w"] += 5
	m["x"]["v"] = 2
	m["x"]["v"] <<= 3
	d := map[string]counts{"x": {"y": 1}}
	d["x"]["z"]++
	d["x"]["z"] += 3
	h := holder{map[string]map[string]int{"x": {}}}
	h.m["x"]["z"]++
	h.m["x"]["z"] *= 4
	p := &h
	p.m["x"]["q"]--
	t := map[string]map[string]map[string]int{"a": {"b": {}}}
	t["a"]["b"]["c"]++
	t["a"]["b"]["c"] += 2
	s := []map[string]int{{}, {}}
	s[1]["k"]++
	s[1]["k"] += 2
	get(s[0])[key("a")]++
	get(s[0])[key("a")] += 6
	m[key("x")][key("z")]++
	st := map[string]map[string]string{"x": {}}
	st["x"]["s"] += "ab"
	f := map[int]map[rune]float64{1: {}}
	f[1]['a']++
	f[1]['a'] /= 4
	b := map[string]map[byte]uint8{"x": {}}
	b["x"][1]--
	b["x"][1]++
	b["x"][2] |= 6
	ms := map[string][]int{"x": {1, 2}}
	ms["x"][0]++
	ms["x"][1] += 5
	mp := map[string]*int{"x": new(int)}
	*mp["x"]++
	func() {
		defer func() { fmt.Println(recover()) }()
		m["none"]["z"]++
	}()
	fmt.Println(m, d, h, t, s, st, f, b, ms, *mp["x"], len(m))
}
