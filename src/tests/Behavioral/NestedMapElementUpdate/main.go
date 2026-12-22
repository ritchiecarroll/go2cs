package main

import "fmt"

type counts map[string]int
type table map[string]counts
type Set map[int]bool

type point struct{ x, y int }

type holder struct {
	byName map[string]map[string]int
}

func (h *holder) names(k string) map[string]int { return h.byName[k] }

var trace []string

func key(k string) string {
	trace = append(trace, k)
	return k
}

func one() int {
	trace = append(trace, "value")
	return 1
}

func bump[M ~map[K]V, K comparable, V ~int](ms map[string]M, k K) {
	ms["g"][k]++
	ms["g"][k] += 2
}

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
}

func main() {
	// Go updates the inner map through the outer map's element: both hold the same map.
	m := map[string]map[string]int{"a": {}, "b": {"x": 5}}
	inner := m["b"]
	m["a"]["x"]++
	m["a"]["y"] += 4
	m["b"]["x"]--
	m["b"]["x"] <<= 2
	m["b"]["z"] |= 6
	fmt.Println(m, inner)

	t := table{"t": {}}
	t["t"]["n"]++
	t["t"]["n"] *= 10
	fmt.Println(t)

	three := map[int]map[int]map[int]string{1: {2: {3: "a"}}}
	three[1][2][3] += "b"
	three[1][2][4] += "c"
	fmt.Println(three)

	// Each key and the value run once, in order.
	m[key("a")][key("w")] += one()
	fmt.Println(m["a"]["w"], trace)

	// A map that a call or a type assertion returns.
	h := &holder{byName: m}
	h.names("a")["w"]++
	h.names("a")["v"] = 9
	h.byName["b"]["h"]++
	var v any = inner
	v.(map[string]int)["any"]++
	v.(map[string]int)["set"] = 3
	func() counts { return t["t"] }()["call"] -= 2
	fmt.Println(m, t)

	// Stores of two, a range clause and a for clause.
	m["a"]["p"], m["b"]["q"] = 1, 2
	m["a"]["p"], m["b"]["q"] = m["b"]["q"], m["a"]["p"]
	for i := 0; i < 3; m["a"]["for"]++ {
		i++
	}
	for _, m["a"]["range"] = range []int{7, 8} {
	}
	fmt.Println(m)

	s := []counts{{}, {}}
	s[1]["s"]++
	sets := map[string]Set{"s": {}}
	sets["s"][1], sets["s"][2] = true, false
	pts := map[int]map[int]*point{1: {1: {1, 2}}}
	pts[1][1].x++
	pts[1][1].y += 5
	fmt.Println(s, sets, *pts[1][1])

	g := map[string]map[point]int{"g": {}}
	bump(g, point{1, 2})
	bump(map[string]counts{"g": t["t"]}, "bumped")
	fmt.Println(g, t)

	try("nil inner", func() { m["none"]["x"]++ })
	try("nil inner, two", func() { m["none"]["x"], m["a"]["ok"] = 1, 2 })
	fmt.Println(len(m), m["a"]["ok"])
}
