// Literals of a type parameter over a struct, and its conversions to and from struct types, unnamed ones and ones that hold arrays.
package main

import (
	"fmt"

	"StructTypeParameterForms/lib"
)

type pt struct{ X, Y int }
type mix struct {
	A string
	B []int
	c *int
	D any
	F func() int
}
type gen[K comparable] struct {
	Key K
	M   map[K]int
}
type grid struct {
	Cells [3]int
	N     struct{ In [2]string }
}
type named struct {
	I interface{ Name() string }
	S struct{ N int }
	L []struct{ N int }
}
type named2 struct {
	I interface{ Name() string }
	S struct{ N int }
	L []struct{ N int }
}
type nm string

func (n nm) Name() string { return string(n) }

func lits[T ~struct {
	A string
	B []int
	c *int
	D any
	F func() int
}](n int) []T {
	p := &T{A: "p", c: &n}
	s := []T{{A: "e", B: []int{1}}, {"f", nil, nil, 5, nil}, T{D: "d", F: func() int { return n }}}
	m := map[string]T{"k": {A: "mk"}}
	ps := []*T{{A: "ptr"}}
	return append(s, *p, m["k"], *ps[0], T{})
}
func generic[K comparable, T ~struct {
	Key K
	M   map[K]int
}](k K) T {
	return T{Key: k, M: map[K]int{k: 1}}
}
func unnamed[T ~struct{ X, Y int }](v T) (int, T) {
	u := struct{ X, Y int }(v)
	u.X = 10
	w := T(u)
	return struct{ X, Y int }(w).X, T(struct{ X, Y int }{Y: 9})
}
func bound[T lib.XY](v T) T      { p := struct{ X, Y int }(v); p.Y++; return T(p) }
func either[T lib.Either](v T) T { p := lib.Pt(v); p.X *= 2; return T(p) }
func grids[T ~struct {
	Cells [3]int
	N     struct{ In [2]string }
}](v T) (T, T, grid) {
	t := T(v)
	g := grid(v)
	g.Cells[0] = 100
	u := T(g)
	g.Cells[1] = 200
	g.N.In[0] = "changed"
	w := T{Cells: g.Cells}
	g.Cells[2] = 300
	_ = t
	return u, w, g
}
func names[T ~struct {
	I interface{ Name() string }
	S struct{ N int }
	L []struct{ N int }
}](v T) string {
	n := named(v)
	n.S.N++
	n.L[0].N = 77
	back := T(n)
	n2 := named2(back)
	return fmt.Sprint(n.I.Name(), n2.S.N, n2.I.Name(), named(v).S.N, named(v).L[0].N)
}

func literals() {
	for _, v := range lits[mix](3) {
		f := -1
		if v.F != nil {
			f = v.F()
		}
		fmt.Println(v.A, v.B, v.c != nil, v.D, f)
	}
	fmt.Println(generic[string, gen[string]]("k"), generic[int, gen[int]](4))
	fmt.Println(unnamed(pt{1, 2}))
	fmt.Println(bound(pt{1, 2}), either(lib.Vec{3, 4}), either(lib.Pt{5, 6}))
	g := grid{Cells: [3]int{1, 2, 3}}
	fmt.Println(grids(g))
	fmt.Println(g)
	fmt.Println(names(named2{I: nm("n"), S: struct{ N int }{4}, L: []struct{ N int }{{1}}}))
	fmt.Println(lib.Make[pt](3), lib.Make[lib.Vec](4), lib.Copy(lib.Grid{[3]int{5}}))
	fmt.Printf("%T %T\n", lits[mix](1)[0], generic[int, gen[int]](4))
	fmt.Println(list[board](cells{[3]int{1, 2, 3}}))
	fmt.Println(held[inner](inner{cells{[3]int{1, 2, 3}}}))
	fmt.Println(pairs[pair[[2]int]](pair[[2]int]{[2]int{1, 2}}))
}

type board cells
type inner struct{ In cells }
type pair[E any] struct{ V E }

// Each result is a copy of its own: the write to the operand's array does not reach it, nor one to the result the operand.
func list[T ~struct{ Cells [3]int }](x cells) []T {
	t := T(x)
	x.Cells[0] = 100
	return []T{t, T(x)}
}
func held[T ~struct{ In cells }](x inner) ([]T, inner) {
	t := T(x)
	x.In.Cells[0] = 100
	u := inner(t)
	u.In.Cells[1] = 200
	return []T{t}, x
}
func pairs[P pair[E], E any](p pair[E]) P {
	q := P(p)
	p = pair[E]{}
	return q
}
