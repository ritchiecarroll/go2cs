package main

import (
	"fmt"
	"reflect"
)

type A [3]int

type S struct{ a [3]int }

func zero[T any]() T          { var z T; return z }
func mk[T any](n int) []T     { return make([]T, n) }
func ptr[T any]() *T          { return new(T) }
func recv[T any](c chan T) T  { return <-c }
func mkmap[T any]() map[int]T { return map[int]T{1: zero[T]()} }

func is(label string, v any) {
	a, x := v.([3]int)
	_, y := v.([4]int)
	_, z := v.([0]int)
	fmt.Println(label, x, y, z, len(a))
}

func main() {
	ch := make(chan [3]int)
	close(ch)
	v := <-ch
	is("closed", v)
	is("zero", zero[[3]int]())
	is("zero0", zero[[0]int]())
	is("real0", [0]int{})
	u := v
	is("copy", u)
	uu := u
	is("copy2", uu)
	arr := [2][3]int{}
	is("elem", arr[0])
	var sw any = zero[[3]int]()
	switch x := sw.(type) {
	case [4]int:
		fmt.Println("switch [4]int", len(x))
	case [3]int:
		fmt.Println("switch [3]int", len(x))
	}
	a := sw.([3]int)
	a[1] = 5
	fmt.Println(a, len(a))
	_, p3 := any(ptr[[3]int]()).(*[3]int)
	_, p4 := any(ptr[[3]int]()).(*[4]int)
	fmt.Println("ptr", p3, p4)
	pv := &v
	_, q3 := any(pv).(*[3]int)
	_, q4 := any(pv).(*[4]int)
	fmt.Println("ptr closed", q3, q4)
	_, s3 := any(mk[[3]int](2)).([][3]int)
	_, s4 := any(mk[[3]int](2)).([][4]int)
	_, s0 := any(mk[[3]int](0)).([][3]int)
	_, r0 := any(mk[[0]int](2)).([][3]int)
	_, r00 := any(mk[[0]int](2)).([][0]int)
	fmt.Println("slice", s3, s4, s0, r0, r00)
	_, m3 := any(mkmap[[3]int]()).(map[int][3]int)
	_, m4 := any(mkmap[[3]int]()).(map[int][4]int)
	fmt.Println("map", m3, m4)
	ach := make(chan A)
	close(ach)
	av := <-ach
	_, n1 := any(av).(A)
	_, n2 := any(av).([3]int)
	fmt.Println("named", n1, n2, len(av))
	sch := make(chan S)
	close(sch)
	sv := <-sch
	_, f1 := any(sv.a).([3]int)
	_, f2 := any(sv.a).([4]int)
	fmt.Println("field", f1, f2, len(sv.a))
	nch := make(chan [2][3]int)
	close(nch)
	nv := <-nch
	_, d1 := any(nv).([2][3]int)
	_, d2 := any(nv).([2][4]int)
	_, d3 := any(nv).([3][3]int)
	fmt.Println("nested", d1, d2, d3)
	_, g1 := any(recv(ch)).([3]int)
	fmt.Println("recv", g1)
	fmt.Println("equal", any(v) == any([3]int{}), any(zero[[3]int]()) == any([3]int{}), v == [3]int{})
	fmt.Println("reflect", reflect.TypeOf(any(v)), reflect.ValueOf(any(v)).Len(), reflect.TypeOf(any(zero[[3]int]())))
	fmt.Printf("%T %v %T %v\n", v, v, zero[[3]int](), zero[[3]int]())
	w := v
	w[2] = 7
	fmt.Println("write", w, v, len(w))
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		fmt.Println(any(v).([4]int))
	}()
}
