// A parallel assignment stores its targets from left to right, so a whole array or struct and one of its own elements or
// fields in one statement leave the part's value in the whole: `a, a[0] = d, 10`.
package main

import "fmt"

type arr [3]int
type holder struct {
	a [3]int
	n int
}
type outer struct {
	h    holder
	rows [2][3]int
	s    []int
}
type plain struct{ x, y int }
type nested struct {
	p plain
	a [2]int
}

var idx int
var g [3]int
var gh holder

func f() ([3]int, int)          { return [3]int{7, 8, 9}, 10 }
func fi() ([3]int, int)         { idx = 2; return [3]int{7, 8, 9}, 10 }
func fh() (holder, int)         { return holder{[3]int{1, 2, 3}, 4}, 10 }
func f3() ([3]int, int, int)    { return [3]int{7, 8, 9}, 10, 11 }
func fr() (int, [3]int, int)    { return 5, [3]int{7, 8, 9}, 11 }
func fs() ([]int, int)          { idx = 1; return []int{1, 2, 3}, 9 }
func bump() int                 { idx++; return idx }
func at(name string, i int) int { fmt.Print(name, " "); return i }

func generic[T any](d [3]T, v T) [3]T {
	var a [3]T
	a, a[1] = d, v
	return a
}

func param(a [3]int, p *[3]int, h *holder) {
	d := [3]int{7, 8, 9}
	a, a[0] = d, 10
	fmt.Println("param", a)
	*p, p[0] = d, 10
	fmt.Println("param ptr", *p)
	*h, h.n = holder{a: d}, 10
	fmt.Println("param holder", *h)
	*h, h.a[1] = holder{a: d}, 10
	fmt.Println("param holder el", *h)
}

func (h holder) set() holder {
	h, h.n = holder{}, 10
	return h
}

func (h *holder) pset(d [3]int) {
	h.a, h.a[0] = d, 10
	*h, h.n, h.a[2] = holder{a: d}, 11, 12
}

func result() (a [3]int, err error) {
	defer func() { a[1]++ }()
	a, a[0] = [3]int{7, 8, 9}, 10
	return
}

