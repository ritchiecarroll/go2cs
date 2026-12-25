package main

import (
	"fmt"
	"runtime"
)

type quad [4]int
type box interface{}
type S struct {
	a [3]int
	n int
}
type holder struct {
	f [4]int
	g [][4]int
}

func as[T any](v any) (T, bool) {
	t, ok := v.(T)
	return t, ok
}

func must[T any](v any) T { return v.(T) }

func catch(label string, f func()) {
	defer func() {
		r := recover()
		if r == nil {
			fmt.Println(label, "no panic")
			return
		}
		_, isRuntime := r.(runtime.Error)
		_, isTAE := r.(*runtime.TypeAssertionError)
		err, isErr := r.(error)
		fmt.Println(label, "panics:", r, isRuntime, isTAE, isErr)
		if isErr {
			fmt.Println(label, "text:", err.Error())
		}
	}()
	f()
}

func zeros() {
	var x any = [3]int{1, 2, 3}
	v, ok := x.([4]int)
	v[3] = 7
	fmt.Println(v, ok, len(v), cap(v))
	for i := range v {
		v[i]++
	}
	fmt.Println(v, v == [4]int{1, 1, 1, 8})
	w := v
	w[0] = 9
	fmt.Println(v[0], w[0])
	g, ok := x.([2][3]string)
	g[1][2] = "z"
	fmt.Printf("%q %v %d %d\n", g, ok, len(g), len(g[0]))
	p, ok := x.(*[4]int)
	fmt.Println(p == nil, ok)
	s, ok := x.([][4]int)
	fmt.Println(s == nil, len(s), ok)
	s = append(s, [4]int{1})
	fmt.Println(s)
	m, ok := x.(map[string][4]int)
	fmt.Println(m == nil, len(m), m["a"], len(m["a"]), ok)
	c, ok := x.(chan [4]int)
	fmt.Println(c == nil, ok)
	q, ok := x.(quad)
	q[3] = 1
	fmt.Println(q, ok)
	a4, ok := x.([4]quad)
	a4[3][3] = 2
	fmt.Println(a4, ok)
	st, ok := x.([2]S)
	st[1].a[2] = 1
	fmt.Println(st, ok)
	e, ok := x.([0]int)
	fmt.Println(e, len(e), ok)
	ps, ok := x.([2]*[4]int)
	fmt.Println(ps[1] == nil, len(ps), ok)
	ss, ok := x.([2][]int)
	fmt.Println(ss[1] == nil, len(ss), ok)
	by, ok := x.([16]byte)
	fmt.Println(by, len(by[:]), ok)
	fn, ok := x.(func([4]int) [2]bool)
	fmt.Println(fn == nil, ok)

	if v, ok := x.([4]int); !ok {
		v[0] = 5
		fmt.Println("if", v)
	}
	var t [4]int
	t[1] = 3
	t, ok = x.([4]int)
	t[2] = 4
	fmt.Println("assign", t, ok)
	t2, _ := x.([4]int)
	t2[0] = 1
	fmt.Println("blank ok", t2)
	_, ok = x.([4]int)
	fmt.Println("blank value", ok)
	var h holder
	h.f, ok = x.([4]int)
	h.f[3] = 6
	h.g, ok = x.([][4]int)
	fmt.Println("field", h, ok)
	mm := map[string][4]int{}
	mm["k"], ok = x.([4]int)
	fmt.Println("map elem", mm, len(mm["k"]), ok)
	sl := make([][4]int, 1)
	sl[0], ok = x.([4]int)
	sl[0][3] = 1
	fmt.Println("slice elem", sl, ok)
	var arr2 [2][4]int
	arr2[1], ok = x.([4]int)
	arr2[1][3] = 1
	fmt.Println("array elem", arr2, ok)
	pt := new([4]int)
	*pt, ok = x.([4]int)
	pt[3] = 1
	fmt.Println("deref", *pt, ok)
	gz, ok := as[[4]int](x)
	gz[3] = 1
	fmt.Println("generic", gz, ok)
	gn, ok := as[[2][2]int](x)
	gn[1][1] = 1
	fmt.Println("generic nested", gn, ok)
	var nilI any
	nz, ok := nilI.([4]int)
	nz[3] = 1
	fmt.Println("nil iface", nz, ok)
	var b box = x
	bz, ok := b.([4]int)
	bz[3] = 1
	fmt.Println("box", bz, ok)
	hit, ok := x.([3]int)
	hit[0] = 9
	fmt.Println("hit copy", hit, x, ok)
	ph := &[3]int{1, 2, 3}
	var px any = ph
	phit, ok := px.(*[3]int)
	phit[0] = 9
	fmt.Println("ptr hit shares", ph[0], ok)

	ret := func() ([4]int, bool) {
		r, ok := x.([4]int)
		return r, ok
	}
	rv, _ := ret()
	rv[3] = 1
	fmt.Println("returned", rv)
	switch y := x.(type) {
	case [4]int:
		fmt.Println("switch [4]int", y)
	case [2]int, [5]int:
		fmt.Println("switch multi", y)
	default:
		fmt.Println("switch default", y)
	}
}

