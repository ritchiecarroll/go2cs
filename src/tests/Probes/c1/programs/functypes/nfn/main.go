package main

import (
	"fmt"
	"reflect"
)

type F func(int) int

func (f F) Or(n int) int {
	if f == nil {
		return -n
	}
	return f(n)
}
func (f F) String() string      { return fmt.Sprint("F nil=", f == nil) }
func (*F) Kind() string         { return "kind" }
func (_ *F) Blank(n int) int    { return n + 1 }
func (f *F) Set(g F) (was bool) { was = *f != nil; *f = g; return }

type Orer interface{ Or(int) int }
type All interface {
	Orer
	Kind() string
	Blank(int) int
	Set(F) bool
}

type G[E any] func(E) E

func (*G[E]) Zero() (e E)  { return }
func (g G[E]) IsNil() bool { return g == nil }

type holder struct {
	F
	n int
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	f()
}

func main() {
	double := F(func(n int) int { return 2 * n })
	var nf F
	p := &nf
	var o Orer = nf
	fmt.Println(o.Or(3), o, p)
	o = p
	fmt.Println(o.Or(4), o)
	a := any(p).(All)
	fmt.Println(a.Or(5), a.Kind(), a.Blank(5), a.Set(double), a.Or(5), a.Set(nil), a.Or(6))

	for _, v := range []reflect.Value{reflect.ValueOf(p), reflect.New(reflect.TypeOf(nf)), reflect.ValueOf(&double)} {
		t := v.Type()
		for i := 0; i < t.NumMethod(); i++ {
			fmt.Print(t.Method(i).Name, " ", t.Method(i).Type, "; ")
		}
		fmt.Println()
		n := []reflect.Value{reflect.ValueOf(7)}
		try("Or", func() { fmt.Println(v.MethodByName("Or").Call(n)[0].Int()) })
		try("Blank", func() { fmt.Println(v.MethodByName("Blank").Call(n)[0].Int()) })
		try("Kind", func() { fmt.Println(v.MethodByName("Kind").Call(nil)[0]) })
		try("iface", func() { fmt.Println(v.Interface().(Orer).Or(8)) })
		try("elem", func() { fmt.Println(v.Elem().MethodByName("Or").Call(n)[0].Int(), v.Elem().IsNil()) })
		m, _ := t.MethodByName("Or")
		try("func", func() { fmt.Println(m.Func.Call([]reflect.Value{v, n[0]})[0].Int()) })
	}

	h := &holder{n: 1}
	fmt.Println(h.Or(1), h.Kind(), h.Blank(1), any(h).(Orer).Or(2))
	fs := []F{nil, double}
	for i := range fs {
		var x All = &fs[i]
		fmt.Println(x.Or(9), x.Kind())
	}
	mv := (*F).Or
	_ = mv
	fmt.Println((*F).Kind(nil), new(G[int]).Zero(), new(G[string]).IsNil())
	b := p.Or
	*p = double
	fmt.Println(b(3), p.Or(3))
	var np *F
	try("nil pointer", func() { fmt.Println(any(np).(Orer).Or(1)) })
	try("nil pointer Kind", func() { fmt.Println(any(np).(interface{ Kind() string }).Kind()) })
}
