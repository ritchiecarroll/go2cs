package main

import (
	"fmt"
	"reflect"
)

// reflect.Value.Convert makes a new value. From an addressable Value of an array, or of a struct with an array in it, it
// handed out the array of the variable.

type S struct {
	N int
	A [2]int
}

func (s S) Show() int { return s.A[0] }

type S2 struct {
	N int
	A [2]int
}

type Arr [2]int

func (a Arr) Show() int { return a[0] }

type Grid [2][2]int

type Outer struct {
	S
	G Grid
	P *[2]int
}

type Shower interface{ Show() int }

type Box[T any] struct{ V [2]T }

func main() {
	anyT, showT := reflect.TypeFor[any](), reflect.TypeFor[Shower]()
	x, s, g := [2]int{1, 2}, S{1, [2]int{2, 3}}, Grid{{1, 2}, {3, 4}}
	o := Outer{s, g, &x}
	b := Box[int]{[2]int{1, 2}}
	a := Arr{1, 2}
	vx, vs, vg, vo, vb, va := reflect.ValueOf(&x).Elem(), reflect.ValueOf(&s).Elem(), reflect.ValueOf(&g).Elem(), reflect.ValueOf(&o).Elem(), reflect.ValueOf(&b).Elem(), reflect.ValueOf(&a).Elem()
	out := []reflect.Value{
		vx.Convert(anyT), vs.Convert(anyT), vg.Convert(anyT), vo.Convert(anyT), vb.Convert(anyT), va.Convert(anyT),
		vs.Convert(showT), va.Convert(showT), vo.Convert(showT),
		vx.Convert(reflect.TypeFor[Arr]()), va.Convert(reflect.TypeFor[[2]int]()), vs.Convert(reflect.TypeFor[S2]()),
		vg.Convert(reflect.TypeFor[[2][2]int]()), vx.Convert(vx.Type()), vs.Convert(vs.Type()), vo.Convert(vo.Type()),
		vs.Field(1).Convert(anyT), vs.Field(1).Convert(reflect.TypeFor[Arr]()), vo.Field(1).Index(1).Convert(anyT),
		vo.Field(0).Convert(showT), vo.Field(2).Elem().Convert(anyT),
	}
	x[0], s.A[0], g[1][0], b.V[0], a[0] = 100, 200, 300, 400, 500
	o.A[0], o.G[1][0] = 600, 700
	for i, v := range out {
		if v.Type() == reflect.TypeFor[any]() && v.Elem().Type() == reflect.TypeFor[Outer]() || v.Type() == reflect.TypeFor[Shower]() && v.Elem().Type() == reflect.TypeFor[Outer]() {
			c := v.Interface().(Outer)
			fmt.Println(i, v.CanAddr(), c.S, c.G, c.P == &x)
			continue
		}
		if v.Type() == reflect.TypeFor[Outer]() {
			fmt.Println(i, v.CanAddr(), v.Field(0), v.Field(1))
			continue
		}
		fmt.Println(i, v.CanAddr(), v.Type(), v)
	}

	// an element of a slice, of a map, a variable of an interface type, and a write through reflect itself
	rows := [][2]int{{1, 2}, {3, 4}}
	e := reflect.ValueOf(rows).Index(1)
	c, d := e.Convert(anyT), e.Convert(reflect.TypeFor[Arr]())
	e.Index(0).SetInt(30)
	m := reflect.ValueOf(map[string][2]int{"k": {5, 6}}).MapIndex(reflect.ValueOf("k")).Convert(reflect.TypeFor[Arr]())
	var i any = [2]int{7, 8}
	n := reflect.ValueOf(&i).Elem().Convert(anyT)
	i = 9
	fmt.Println(c, d, rows, m, n)

	// what was converted is the program's own when it comes out again
	p := reflect.ValueOf([2]int{1, 2})
	q := p.Convert(reflect.TypeFor[Arr]())
	r := q.Interface().(Arr)
	r[0] = 10
	t := reflect.New(q.Type()).Elem()
	t.Set(q)
	t.Index(1).SetInt(20)
	fmt.Println(p, q, r, t)

	// a pointer, a slice and a map share as in Go
	sl := []int{1, 2}
	type ints []int
	u := reflect.ValueOf(&sl).Elem().Convert(reflect.TypeFor[ints]())
	w := reflect.ValueOf(&sl).Elem().Convert(reflect.TypeFor[[2]int]())
	z := reflect.ValueOf(&sl).Elem().Convert(reflect.TypeFor[*[2]int]())
	sl[0] = 11
	fmt.Println(u, w, z.Elem())
}
