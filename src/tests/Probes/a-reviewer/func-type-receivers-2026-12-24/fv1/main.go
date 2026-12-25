// Value and pointer methods of defined func, map, chan and slice types, called through an interface that holds a pointer
// to a variable whose value is nil, and receivers without a name.
package main

import (
	"fmt"
	"reflect"
)

type F func() int

func (f F) IsNil() bool   { return f == nil }
func (f F) Call() int     { return f() }
func (*F) Len() int       { return 1 }
func (_ *F) Name() string { return "F" }
func (f *F) Set(g F)      { *f = g }
func (F) Kind() string    { return "func" }
func (_ F) Under() string { return "_" }

type G func(int) (int, error)

func (*G) Len() int       { return 2 }
func (g G) IsNil() bool   { return g == nil }
func (_ *G) Reset(p *int) { *p = 0 }

type M map[string]int

func (m M) Len() int    { return len(m) }
func (m M) IsNil() bool { return m == nil }
func (*M) Name() string { return "M" }

type C chan int

func (c C) Len() int    { return cap(c) }
func (c C) IsNil() bool { return c == nil }

type SL []int

func (s SL) Len() int    { return len(s) }
func (s SL) IsNil() bool { return s == nil }

type W struct{ f F }

func (w W) IsNil() bool { return w.f == nil }
func (w W) Len() int    { return 9 }

type EF struct{ F }
type EPF struct{ *F }

type NilLen interface {
	IsNil() bool
	Len() int
}

type Named interface{ Name() string }
type IsNiler interface{ IsNil() bool }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	try("01 nil func behind an interface", func() string {
		var f F
		var i NilLen = &f
		return fmt.Sprint(i.IsNil(), i.Len())
	})
	try("02 func set, then read through the same interface", func() string {
		var f F
		var i NilLen = &f
		a := i.IsNil()
		f = func() int { return 3 }
		return fmt.Sprint(a, i.IsNil(), i.(*F).Call())
	})
	try("03 nil pointer to a func in an interface", func() string {
		var p *F
		var i IsNiler = p
		return fmt.Sprint(i.IsNil())
	})
	try("04 nil func, methods without a receiver name", func() string {
		var f F
		p := &f
		return fmt.Sprint(p.Len(), p.Name(), f.Kind(), f.Under(), f.Len(), f.Name())
	})
	try("05 nil func, called", func() string {
		var f F
		var i interface{ Call() int } = &f
		return fmt.Sprint(i.Call())
	})
	try("06 pointer method sets the func", func() string {
		var f F
		f.Set(func() int { return 5 })
		var i interface{ Call() int } = &f
		return fmt.Sprint(i.Call(), f.IsNil())
	})
	try("07 second func type", func() string {
		var g G
		var i NilLen = &g
		n := 4
		g.Reset(&n)
		return fmt.Sprint(i.IsNil(), i.Len(), n)
	})
	try("08 nil map behind an interface", func() string {
		var m M
		var i NilLen = &m
		var nm Named = &m
		return fmt.Sprint(i.IsNil(), i.Len(), nm.Name())
	})
	try("09 nil chan behind an interface", func() string {
		var c C
		var i NilLen = &c
		return fmt.Sprint(i.IsNil(), i.Len())
	})
	try("10 nil slice behind an interface", func() string {
		var s SL
		var i NilLen = &s
		return fmt.Sprint(i.IsNil(), i.Len())
	})
	try("11 struct holding a nil func", func() string {
		var w W
		var i NilLen = &w
		return fmt.Sprint(i.IsNil(), i.Len())
	})
	try("12 embedded nil func by value", func() string {
		var e EF
		var i IsNiler = e
		var j IsNiler = &e
		return fmt.Sprint(i.IsNil(), j.IsNil(), e.Kind())
	})
	try("13 embedded pointer to a nil func", func() string {
		var f F
		e := EPF{&f}
		var i NilLen = e
		return fmt.Sprint(i.IsNil(), i.Len(), e.Name())
	})
	try("14 embedded nil pointer to a func", func() string {
		var e EPF
		var i IsNiler = e
		return fmt.Sprint(i.IsNil())
	})
	try("15 method value and method expression over a nil func", func() string {
		var f F
		mv := (&f).IsNil
		me := (*F).IsNil
		f = func() int { return 1 }
		return fmt.Sprint(mv(), me(&f), F.IsNil(nil), (*F).Len(nil))
	})
	try("16 reflect: method of a pointer to a nil func", func() string {
		var f F
		v := reflect.ValueOf(&f)
		out := v.MethodByName("IsNil").Call(nil)
		return fmt.Sprint(out[0].Bool(), v.NumMethod(), reflect.TypeOf(f).NumMethod())
	})
	try("17 type switch on a pointer to a nil func", func() string {
		var f F
		var x any = &f
		switch t := x.(type) {
		case NilLen:
			return fmt.Sprint("NilLen ", t.IsNil(), t.Len())
		}
		return "none"
	})
	try("18 slice of interfaces over nil funcs", func() string {
		fs := make([]F, 3)
		fs[1] = func() int { return 2 }
		s := ""
		for k := range fs {
			var i NilLen = &fs[k]
			s += fmt.Sprint(i.IsNil(), " ")
		}
		return s
	})
	try("19 field of func type behind an interface", func() string {
		w := &W{}
		var i NilLen = &w.f
		a := i.IsNil()
		w.f = func() int { return 1 }
		return fmt.Sprint(a, i.IsNil())
	})
	try("20 new(F) behind an interface", func() string {
		var i NilLen = new(F)
		return fmt.Sprint(i.IsNil(), i.Len())
	})
}
