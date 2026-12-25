package main

import "fmt"

type Arr [2]int
type P struct{ a, b int }
type W struct {
	p P
	n int
}

func one(n int) int { return n }

func main() {
	{
		m := map[string]Arr{"k": {1, 2}}
		b := func() Arr { m["k"] = Arr{11, 2}; return Arr{100, 100} }
		fmt.Println("array ==", m["k"] == Arr{b()[0] - 99, 2}, m["k"])
	}
	{
		m := map[string]Arr{"k": {1, 2}}
		b := func() Arr { m["k"] = Arr{11, 2}; return Arr{100, 100} }
		fmt.Println("array !=", m["k"] != Arr{b()[0] - 99, 2}, m["k"])
	}
	{
		m := map[string]Arr{"k": {1, 2}}
		b := func() Arr { m["k"] = Arr{11, 2}; return Arr{100, 100} }
		fmt.Println("array literal on the left", Arr{b()[0] - 99, 2} == m["k"], m["k"])
	}
	{
		m := map[string]P{"k": {1, 2}}
		b := func() int { m["k"] = P{11, 2}; return 100 }
		fmt.Println("struct ==", m["k"] == P{b() - 99, 2}, m["k"])
	}
	{
		m := map[string]P{"k": {1, 2}}
		b := func() int { m["k"] = P{11, 2}; return 100 }
		fmt.Println("struct == keyed", m["k"] == P{a: b() - 99, b: 2}, m["k"])
	}
	{
		m := map[string]P{"k": {1, 2}}
		b := func() int { m["k"] = P{11, 2}; return 100 }
		fmt.Println("struct == call inside call", m["k"] == P{one(b() - 99), 2}, m["k"])
	}
	{
		m := map[string]W{"k": {P{1, 2}, 3}}
		b := func() int { m["k"] = W{P{11, 2}, 3}; return 100 }
		fmt.Println("nested literal", m["k"] == W{P{b() - 99, 2}, 3}, m["k"])
	}
	{
		m := map[string]W{"k": {P{1, 2}, 3}}
		b := func() int { m["k"] = W{P{11, 2}, 3}; return 100 }
		fmt.Println("field of the element", m["k"].p == P{b() - 99, 2}, m["k"])
	}
	{
		m := map[int]P{1: {1, 2}}
		k := 1
		b := func() int { m[1] = P{11, 2}; return 100 }
		fmt.Println("variable key", m[k] == P{b() - 99, 2}, m[k])
	}
	{
		m := map[string]P{"k": {1, 2}}
		b := func() int { m["k"] = P{11, 2}; return 100 }
		if m["k"] == (P{b() - 99, 2}) {
			fmt.Println("in an if: equal")
		} else {
			fmt.Println("in an if: different")
		}
	}
	{
		m := map[string]P{"k": {1, 2}}
		b := func() int { m["k"] = P{11, 2}; return 100 }
		eq := m["k"] == P{b() - 99, 2}
		fmt.Println("assigned", eq)
	}
	{
		m := map[string]P{"k": {1, 2}}
		b := func() P { m["k"] = P{11, 2}; return P{1, 2} }
		fmt.Println("against the call itself", m["k"] == b(), m["k"])
	}
	{
		m := map[string]*P{"k": {1, 2}}
		b := func() int { m["k"] = &P{11, 2}; return 100 }
		fmt.Println("through a pointer element", *m["k"] == P{b() - 99, 2}, *m["k"])
	}
	{
		m := map[string][]P{"k": {{1, 2}}}
		b := func() int { m["k"] = []P{{11, 2}}; return 100 }
		fmt.Println("element of a slice in the map", m["k"][0] == P{b() - 99, 2}, m["k"][0])
	}
	{
		m := map[string]any{"k": P{1, 2}}
		b := func() int { m["k"] = P{11, 2}; return 100 }
		fmt.Println("an any element", m["k"] == any(P{b() - 99, 2}), m["k"])
	}
	{
		m := map[string]string{"k": "a"}
		b := func() string { m["k"] = "b"; return "a" }
		fmt.Println("a string element", m["k"] == b()+"", m["k"])
	}
}
