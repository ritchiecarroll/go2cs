package main

import (
	"fmt"
	"reflect"
)

// A func that reflect.MakeFunc makes gets a copy of each argument, and its caller a copy of each result. Both shared the
// array of the other side.

type S struct {
	N int
	A [2]int
}
type Shower interface{ Show() int }

func (s S) Show() int { return s.A[0] }

func mk[F any](body func([]reflect.Value) []reflect.Value) F {
	return reflect.MakeFunc(reflect.TypeFor[F](), body).Interface().(F)
}

type vals = []reflect.Value

type arr [2]int

type deep struct {
	S
	M [2][2]int
	P *int
}

func main() {
	same := func(a vals) vals { return a }
	x, s := [3]int{1, 2, 3}, S{1, [2]int{2, 3}}
	y := mk[func([3]int) [3]int](same)(x)
	y[0] = 100
	t := mk[func(S) S](same)(s)
	s.A[0] = 50
	fmt.Println("back", x, y, s, t)

	var kept vals
	keep := func(a vals) vals { kept = append(kept, a...); return nil }
	mk[func([3]int, S, *S, []int, any, Shower)](keep)(x, s, &s, x[:], x, s)
	x[1], s.A[1] = 200, 60
	for i, k := range kept {
		if i == 2 {
			fmt.Println("kept", k.Elem(), k.CanAddr(), k.CanSet())
			continue
		}
		fmt.Println("kept", k, k.CanAddr(), k.CanSet())
	}
	p, q := [2]int{1, 1}, [2]int{2, 2}
	r, u := mk[func(a, b [2]int) ([2]int, [2]int)](func(a vals) vals { return vals{a[1], a[0]} })(p, q)
	p[0], q[0] = 7, 8
	r[1] = 9
	fmt.Println("swap", p, q, r, u)

	// the result is a variable: the function keeps the variable and the caller gets a copy
	var held = [2]int{1, 2}
	var hs = S{1, [2]int{1, 2}}
	get := mk[func() ([2]int, S)](func(vals) vals { return vals{reflect.ValueOf(&held).Elem(), reflect.ValueOf(&hs).Elem()} })
	a, b := get()
	a[0], b.A[0] = 10, 20
	held[1], hs.A[1] = 30, 40
	fmt.Println("variable", a, b, held, hs)
	one := mk[func() [2]int](func(vals) vals { return vals{reflect.ValueOf(&held).Elem()} })
	c := one()
	d := one()
	c[0] = 77
	fmt.Println("one", c, d, held)
	var cache = reflect.ValueOf([2]int{5, 6})
	cg := mk[func() [2]int](func(vals) vals { return vals{cache} })
	e := cg()
	e[0] = 55
	fmt.Println("cached", e, cg(), cache)
	// variadic, a method value, Call of a made func, a func in a func
	var vk vals
	va := mk[func(x [2]int, xs ...[2]int) [2]int](func(a vals) vals { vk = append(vk, a...); return vals{a[1].Index(0)} })
	l := [][2]int{{1, 2}, {3, 4}}
	h := va(p, l...)
	p[0], l[0][0] = 70, 71
	h[1] = 72
	fmt.Println("variadic", h, vk[0], vk[1], l)
	fv := reflect.MakeFunc(reflect.TypeFor[func([2]int) [2]int](), same)
	in := [2]int{1, 2}
	o := fv.Call(vals{reflect.ValueOf(in)})[0]
	o2 := fv.Call(vals{reflect.ValueOf(&in).Elem()})[0]
	in[0] = 5
	fmt.Println("call", o, o2, in, o.CanSet())
	func() {
		z := [2]int{1, 2}
		defer mk[func([2]int)](func(a vals) vals { fmt.Println("deferred", a[0], z); return nil })(z)
		z[0] = 3
	}()
	m := map[string][2]int{}
	mk[func([2]int)](func(a vals) vals { reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("k"), a[0]); return nil })(in)
	in[1] = 6
	fmt.Println("stored", m, in)

	// a named array for an unnamed one, arrays of arrays, a struct that embeds one
	na := arr{1, 2}
	nb := mk[func([2]int) arr](same)(na)
	nc := mk[func(arr) [2]int](same)(na)
	na[0], nb[1] = 11, 12
	fmt.Println("named", na, nb, nc)
	da := deep{s, [2][2]int{{1, 2}, {3, 4}}, new(int)}
	db := mk[func(deep) deep](same)(da)
	dm := mk[func([2][2]int) [2][2]int](same)(da.M)
	da.A[0], da.M[0][0], db.M[1][1], dm[1][0], *da.P = -1, -2, -3, -4, 5
	fmt.Println("deep", da.S, da.M, db.S, db.M, dm, *db.P)
	nine := mk[func(a, b, c, d, e, f, g, h, i [1]int) (a1, b1, c1, d1, e1, f1, g1, h1, i1 [1]int)](same)
	w := [1]int{3}
	_, _, _, _, _, _, _, r8, r9 := nine(w, w, w, w, w, w, w, w, w)
	w[0], r8[0] = 4, 5
	fmt.Println("nine", w, r8, r9)
}
