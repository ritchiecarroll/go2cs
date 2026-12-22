package main

// Types with no type parameters behind generic interfaces inside generic functions, with the type, the interface or both
// from another package: two interfaces named Option, arguments that are composites of T, a function-local interface.

import (
	"bytes"
	"fmt"
	"go2cs/PlainTypeForeignGenericInterface/lib"
	"io"
)

type Option[T any] interface{ Name() string }
type Reader[T any] interface {
	io.Reader
	Len() int
}
type None struct{}

func (None) Name() string { return "none" }

type Embeds struct {
	None
	n int
}
type EmbedsPtr struct{ *lib.Node }
type Fn func() string

func (f Fn) Name() string { return "fn " + f() }

type List []int

func (l List) Name() string { return fmt.Sprint("list", len(l)) }

type Table map[string]int

func (t Table) Name() string { return fmt.Sprint("table", len(t)) }

type Namer interface{ Name() string }

func foreignValue[T any]() Option[T]                     { return lib.Named{N: "v"} }
func foreignPointer[T any](n *lib.Node) Option[T]        { return n }
func foreignIface[T any]() lib.Option[T]                 { return None{} }
func foreignBoth[T any]() lib.Option[T]                  { return lib.Named{N: "both"} }
func foreignBothPtr[T any](n *lib.Node) lib.Option[T]    { return n }
func composite[T any]() Option[[]T]                      { return None{} }
func mapped[K comparable, V any]() lib.Keyed[K, map[K]V] { return None{} }
func fnComposite[T any]() Option[func(T) T]              { return &None{} }
func reader[T any](b *bytes.Buffer) Reader[T]            { return b }
func embeds[T any]() Option[T]                           { return Embeds{n: 1} }
func embedsPtr[T any](n *lib.Node) Option[T]             { return EmbedsPtr{n} }
func fn[T any]() Option[T]                               { return Fn(func() string { return "x" }) }
func lst[T any]() Option[T]                              { return List{1, 2} }
func tbl[T any]() Option[T]                              { return Table{"a": 1} }

type S[T any] struct{ inner Option[T] }

func (s *S[T]) set()     { s.inner = None{} }
func (s S[T]) lit() S[T] { return S[T]{inner: None{}} }

func local[T any](v T) string {
	type getter interface{ Name() string }
	type loc struct{}
	var g getter = None{}
	_ = loc{}
	_ = v
	return g.Name()
}

func assertAny[T any](v any) (Option[T], bool) {
	o, ok := v.(Option[T])
	return o, ok
}

func send[T any](c chan Option[T], m map[string]Option[T]) {
	c <- None{}
	m["a"] = None{}
	m["b"] = &None{}
}

func variadic[T any](os ...Option[T]) (n string) {
	for _, o := range os {
		n += o.Name() + ","
	}
	return
}
func callVariadic[T any]() string {
	return variadic[T](None{}, Fn(func() string { return "y" }), List{})
}

func cond[T any](b bool) (o Option[T], e error) {
	defer func() {
		if r := recover(); r != nil {
			o = None{}
		}
	}()
	if b {
		panic("x")
	}
	return nil, nil
}

func eq[T any](o Option[T]) (bool, bool) { return o == None{}, o == Option[T](None{}) }

func sw[T any](o Option[T]) string {
	switch o {
	case None{}:
		return "is none"
	}
	switch v := o.(type) {
	case lib.Named:
		return "named " + v.N
	case *lib.Node:
		return "node"
	case Fn:
		return "fn"
	}
	return "?"
}

func main() {
	n := &lib.Node{}
	fmt.Println(foreignValue[int]().Name(), foreignPointer[int](n).Name(), n.N)
	fmt.Println(foreignIface[int]().Name(), foreignBoth[string]().Name(), foreignBothPtr[string](n).Name(), n.N)
	fmt.Println(composite[int]().Name(), mapped[string, int]().Name(), fnComposite[int]().Name())
	r := reader[int](bytes.NewBufferString("hello"))
	b := make([]byte, 3)
	r.Read(b)
	fmt.Println(string(b), r.Len())
	fmt.Println(embeds[int]().Name(), embedsPtr[int](n).Name(), n.N, fn[int]().Name(), lst[int]().Name(), tbl[bool]().Name())
	s := S[int]{}
	s.set()
	fmt.Println(s.inner.Name(), s.lit().inner.Name(), s == s.lit(), local(1))
	o, ok := assertAny[int](None{})
	fmt.Println(o, ok)
	o, ok = assertAny[int](n)
	fmt.Println(o.Name(), ok)
	c, m := make(chan Option[int], 1), map[string]Option[int]{}
	send(c, m)
	fmt.Println((<-c).Name(), m["a"].Name(), m["b"].Name(), m["a"] == None{}, m["b"] == None{})
	fmt.Println(callVariadic[int]())
	fmt.Println(cond[int](true))
	fmt.Println(eq[int](embeds[int]()))
	fmt.Println(eq[int](None{}))
	fmt.Println(sw[int](None{}), sw[int](foreignValue[int]()), sw[int](foreignPointer[int](n)), sw[int](fn[int]()))
	fmt.Println(foreignPointer[int](n) == foreignPointer[int](n), foreignPointer[int](n) == Option[int](n), any(foreignBothPtr[int](n)) == any(n))
	fmt.Printf("%T %T %T %T\n", foreignValue[int](), foreignPointer[int](n), lst[int](), composite[int]())
	defer func() { fmt.Println(recover()) }()
	fmt.Println(foreignValue[int]().(Fn))
}
