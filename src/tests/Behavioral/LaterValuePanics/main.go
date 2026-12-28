package main

import "fmt"

type node struct {
	v int
	w int
	a [3]int
}

var (
	g    int
	gs   = []int{1, 2, 3}
	gm   = map[int]int{}
	zero int
	nine = 9
)

func try(name string, f func()) {
	defer func() { fmt.Println(name, "recovered:", recover()) }()
	f()
	fmt.Println(name, "went on")
}

func index(x []int, k int) (n int) {
	defer func() { fmt.Println("index", n, recover()) }()
	n = 1
	n, v := 2, x[k]
	return n + v
}

func divide(k int) (n int, s string) {
	defer func() { fmt.Println("divide", n, s, recover()) }()
	n, s = 1, "a"
	n, s, v := 2, "b", 10/k
	return n + v, s
}

func modulo(k int) (n int) {
	defer func() { fmt.Println("modulo", n, recover()) }()
	n, v := 2, 10%k
	return n + v
}

func constant(k int) (n int, f float64) {
	defer func() { fmt.Println("constant", n, f, recover()) }()
	n, v := 2, k/2
	f, w := 1.5, float64(k)/f
	return n + v, f + w
}

func assert(i any) (n int) {
	defer func() { fmt.Println("assert", n, recover() != nil) }()
	n, s := 2, i.(string)
	return n + len(s)
}

func deref(p *int) (n int) {
	defer func() { fmt.Println("deref", n, recover()) }()
	n, v := 2, *p
	return n + v
}

func field(p *node) (n int) {
	defer func() { fmt.Println("field", n, recover()) }()
	n, v := 2, p.w
	return n + v
}

func slice(x []int, k int) (n int) {
	defer func() { fmt.Println("slice", n, recover() != nil) }()
	n, v := 2, x[k:]
	return n + len(v)
}

func toArray(x []int) (n int) {
	defer func() { fmt.Println("toArray", n, recover() != nil) }()
	n, v := 2, [4]int(x)
	return n + len(v)
}

func shift(k int) (n int) {
	defer func() { fmt.Println("shift", n, recover() != nil) }()
	n, v := 2, 1<<k
	return n + v
}

func ushift(k uint) (n int) {
	defer func() { fmt.Println("ushift", n, recover() != nil) }()
	n, v := 2, 1<<k
	return n + v
}

func compare(a, b any) (n int) {
	defer func() { fmt.Println("compare", n, recover() != nil) }()
	n, v := 2, a == b
	fmt.Println(v)
	return n
}

func lookup(m map[any]int, k any) (n int) {
	defer func() { fmt.Println("lookup", n, recover() != nil) }()
	n, v := 2, m[k]
	return n + v
}

func call(x []int, k int) (n int) {
	defer func() { fmt.Println("call", n, recover()) }()
	n, v := 2, at(x, k)
	return n + v
}

func at(x []int, k int) int { return x[k] }

func blank(x []int, k int) (n int) {
	defer func() { fmt.Println("blank", n, recover()) }()
	n, _ = 2, x[k]
	return n
}

func middle(x []int, k int) (n, m int) {
	defer func() { fmt.Println("middle", n, m, recover()) }()
	n, v, m := 2, x[k], 3
	return n + v, m
}

func first(x []int, k int) (n int) {
	defer func() { fmt.Println("first", n, recover()) }()
	v, n := x[k], 2
	return n + v
}

func strs(x []int, k int) (s string) {
	defer func() { fmt.Printf("strs %q %v\n", s, recover()) }()
	s, v := "new", x[k]
	return s + fmt.Sprint(v)
}

func ptr(x []int, k int) (p *int, e error) {
	defer func() { fmt.Println("ptr", p == nil, e, recover()) }()
	p, v := &x[0], x[k]
	fmt.Println(v)
	return p, e
}

func iface(x []int, k int) (e error, a any) {
	defer func() { fmt.Println("iface", e, a, recover()) }()
	e, v := fmt.Errorf("x"), x[k]
	a, w := v, x[k+7]
	return e, w
}

func fn(x []int, k int) (f func() int) {
	defer func() { fmt.Println("fn", f == nil, recover()) }()
	f, v := func() int { return 1 }, x[k]
	fmt.Println(v)
	return f
}

func loop(x []int) (n int) {
	defer func() { fmt.Println("loop", n, recover()) }()
	for i := 0; ; i++ {
		n, v := i, x[i]
		_, _ = n, v
	}
}

func inIf(x []int, k int) (n int) {
	defer func() { fmt.Println("inIf", n, recover()) }()
	if n, v := 2, x[k]; v > 0 {
		return n
	}
	return 0
}

func inInit(x []int, k int) (n int) {
	defer func() { fmt.Println("inInit", n, recover()) }()
	for n, _ = 2, x[k]; n < 5; n, _ = n+1, x[k+n] {
	}
	return n
}

