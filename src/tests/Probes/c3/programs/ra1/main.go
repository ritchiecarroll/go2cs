package main

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
)

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Print(name, ": ")
	f()
}

type str struct{ s string }

func (s str) String() string { return "str:" + s.s }

type inner struct{ N int }

func (i inner) Get() int   { return i.N }
func (i *inner) Set(n int) { i.N = n }

// a function-local alias is not a defined type
func localAlias() any {
	type pair = struct{ X, Y int }
	return pair{1, 2}
}

type pkgAlias = struct{ X, Y int }

func viaPkgAlias() any { return pkgAlias{3, 4} }

func anonIface() any {
	return struct {
		V interface{ String() string }
	}{str{"a"}}
}
func anonIfaceNil() any {
	return struct {
		V interface{ String() string }
	}{}
}
func reader() any    { return struct{ R io.Reader }{strings.NewReader("abc")} }
func blank() any     { return struct{ _, X, _ int }{X: 5} }
func arrOfAnon() any { return struct{ A [2]struct{ N int } }{[2]struct{ N int }{{1}, {2}}} }
func sliceAnon() any { return struct{ S []struct{ N int } }{[]struct{ N int }{{1}, {2}}} }
func mapAnon() any   { return struct{ M map[string]struct{} }{map[string]struct{}{"a": {}}} }
func ptrAnon() any   { return struct{ P *struct{ N int } }{&struct{ N int }{9}} }
func funcAnon() any {
	return struct{ F func() struct{ N int } }{func() struct{ N int } { return struct{ N int }{4} }}
}
func chanEmpty() any { return struct{ C chan struct{} }{make(chan struct{}, 2)} }
func variadic() any {
	return struct{ F func(string, ...int) int }{func(s string, n ...int) int { return len(n) }}
}
func embedVal() any {
	return struct {
		inner
		Z int
	}{inner{3}, 4}
}
func embedPtr() any { return struct{ *inner }{&inner{3}} }
func errf() any {
	return struct {
		Err error
		N   int
	}{errors.New("e"), 1}
}
func rawTag() any {
	return struct {
		X int `json:"x" xml:"y"`
	}{6}
}
func emptyTag() any {
	return struct {
		X int ""
	}{6}
}
func keyword() any { return struct{ type_, String, object, base int }{1, 2, 3, 4} }

func gen[T any](v T) any { return struct{ V T }{v} }
func main() {
	try("local alias", func() { v, ok := localAlias().(struct{ X, Y int }); fmt.Println(v.X, v.Y, ok) })
	try("local alias both", func() {
		type q = struct{ X, Y int }
		v, ok := localAlias().(q)
		fmt.Println(v.X, v.Y, ok)
	})
	try("alias switch", func() {
		type q = struct{ X, Y int }
		switch v := viaPkgAlias().(type) {
		case q:
			fmt.Println("q", v.X)
		default:
			fmt.Println("default")
		}
	})
	try("pkg alias", func() { v, ok := viaPkgAlias().(struct{ X, Y int }); fmt.Println(v.X, v.Y, ok) })
	try("to pkg alias", func() { v, ok := localAlias().(pkgAlias); fmt.Println(v.X, v.Y, ok) })
	try("anon iface", func() {
		v, ok := anonIface().(struct{ V interface{ String() string } })
		fmt.Println(ok)
		fmt.Println(v.V.String())
	})
	try("anon iface nil", func() {
		v, ok := anonIfaceNil().(struct{ V interface{ String() string } })
		fmt.Println(v.V == nil, ok)
	})
	try("anon iface vs Stringer", func() { _, ok := anonIface().(struct{ V fmt.Stringer }); fmt.Println(ok) })
	try("reader", func() { v, ok := reader().(struct{ R io.Reader }); b, _ := io.ReadAll(v.R); fmt.Println(string(b), ok) })
	try("reader as any", func() { _, ok := reader().(struct{ R any }); fmt.Println(ok) })
	try("blank", func() { v, ok := blank().(struct{ _, X, _ int }); fmt.Println(v.X, ok) })
	try("array of anon", func() { v, ok := arrOfAnon().(struct{ A [2]struct{ N int } }); fmt.Println(v.A[1].N, ok) })
	try("slice of anon", func() { v, ok := sliceAnon().(struct{ S []struct{ N int } }); fmt.Println(len(v.S), ok) })
	try("map of empty", func() { v, ok := mapAnon().(struct{ M map[string]struct{} }); fmt.Println(len(v.M), ok) })
	try("ptr anon", func() { v, ok := ptrAnon().(struct{ P *struct{ N int } }); fmt.Println(v.P != nil, ok) })
	try("func anon", func() { v, ok := funcAnon().(struct{ F func() struct{ N int } }); fmt.Println(v.F != nil, ok) })
	try("chan empty", func() { v, ok := chanEmpty().(struct{ C chan struct{} }); fmt.Println(cap(v.C), ok) })
	try("variadic", func() {
		v, ok := variadic().(struct{ F func(string, ...int) int })
		fmt.Println(ok)
		fmt.Println(v.F("a", 1, 2))
	})
	try("variadic as slice", func() { _, ok := variadic().(struct{ F func(string, []int) int }); fmt.Println(ok) })
	try("embed val", func() {
		h := embedVal()
		v, ok := h.(struct {
			inner
			Z int
		})
		fmt.Println(v.N, v.Get(), v.Z, ok)
		v.Set(99)
		v.Z = 5
		fmt.Println(v.N, h)
	})
	try("embed ptr", func() {
		h := embedPtr()
		v, ok := h.(struct{ *inner })
		fmt.Println(v.N, v.Get(), ok)
		v.Set(99)
		w := h.(struct{ *inner })
		fmt.Println(v.N, w.N)
	})
	try("embed ptr as val", func() { _, ok := embedPtr().(struct{ inner }); fmt.Println(ok) })
	try("embedded iface method", func() {
		v := embedVal().(struct {
			inner
			Z int
		})
		g, ok := any(v).(interface{ Get() int })
		fmt.Println(ok)
		fmt.Println(g.Get())
	})
	try("err", func() {
		v, ok := errf().(struct {
			Err error
			N   int
		})
		fmt.Println(v.Err, v.N, ok)
	})
	try("raw tag vs quoted", func() {
		v, ok := rawTag().(struct {
			X int "json:\"x\" xml:\"y\""
		})
		fmt.Println(v.X, ok)
	})
	try("other tag", func() {
		_, ok := rawTag().(struct {
			X int `json:"x"`
		})
		fmt.Println(ok)
	})
	try("empty tag", func() { v, ok := emptyTag().(struct{ X int }); fmt.Println(v.X, ok) })
	try("empty tag back", func() {
		v, ok := any(struct{ X int }{3}).(struct {
			X int ``
		})
		fmt.Println(v.X, ok)
	})
	try("keyword", func() { v, ok := keyword().(struct{ type_, String, object, base int }); fmt.Println(v, ok) })
	try("gen", func() { v, ok := gen(7).(struct{ V int }); fmt.Println(v.V, ok) })
	try("gen wrong", func() { _, ok := gen(7).(struct{ V string }); fmt.Println(ok) })
	try("StructOf", func() {
		t := reflect.StructOf([]reflect.StructField{{Name: "X", Type: reflect.TypeOf(0)}, {Name: "Y", Type: reflect.TypeOf("")}})
		p := reflect.New(t).Elem()
		p.Field(0).SetInt(5)
		v, ok := p.Interface().(struct {
			X int
			Y string
		})
		fmt.Println(v.X, v.Y, ok)
	})
}
