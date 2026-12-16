package main

import "fmt"

// A DEFINED map type whose key or value is an anonymous struct or interface. The component is lifted
// to a named type, as a defined array's element is (NamedArrayAnonElement), so the map's own
// declaration and every literal of it reference a named type, not a raw `struct{…}`. A defined slice
// or array whose element reaches an anonymous struct or interface through a composition (a map, a
// pointer, another slice) lifts that struct or interface the same way.

// A function above the map it builds: the map's lift is still pending when the literal is visited,
// so the literal adopts the name the declaration records.
func use() int {
	u := U{"a": {X: 1}}
	return u["a"].X
}

// The same order for a slice of such maps.
func useSlice() int {
	s := S{{"a": {W: 6}}}
	return s[0]["a"].W
}

type S []map[string]struct{ W int }

type U map[string]struct{ X int }

type K map[struct{ A, B int }]string

type B map[struct{ K int }]struct{ V string }

type P map[string]*struct{ Z int }

type I map[string]interface{ M() int }

type A [2]*struct{ Q int }

type Q [][]struct{ R int }

type F []map[string]interface{ M() int }

// A component reaching two anonymous structs lifts both: a nested map's key and its value, under a map
// and under a slice.
type N map[string]map[struct{ C int }]struct{ D int }

type T []map[struct{ E int }]struct{ G int }

type v struct{ n int }

func (x v) M() int { return x.n }

func main() {
	k := K{{A: 1, B: 2}: "x"}
	b := B{{K: 1}: {V: "one"}}
	p := P{"a": {Z: 5}}
	i := I{"a": v{4}}

	type L map[int]struct{ Y int }
	l := L{1: {Y: 9}}
	a := A{{Q: 7}, nil}
	q := Q{{{R: 8}}}
	f := F{{"a": v{3}}}
	n := N{"a": {{C: 1}: {D: 2}}}
	t := T{{{E: 3}: {G: 4}}}

	for key, val := range k {
		fmt.Println(key.A, key.B, val)
	}

	fmt.Println(use(), k[struct{ A, B int }{1, 2}], b[struct{ K int }{1}].V, p["a"].Z, i["a"].M(), l[1].Y)
	fmt.Println(useSlice(), a[0].Q, a[1] == nil, q[0][0].R, f[0]["a"].M())
	fmt.Println(n["a"][struct{ C int }{1}].D, len(n["a"]), t[0][struct{ E int }{3}].G, len(t))
}