func panics() {
	var x any = [3]int{1, 2, 3}
	var b box = x
	var nilI any
	catch("[4]int", func() { fmt.Println(x.([4]int)) })
	catch("[2][3]int", func() { fmt.Println(x.([2][3]int)) })
	catch("*[3]int", func() { fmt.Println(x.(*[3]int)) })
	catch("[]int", func() { fmt.Println(x.([]int)) })
	catch("quad", func() { fmt.Println(x.(quad)) })
	catch("[3]int8", func() { fmt.Println(x.([3]int8)) })
	catch("box", func() { fmt.Println(b.([4]int)) })
	catch("nil", func() { fmt.Println(nilI.([4]int)) })
	catch("nil slice", func() { fmt.Println(nilI.([][4]int)) })
	catch("generic", func() { fmt.Println(must[[4]int](x)) })
	catch("generic hit", func() { fmt.Println(must[[3]int](x)) })
	catch("slice", func() { fmt.Println(any([][3]int{{1}}).([][4]int)) })
	catch("slice nested", func() { fmt.Println(any([][2][3]int{{}}).([][2][4]int)) })
	catch("ptr", func() { fmt.Println(any(new([3]int)).(*[4]int)) })
	catch("ptr ptr", func() { p := new([3]int); fmt.Println(any(&p).(**[4]int)) })
	catch("map", func() { fmt.Println(any(map[string][3]int{"a": {}}).(map[string][4]int)) })
	catch("map key", func() { fmt.Println(any(map[[3]int]bool{{}: true}).(map[[4]int]bool)) })
	catch("chan", func() { fmt.Println(any(make(chan [3]int)).(chan [4]int)) })
	catch("func", func() { fmt.Println(any(func([3]int) {}).(func([4]int))) })
	catch("func result", func() { fmt.Println(any(func() error { return nil }).(func() any)) })
	catch("struct", func() { fmt.Println(any(struct{ a [3]int }{}).(struct{ a [4]int })) })
	catch("array of quad", func() { fmt.Println(any([2]quad{}).([3]quad)) })
	catch("bytes", func() { fmt.Println(any([32]byte{}).([16]byte)) })
	catch("int to array", func() { fmt.Println(any(5).([4]int)) })
	catch("string to slice", func() { fmt.Println(any("s").([][4]int)) })
	catch("quad to array", func() { fmt.Println(any(quad{}).([4]int)) })
	catch("array to error", func() { fmt.Println(x.(error)) })
	catch("array to stringer", func() { fmt.Println(x.(fmt.Stringer)) })
	catch("hit", func() { fmt.Println(x.([3]int)) })
}

func main() {
	zeros()
	panics()
}