// clauses has a blank target in the header of a for.
func clauses(k int) {
	var n int
	for n, _ = 2, k; n < 4; n++ {
	}
	fmt.Println(n)
	for _, n = k, 1; n < 4; n, _ = n+1, k {
	}
	fmt.Println(n)
	for _, n, _ = k, 1, k; n < 4; _, _, n = k, k, n+2 {
	}
	fmt.Println(n)
	for i, _ := 0, k; i < 1; i++ {
		fmt.Println(i)
	}
	if n, _ = 7, k; n > k {
		fmt.Println(n)
	}
}

func main() {
	clauses(3)
	x := []int{1, 2, 3}
	for _, k := range []int{1, 9} {
		try("index", func() { fmt.Println(index(x, k)) })
		try("slice", func() { fmt.Println(slice(x, k)) })
		try("call", func() { fmt.Println(call(x, k)) })
		try("blank", func() { fmt.Println(blank(x, k)) })
		try("middle", func() { fmt.Println(middle(x, k)) })
		try("first", func() { fmt.Println(first(x, k)) })
		try("strs", func() { fmt.Println(strs(x, k)) })
		try("ptr", func() { p, e := ptr(x, k); fmt.Println(p == nil, e) })
		try("iface", func() { fmt.Println(iface(x, k)) })
		try("fn", func() { fmt.Println(fn(x, k) == nil) })
		try("inIf", func() { fmt.Println(inIf(x, k)) })
		try("inInit", func() { fmt.Println(inInit(x, k)) })
	}
	for _, k := range []int{2, 0} {
		try("divide", func() { fmt.Println(divide(k)) })
		try("modulo", func() { fmt.Println(modulo(k)) })
		try("constant", func() { fmt.Println(constant(k)) })
	}
	try("assert", func() { fmt.Println(assert("abc")) })
	try("assert", func() { fmt.Println(assert(3)) })
	try("deref", func() { v := 3; fmt.Println(deref(&v)) })
	try("deref", func() { fmt.Println(deref(nil)) })
	try("field", func() { fmt.Println(field(&node{w: 4})) })
	try("field", func() { fmt.Println(field(nil)) })
	try("toArray", func() { fmt.Println(toArray(x)) })
	try("shift", func() { fmt.Println(shift(-1)) })
	try("shift", func() { fmt.Println(shift(3)) })
	try("ushift", func() { fmt.Println(ushift(3)) })
	try("compare", func() { fmt.Println(compare(1, 1)) })
	try("compare", func() { fmt.Println(compare([]int{}, []int{})) })
	try("lookup", func() { fmt.Println(lookup(map[any]int{1: 2}, 1)) })
	try("lookup", func() { fmt.Println(lookup(map[any]int{1: 2}, []int{})) })
	try("loop", func() { fmt.Println(loop(x)) })

	c := 1
	try("captured", func() { var v int; c, v = 7, x[nine]; _ = v })
	fmt.Println("captured", c)
	func() {
		defer func() { recover() }()
		c, v := 8, x[nine]
		_, _ = c, v
	}()
	fmt.Println("shadowed", c)
	try("captured blank", func() { c, _ = 9, 10/zero })
	fmt.Println("captured blank", c)
	try("package", func() { g, _ = 1, x[nine] })
	var i any = 3
	try("package 2", func() { g, _ = 1, i.(string) != "" })
	fmt.Println("package", g)
	m := map[int]int{}
	var p *int
	n := &node{}
	try("map", func() { m[0], _ = 1, *p })
	try("map 2", func() { gm[0], _ = 1, x[nine] })
	try("element", func() { x[0], _ = 100, x[nine] })
	try("element 2", func() { gs[0], _ = 100, 7/zero })
	try("field 2", func() { n.v, _ = 100, x[nine] })
	try("array", func() { n.a[1], _ = 100, x[nine] })
	try("ptr field", func() { (*n).w, _ = 100, *p })
	q := &c
	try("star", func() { *q, _ = 100, x[nine] })
	fmt.Println(m, gm, x, gs, *n, c)

	// a function on the right sees the old value
	see := func(what string) int { fmt.Println(what, m[0], x[0], n.v, n.a[1], *q); return 1 }
	m[0], _ = 5, see("map")
	x[0], _ = 5, see("element")
	n.v, _ = 5, see("field")
	n.a[1], _ = 5, see("array")
	*q, _ = 5, see("star")
	_, m[0] = see("after"), 6
	x[1], _, x[2] = 7, see("three"), 8
	fmt.Println(m, x, *n, c)

	// as Go already: every target takes a value
	try("two", func() { m[0], c = 1, *p })
	try("two el", func() { m[0], x[1] = 1, x[nine] })
	fmt.Println(m, x, c)
	receivers()
	boxed()
	boxedValues()
}