func main() {
	d := [3]int{7, 8, 9}
	var a [3]int
	a, a[0] = d, 10
	fmt.Println("arr", a)
	a[0], a = 11, d
	fmt.Println("el first", a)
	a, a[0], a[1] = d, 10, 11
	fmt.Println("two", a)
	a[2], a, a[0] = 1, d, 10
	fmt.Println("mixed", a)
	i := 1
	a, a[i] = d, 10
	fmt.Println("index", a)
	a, i, a[i] = d, 2, 10
	fmt.Println("index changes", a, i)
	a, a[a[0]-6] = d, 20
	fmt.Println("index in a", a)
	var b arr
	b, b[0] = arr{7, 8, 9}, 10
	fmt.Println("named", b)
	var h holder
	h, h.n = holder{}, 10
	fmt.Println("struct", h)
	h, h.a = holder{n: 1}, d
	fmt.Println("struct arr", h)
	h, h.a, h.a[2] = holder{n: 1}, d, 5
	fmt.Println("struct arr el", h)
	h.a, h.a[0] = d, 10
	fmt.Println("field", h)
	h.a, h.n = d, 12
	fmt.Println("field and other", h)
	var o outer
	o, o.h.n, o.rows[1][2], o.s = outer{}, 3, 4, []int{1}
	fmt.Println("outer", o)
	o.rows, o.rows[0], o.rows[1][0] = [2][3]int{}, d, 6
	fmt.Println("rows", o)
	o.rows[1], o.rows[1][0] = d, 6
	fmt.Println("row", o)
	a, a[0] = f()
	fmt.Println("call", a)
	a, a[idx] = fi()
	fmt.Println("call index", a, idx)
	a, a[0], a[1] = f3()
	fmt.Println("call3", a)
	a[2], a, a[1] = fr()
	fmt.Println("callr", a)
	h, h.n = fh()
	fmt.Println("call holder", h)
	idx = 0
	rows := [4][3]int{}
	rows[idx], h.n = fi()
	fmt.Println("rows idx", rows, h.n)
	idx = 0
	rows[idx], rows[idx][1] = fi()
	fmt.Println("rows idx el", rows)
	idx = 0
	ss := [4][]int{}
	ps := [4]*[]int{&ss[0], &ss[1], &ss[2], &ss[3]}
	*ps[idx], idx = fs()
	fmt.Println("headers", ss, idx)
	*ps[0], ss[0] = []int{1}, []int{2}
	fmt.Println("header twice", ss)
	ss[0], *ps[0] = []int{1}, []int{2}
	fmt.Println("header twice b", ss)
	*ps[0], ss[0][0] = []int{5}, 6
	fmt.Println("header el", ss)
	p := &a
	*p, p[0] = d, 10
	fmt.Println("ptr", a)
	*p, a[1] = d, 10
	fmt.Println("ptr var", a)
	a, p[1] = d, 13
	fmt.Println("var ptr", a)
	pe := &a[2]
	a, *pe = d, 14
	fmt.Println("el ptr", a)
	hp := &h
	*hp, hp.n = holder{a: d}, 10
	fmt.Println("hp", h)
	hp.a, hp.a[0] = d, 10
	fmt.Println("hp.a", h)
	h, hp.n = holder{}, 15
	fmt.Println("h hp", h)
	pn := &h.n
	h, *pn = holder{}, 16
	fmt.Println("h pn", h)
	sl := a[:]
	a, sl[1] = d, 17
	fmt.Println("slice", a, sl)
	sh := []holder{{}, {}}
	sh[1], sh[1].n = holder{a: d}, 18
	fmt.Println("sh", sh)
	sh[0], sh[1] = sh[1], sh[0]
	fmt.Println("swap", sh)
	sh[at("a", 0)], sh[at("b", 0)].n = holder{a: d}, at("c", 19)
	fmt.Println("sh calls", sh)
	g, g[0] = d, 10
	gh, gh.n = holder{a: d}, 10
	fmt.Println("global", g, gh)
	fmt.Println(generic([3]string{"a", "b", "c"}, "z"))
	param(a, &a, &h)
	fmt.Println(h.set())
	h.pset(d)
	fmt.Println(h)
	fmt.Println(result())
	fn := func() { a, a[0] = d, 20 }
	fn()
	fmt.Println("closure", a)
	for a, a[0] = d, 0; a[0] < 3; a, a[0] = d, a[0]+1 {
		fmt.Print(a, " ")
	}
	fmt.Println()
	if a, a[1] = d, 30; a[1] == 30 {
		fmt.Println("if", a)
	}
	var pl plain
	pl, pl.x = plain{1, 2}, 3
	fmt.Println("plain", pl)
	var ne nested
	ne, ne.p, ne.p.y = nested{}, plain{1, 2}, 3
	fmt.Println("nested", ne)
	m := map[string]int{}
	a, m["k"], a[0] = d, 5, 6
	fmt.Println("map", a, m)
	c, a, e := d, d, 4
	a, e, a[0] = c, a[0], e
	fmt.Println("reads", a, c, e)
	a, a[0] = [3]int{1, 2, 3}, a[1]
	fmt.Println("lit", a)
	a, a[bump()%3] = d, bump()
	fmt.Println("bump", a, idx)
	var arrs [2]arr
	arrs, arrs[0], arrs[0][1] = [2]arr{}, arr{1, 2, 3}, 9
	fmt.Println("arrs", arrs)
	var x any
	x, a, a[2] = d, d, 77
	fmt.Println("any", x, a)
	func() {
		defer func() { fmt.Println("panic", recover(), a) }()
		k := 5
		a, a[k] = [3]int{1, 1, 1}, 10
	}()
}
