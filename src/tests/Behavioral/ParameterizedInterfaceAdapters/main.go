package main

// A type converted to a generic interface with a type parameter that no method of the type settles: one instantiation of a generic
// type as an interface over the function's parameter, a type whose method fixes one of the interface's arguments, and a generic
// type that takes one interface at two of its parameters. In local.go the interface or the type is declared in a generic function,
// in partial.go the type implements the interface at some of its own arguments only, and in nilarg.go a nil stands where a method
// takes the interface's type argument.

import (
	"fmt"

	"go2cs/ParameterizedInterfaceAdapters/lib"
)

type Option[T any] interface{ Name() string }

type Getter[K, V any] interface{ Get() V }

type Named[K any] interface{ Named() string }

type Num interface{ ~int | ~string }

type Limited[T Num, V any] interface{ Get() V }

type Shown[T fmt.Stringer, V any] interface{ Get() V }

type Some[T any] struct{ v T }

func (Some[T]) Name() string { return "some" }
func (s Some[T]) Get() T     { return s.v }

type Vals[T any] struct{ vs []T }

func (v *Vals[T]) Name() string { return fmt.Sprint(len(v.vs)) }
func (v *Vals[T]) Get() []T     { v.vs = append(v.vs, *new(T)); return v.vs }

type One struct{}

func (One) Get() int { return 1 }

type Cnt struct{ n int }

func (c *Cnt) Get() int { c.n++; return c.n }

type Fn[T any] func() T

func (f Fn[T]) Get() T       { return f() }
func (f Fn[T]) Name() string { return "fn" }

type id int

func (i id) String() string { return fmt.Sprint("id", int(i)) }

func someInt[T any]() Option[T]     { return Some[int]{3} }
func someStr[T any]() Option[T]     { return Some[string]{"s"} }
func someT[T any](v T) Option[T]    { return Some[T]{v} }
func someTs[T any](v T) Option[[]T] { return Some[map[string]T]{} }
func valsInt[T any]() Option[T]     { return &Vals[int]{} }
func fnInt[T any]() Option[T]       { return Fn[int](func() int { return 8 }) }

func oneK[K any]() Getter[K, int]            { return One{} }
func cnt[K any]() Getter[K, int]             { return &Cnt{4} }
func someK[K any]() Getter[K, string]        { return Some[string]{"k"} }
func someKV[K, V any](v V) Getter[K, V]      { return Some[V]{v} }
func valsKV[K, V any]() Getter[K, []V]       { return &Vals[V]{} }
func valsT[T any]() Getter[T, []int]         { return &Vals[int]{} }
func fnK[K any]() Getter[K, bool]            { return Fn[bool](func() bool { return true }) }
func limited[T Num]() Limited[T, int]        { return One{} }
func shown[T fmt.Stringer]() Shown[T, []int] { return &Vals[int]{} }

func libSome[T any]() lib.Option[T]          { return lib.Some[int]{V: 5} }
func libGet[T any]() lib.Getter[T, int]      { return lib.Some[int]{V: 6} }
func libOwn[T any]() Getter[T, string]       { return lib.Some[string]{V: "own"} }
func libPtr[T any]() Getter[T, []int]        { return &lib.Ptr[int]{V: 7} }
func libPtrV[K, V any]() lib.Getter[K, []V]  { return &lib.Ptr[V]{} }
func libOne[K any]() lib.Getter[K, int]      { return lib.One{} }
func mine[K any]() lib.Getter[K, int]        { return One{} }
func mineSome[K any]() lib.Getter[K, string] { return Some[string]{"mine"} }

type pair[A, B any] struct{ s string }

func (p *pair[A, B]) Named() string { return p.s }

type vpair[A, B any] struct{ s string }

func (p vpair[A, B]) Named() string { return p.s }

func AsA[A, B any](s string) Named[A]  { return &pair[A, B]{s} }
func AsB[A, B any](s string) Named[B]  { return &pair[A, B]{s} }
func VAsA[A, B any](s string) Named[A] { return vpair[A, B]{s} }
func VAsB[A, B any](s string) Named[B] { return vpair[A, B]{s} }

func adapters() {
	for _, o := range []Option[string]{someInt[string](), someStr[string](), someT("x"), valsInt[string](), fnInt[string]()} {
		fmt.Printf("%s %T\n", o.Name(), o)
	}
	fmt.Println(someTs(1).Name(), someInt[int]() == someInt[int](), someInt[int]() == Option[int](Some[int]{3}))
	s, ok := someInt[bool]().(Some[int])
	_, bad := someInt[bool]().(Some[bool])
	fmt.Println(s.v, ok, bad)

	g := cnt[string]()
	g.Get()
	fmt.Println(oneK[string]().Get(), g.Get(), g.(*Cnt).n, someK[int]().Get(), someKV[int](2.5).Get(), valsKV[int, string]().Get(), valsT[string]().Get(), fnK[int]().Get())
	fmt.Println(limited[string]().Get(), shown[id]().Get())
	fmt.Printf("%T %T %T\n", someKV[int]("a"), valsKV[int, bool](), someKV[int, any](nil))

	fmt.Println(libSome[string]().Name(), libGet[string]().Get(), libOwn[int]().Get(), libPtr[string]().Get(), libPtrV[int, bool]().Get(), libOne[string]().Get(), mine[string]().Get(), mineSome[int]().Get())
	fmt.Printf("%T %T %T\n", libSome[string](), libPtrV[int, bool](), libOwn[int]())

	fmt.Println(AsA[int, string]("a").Named(), AsB[int, string]("b").Named(), VAsA[int, string]("c").Named(), VAsB[int, string]("d").Named())
	fmt.Printf("%T %T\n", AsA[int, string]("a"), VAsB[int, string]("d"))
	var n Named[int] = AsA[int, string]("a")
	_, ok = n.(*pair[int, string])
	var v Named[string] = VAsB[int, string]("d")
	fmt.Println(ok, v == VAsB[int, string]("d"), v == Named[string](vpair[bool, string]{"d"}))
}

func main() {
	adapters()
	locals()
	partials()
	nilArguments()
	constrained()
	methodValues()
	asConstraints()
}
