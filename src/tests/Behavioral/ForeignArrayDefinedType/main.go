package main

import (
	"fmt"
	"sort"

	"go2cs/ForeignArrayDefinedType/lib"
)

// A type defined over another package's array type has that array's elements, in the other package's names: `type arr lib.Arr`
// with `type Arr [2]Item`. It is indexed, sliced, ranged over, compared, copied and converted as an array of lib.Item.

type arr lib.Arr
type arr2 arr
type deep lib.Deep
type ptrs lib.Ptrs
type grid lib.Grid
type of lib.Of
type maps lib.Maps
type funcs lib.Funcs
type ints lib.Ints
type pair[T any] lib.Pair[T]
type itemPair lib.Pair[lib.Item]
type needies lib.Needies

func (a *arr) bump() {
	for i := range a {
		a[i].N++
	}
}

func (a arr) Len() int { return len(a) }

// The slice of another package, beside it.
type byN lib.Items

func (s byN) Len() int           { return len(s) }
func (s byN) Less(i, j int) bool { return s[i].N < s[j].N }
func (s byN) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

func main() {
	i := lib.Item{N: 1}
	a := arr{i, {N: 2}}
	a[1].N++
	b := a
	b[0].N = 9
	fmt.Println(a, b, a == b, a == arr{{N: 1}, {N: 3}}, a.Len(), cap(a))
	b.bump()
	fmt.Println(b, lib.Arr(b).Sum(), arr(lib.Arr{i}))
	for k, v := range a {
		fmt.Println(k, v.N)
	}
	s := a[:]
	s[0].N = 5
	fmt.Println(a, len(s), s[1:])
	q := &a[1]
	q.N = 6
	fmt.Println(a)

	c := arr2(a)
	c[0].N = 7
	fmt.Println(c, a, len(c))
	d := deep{{N: 1}}
	d[1] = i
	fmt.Println(d, lib.Deep(d))

	p := ptrs{&i}
	p[0].N = 8
	fmt.Println(i, p[1] == nil, *lib.Ptrs(p)[0])

	var g grid
	g[1][2].N = 7
	h := g
	h[1][2].N++
	fmt.Println(g, h, len(g[0]), lib.Grid(g) == lib.Grid(h))

	var o of
	o[1][1].N = 8
	fmt.Println(o, o[1].Sum())

	m := maps{{i: {&i}}}
	fmt.Println(len(m), m[0][i][0].N, m[1] == nil)

	f := funcs{func(x lib.Item) lib.Item { x.N *= 2; return x }}
	fmt.Println(f[0](i), f[1] == nil)

	x := ints{1, 2}
	fmt.Println(x, lib.Ints(x))

	r := pair[string]{"a"}
	r[1] = "b"
	fmt.Println(r, len(r), lib.Pair[string](r))
	t := itemPair{i}
	t[1].N = 3
	fmt.Println(t)

	var n needies
	n[1].B[1] = 4
	fmt.Println(n, len(n[0].B))

	var v any = a
	_, isArr := v.(arr)
	_, isLib := v.(lib.Arr)
	fmt.Printf("%T %v %v %+v\n", v, isArr, isLib, v)

	z := byN{{N: 3}, {N: 1}, {N: 2}}
	sort.Sort(z)
	fmt.Println(z)

	unnamed()
}

func last(a [2]int) int  { return a[1] }
func same(x ints) [2]int { return x }

// The type and the unnamed array convert to each other, `[2]int(x)` and `ints(u)`, each with a copy, and compare; and an
// element of a composite literal is written without its type.
func unnamed() {
	x := ints{1, 2}
	u := [2]int(x)
	u[0] = 5
	back := ints(u)
	back[1] = 6
	fmt.Println(x, u, back, last([2]int(x)), last(x), same(x))
	fmt.Println(x == u, u == back, x != u, ints(u) == x, x == [2]int{1, 2})

	var y ints = [2]int{3, 4}
	var w [2]int = y
	w[0] = 7
	y[1] = 8
	fmt.Println(y, w)

	a := arr2([2]lib.Item{{N: 1}, {N: 2}})
	items := [2]lib.Item(a)
	items[0].N = 3
	g := grid([2][3]lib.Item{{{N: 4}}})
	fmt.Println(a, items, g, [2][3]lib.Item(g)[0][0], pair[string]([2]string{"a"}))

	l := []ints{{1}, u, {1: 2}}
	l[1][0] = 9
	m := map[string]ints{"a": {1, 2}, "b": {1: 3}}
	k := map[ints]string{{1}: "one", {0, 2}: "two"}
	p := []*arr{{{N: 1}}, {}}
	fmt.Println(l, u, m, k[ints{1}], k[[2]int{0, 2}], [2]ints{{4}, 1: {5}}, []pair[int]{{1, 2}, {3}}, *p[0], p[1][1])

	q := (*[2]int)(&x)
	q[0] = 10
	fmt.Println(x)
}
