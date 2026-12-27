// ArrayAliasBox: a local variable of an ALIAS of an array type (`type vec = [4]int`) whose address is taken, or that a
// function literal uses, lives in a box, and the box holds an array of the type's length.
package main

import (
	"fmt"

	"ArrayAliasBox/lib"
)

type vec = [4]int
type vecAlias = vec
type grid = [2]vec
type names = [2]string
type point struct{ x, y int }
type points = [2]point
type holder struct {
	v vec
	n int
}
type holders = [2]holder
type empty = [0]int
type pair[T any] = [2]T
type defined [4]int
type wrapped vec

var global vec

func set(p *vec) { p[1] = 5 }

func sum(v vec) (n int) {
	for _, x := range v {
		n += x
	}
	return
}

func result() (v vec, err error) {
	set(&v)
	return
}

func single() (v vec) {
	p := &v
	p[3] = 8
	return
}

func deferred() (v vec, err error) {
	defer func() { v[0]++ }()
	return
}

func parameter(v vec) vec {
	set(&v)
	return v
}

func address() {
	var v vec
	set(&v)
	fmt.Println("address", v, sum(v), v == vec{0, 5}, v == [4]int{0, 5})

	var r vec
	p := &r
	n := 0
	for range r {
		n++
	}
	fmt.Println("read", r, *p, len(p), n, r == vec{}, fmt.Sprintf("%T", r))

	var e vec
	q := &e[2]
	*q = 3
	fmt.Println("element", e)

	var c vec
	pc := &c
	fmt.Println("copy", copy(c[:], []int{1, 2, 3}), *pc)

	var a, b vec
	set(&a)
	b = a
	set(&b)
	b[0] = 1
	fmt.Println("two", a, b)

	var aa vecAlias
	set(&aa)
	fmt.Println("alias of alias", aa)
}

func literal() {
	var v vec
	f := func() { v[1]++ }
	f()
	f()
	fmt.Println("literal writes", v)

	var r vec
	g := func() int { return len(r) + r[1] }
	fmt.Println("literal reads", g(), r)

	var w vec
	h := func() { w = vec{1, 2, 3, 4} }
	h()
	fmt.Println("literal assigns", w)

	var fs []func() vec
	for i := range 3 {
		var each vec
		each[i] = i + 1
		fs = append(fs, func() vec { each[3]++; return each })
	}
	for _, f := range fs {
		f()
		fmt.Println("loop", f())
	}
}

func elements() {
	var g grid
	set(&g[1])
	fmt.Println("grid", g, len(g[0]))

	var s names
	ps := &s
	ps[0] = "a"
	fmt.Printf("names %q\n", s)

	var pt points
	pp := &pt[1]
	pp.y = 3
	fmt.Println("points", pt)

	var hs holders
	set(&hs[1].v)
	hs[0].n = 2
	fmt.Println("holders", hs)

	var bg grid
	pbg := &bg
	pbg[1][2] = 7
	fmt.Println("boxed grid", bg, len(bg[0]))

	var bh holders
	pbh := &bh
	pbh[0].v[3] = 1
	fmt.Println("boxed holders", bh, len(bh[1].v))

	var none empty
	pn := &none
	fmt.Println("empty", none, len(pn))

	var gen pair[string]
	pg := &gen
	pg[1] = "b"
	fmt.Printf("generic %q\n", gen)

	var hash lib.Hash
	lib.Fill(&hash)
	fmt.Println("other package", hash)
}

func controls() {
	var plain vec
	plain[2] = 4
	fmt.Println("plain", plain)

	set(&global)
	fmt.Println("global", global)

	lit := vec{2: 1}
	set(&lit)
	fmt.Println("literal value", lit)

	n := new(vec)
	set(n)
	fmt.Println("new", *n)

	var d defined
	pd := &d
	pd[1] = 5
	fmt.Println("defined", d)

	var w wrapped
	pw := &w
	pw[1] = 5
	fmt.Println("defined over alias", w)

	var id lib.IDAlias
	pi := &id
	pi[2] = 9
	fmt.Println("alias of defined", id)

	var written [4]int
	set(&written)
	fmt.Println("written out", written)
}

func main() {
	fmt.Println(result())
	fmt.Println(single())
	fmt.Println(deferred())
	fmt.Println(parameter(vec{3}))
	address()
	literal()
	elements()
	controls()
}
