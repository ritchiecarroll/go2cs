package main

import (
	"errors"
	"fmt"
)

type myErr struct{ s string }

func (e *myErr) Error() string { return e.s }

type valErr struct{ s string }

func (e valErr) Error() string { return e.s }

type holder struct {
	f any
	g func() error
}

func chk(label string, v any) {
	_, a := v.(func() error)
	_, b := v.(func() *myErr)
	_, c := v.(func() any)
	fmt.Printf("%s %v %v %v %T\n", label, a, b, c, v)
}

func chk2(label string, v any) {
	_, a := v.(func(int) (error, int))
	_, b := v.(func(int) (any, error))
	_, c := v.(func() func() error)
	fmt.Printf("%s %v %v %v %T\n", label, a, b, c, v)
}

func pass[T any](f T) any        { return f }
func passAll[T any](fs ...T) any { return fs[len(fs)-1] }
func id[T any](f T) T            { return f }
func mkAny() any                 { return func() error { return &myErr{"r"} } }
func mkTyped() func() error      { return func() error { return &myErr{"t"} } }
func two() (any, any) {
	return func() error { return &myErr{"a"} }, func() any { return errors.New("b") }
}

var pkgInferred = func() error { return &myErr{"p"} }
var pkgAny any = func() error { return &myErr{"q"} }

func main() {
	var v1 = func() error { return &myErr{"v1"} }
	chk("var inferred", v1)
	var v2 any = func() error { return &myErr{"v2"} }
	chk("var any", v2)
	chk("pkg inferred", pkgInferred)
	chk("pkg any", pkgAny)
	chk("direct arg", func() error { return &myErr{"d"} })
	chk("return any", mkAny())
	chk("return typed", mkTyped())
	a, b := two()
	chk("two a", a)
	chk("two b", b)
	s := []any{func() error { return &myErr{"s"} }, 1}
	chk("slice any", s[0])
	m := map[string]any{"k": func() error { return valErr{"m"} }}
	chk("map any", m["k"])
	m["j"] = func() error { return &myErr{"j"} }
	chk("map store", m["j"])
	h := holder{f: func() error { return &myErr{"h"} }, g: func() error { return &myErr{"g"} }}
	chk("field any", h.f)
	chk("field typed", h.g)
	h.f = func() any { return &myErr{"h2"} }
	chk("field store", h.f)
	ch := make(chan any, 1)
	ch <- func() error { return valErr{"c"} }
	chk("chan any", <-ch)
	var e any
	e = func() error { return &myErr{"e"} }
	chk("assign any", e)
	x := id(func() error { return &myErr{"x"} })
	chk("id", x)
	chk("pass", pass(func() error { return valErr{"pp"} }))
	chk("passAll", passAll(func() error { return nil }, func() error { return &myErr{"pa"} }))
	y := (func() error)(func() error { return &myErr{"y"} })
	chk("conversion", y)
	z := func() error {
		if len(s) > 5 {
			return nil
		}
		return &myErr{"z"}
	}
	chk("two arms", z)
	n := func() (err error) { err = &myErr{"n"}; return }
	chk("named result", n)
	w := func() error { return func() error { return &myErr{"w"} }() }
	chk("call arm", w)
	t1 := func(i int) (error, int) { return &myErr{"t"}, i }
	chk2("tuple", t1)
	t2 := func(i int) (any, error) { return i, valErr{"t2"} }
	chk2("tuple2", t2)
	t3 := func() func() error { return func() error { return &myErr{"t3"} } }
	chk2("nested", t3)
	chk2("nested direct", func() func() error { return func() error { return valErr{"t4"} } })
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		f := any(v1).(func() error)
		fmt.Println(f())
		g := any(t3).(func() func() error)
		fmt.Println(g()())
		_ = any(v1).(func() *myErr)
	}()
	switch f := any(z).(type) {
	case func() *myErr:
		fmt.Println("switch *myErr", f())
	case func() error:
		fmt.Println("switch error", f())
	}
}
