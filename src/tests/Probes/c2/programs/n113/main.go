package main

import (
	"fmt"
	"reflect"
)

type flag bool
type slot[E any] struct{ v E }
type A2 = [2]int
type holder struct{ a [2]int }
type rc[E any] struct{ v E }

func (r rc[E]) get() E { return r.v }

func p1[E any](x, y slot[E]) (r []slot[E]) {
	f := func(o slot[E]) { x = y; r = []slot[E]{o} }
	f(x)
	return
}
func p2[E any](x, y slot[E]) (r []slot[E]) {
	for o := x; len(r) == 0; {
		x = y
		r = append(r, o)
	}
	return
}
func p3[E any](x, y rc[E]) E                     { g := x.get; x = y; return g() }
func p4[E any](x, y slot[E]) map[int]slot[E]     { o := x; x = y; return map[int]slot[E]{1: o} }
func p5[T ~[2]int](x, y T) []T                   { o := x; x = y; return []T{o} }
func p6[T ~[2]int](x T) int                      { o := x; x[0] = 77; return o[0] }
func p7[E any](x [2]E, y E) []E                  { o := x[1]; x = [2]E{y, y}; return []E{o} }
func p8[E any](x []slot[E], y slot[E]) []slot[E] { o := x[0]; x[0] = y; return []slot[E]{o} }

func keepInt[T ~int](a T) any     { b := struct{ V T }{a}; c := b; b.V++; return c }
func keepAny[T any](a T, z T) any { b := struct{ V T }{a}; c := b; b.V = z; return c }

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	fmt.Println(n, f())
}

func ty(v any) string {
	switch v.(type) {
	case int:
		return "int"
	case float64:
		return "float64"
	case flag:
		return "flag"
	}
	return fmt.Sprintf("%T", v)
}

var g1 = func() int { return 1 + 2 }

func main() {
	a, b := A2{1, 1}, A2{7, 7}
	n := 3
	f := func() int { return 1 + 2 }
	fs := map[string]func() any{"x": func() any { return f() }}
	var fv any = f
	h := func() float64 { return 3 / 2 }
	k := func() flag { return n > 2 }
	try("265", func() any {
		return ty(f()) + ty(h()) + ty(k()) + ty(g1()) + ty(fs["x"]()) + fmt.Sprintf(" %T ", fv) + ty(fv.(func() int)())
	})
	try("265b", func() any {
		var x any = k()
		_, ok := x.(flag)
		m := map[any]int{f(): 1}
		return fmt.Sprint(ok, m[3], reflect.TypeOf(k).Out(0), reflect.ValueOf(k).Call(nil)[0].Type())
	})
	try("p1", func() any { return p1(slot[A2]{a}, slot[A2]{b}) })
	try("p2", func() any { return p2(slot[A2]{a}, slot[A2]{b}) })
	try("p3", func() any { return p3(rc[A2]{a}, rc[A2]{b}) })
	try("p4", func() any { return p4(slot[holder]{holder{a}}, slot[holder]{holder{b}}) })
	try("p5", func() any { return p5(a, b) })
	try("p6", func() any { return p6(a) })
	try("p7", func() any { return p7([2]A2{a, a}, b) })
	try("p8", func() any { return p8([]slot[A2]{{a}}, slot[A2]{b}) })
	try("239", func() any { _ = keepInt(1); return keepAny(a, b) })
	type S struct{ N int }
	try("1141", func() any { v := reflect.ValueOf(1).Convert(reflect.TypeOf(S{})); return v })
	try("1141b", func() any {
		s := []struct{ N int }{}
		v := reflect.Append(reflect.ValueOf(s), reflect.ValueOf(1))
		return v
	})
	try("1141c", func() any {
		m := map[string]struct{ N int }{}
		reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("a"), reflect.ValueOf(1))
		return m
	})
	try("1141d", func() any { return reflect.TypeOf(1).AssignableTo(reflect.TypeOf(struct{ N int }{})) })
}
