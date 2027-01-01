package main

import (
	"fmt"

	"go2cs/ParameterizedInterfaceAdapters/lib"
)

// The methods of these types agree with the interface at some of the type's own arguments only: `duo[A, B]` has the method
// `Text() B`, so a `duo[T, string]` is a texter for every T and a `duo[string, T]` is not.

type duo[A comparable, B any] struct {
	a A
	b B
}

func (d duo[A, B]) First() A  { return d.a }
func (d duo[A, B]) Text() B   { return d.b }
func (d duo[A, B]) Rest() []B { return []B{d.b} }
func (d *duo[A, B]) Set(v B)  { d.b = v }
func (d *duo[A, B]) Put(m map[A][]B) {
	for a, b := range m {
		d.a, d.b = a, b[0]
	}
}

type swap[A, B any] struct{ a A }

func (swap[A, B]) Swap(a A, b B) (B, A) { return b, a }

type conv[A, B any] func(A) B

func (f conv[A, B]) Text() B { return f(*new(A)) }

type texter interface{ Text() string }

type textSetter interface {
	texter
	Set(string)
}

type headed[K any] interface {
	First() K
	Text() string
}

type rest[K any] interface{ Rest() []K }

// One argument for both parameters of swap.
type sameSwap[X any] interface{ Swap(a, b X) (X, X) }

type putter[X comparable] interface{ Put(map[X][]string) }

// T is open beside the arguments that the methods settle.
type labeled[T, V any] interface {
	headed[V]
}

func text[T comparable](v T) texter            { return duo[T, string]{v, "text"} }
func textSet[T comparable](v T) textSetter     { return &duo[T, string]{v, "set"} }
func textConv[T any](s string) texter          { return conv[T, string](func(T) string { return s }) }
func textArray[T comparable](v T) texter       { return duo[[2]T, string]{[2]T{v}, "array"} }
func head[T comparable](v T) headed[T]         { return duo[T, string]{v, "head"} }
func headArray[T comparable](v T) headed[[1]T] { return duo[[1]T, string]{[1]T{v}, "head array"} }
func rests[T comparable](v T) rest[T]          { return duo[bool, T]{true, v} }
func swapT[T any](v T) sameSwap[T]             { return swap[T, T]{v} }
func swapSlice[T any](v T) sameSwap[[]T]       { return swap[[]T, []T]{[]T{v}} }
func put[T comparable](v T) putter[T]          { return &duo[T, string]{v, "p"} }

func label[T any, V comparable](v V) labeled[T, V] { return duo[V, string]{v, "label"} }
func labelInt[T any]() labeled[T, int]             { return duo[int, string]{4, "label int"} }
func labelPtr[T any]() labeled[T, int]             { return &duo[int, string]{5, "label ptr"} }

func inPlace[T comparable](v T) interface{ Text() string } { return duo[T, string]{v, "in place"} }

func inPlaceOver[T comparable](v T) interface {
	First() T
	Text() string
} {
	return duo[T, string]{v, "in place over T"}
}

func farText[T any](v T) lib.Texter        { return lib.Duo[T, string]{A: v, B: "far"} }
func farSet[T any](v T) lib.Setter         { return &lib.Duo[T, string]{A: v, B: "far"} }
func farHead[T any](v T) lib.Headed[T]     { return lib.Duo[T, string]{A: v, B: "far head"} }
func farLabel[T any]() labeled[T, bool]    { return lib.Duo[bool, string]{A: true, B: "far label"} }
func farConv[T any](s string) lib.Texter   { return lib.Conv[T, string](func(T) string { return s }) }
func farMine[T any](v T) texter            { return lib.Duo[T, string]{A: v, B: "far mine"} }
func mineFar[T comparable](v T) lib.Texter { return duo[T, string]{v, "mine far"} }

type words interface{ Key() string }

func localPartial[T comparable](v T) words {
	type wrap[K any] struct {
		base[K]
		n int
	}
	type held[K any] struct {
		*duo[T, K]
	}
	var s textSetter = held[string]{&duo[T, string]{v, "held"}}
	s.Set("held again")
	var u interface{ Key() string } = wrap[string]{base[string]{"unnamed"}, 2}
	fmt.Println(s.Text(), u.Key())
	return wrap[string]{base[string]{"wrap"}, 1}
}

func asserted[T comparable](v T) (string, bool, bool) {
	t, ok := any(duo[T, string]{v, "asserted"}).(texter)
	_, bad := any(duo[bool, []T]{}).(texter)
	return t.Text(), ok, bad
}

func partials() {
	t := text(1)
	fmt.Println(t.Text(), t == text(1), t == text("1"), t == texter(duo[int, string]{1, "text"}))
	fmt.Printf("%T %T %T\n", t, text(true), textConv[int]("c"))
	s := textSet(2.5)
	s.Set("set again")
	fmt.Println(s.Text(), s.(*duo[float64, string]).b)
	fmt.Println(textConv[int]("conv").Text(), textArray(1).Text(), head("h").First(), headArray(3).First(), rests("r").Rest())
	fmt.Println(swapT("").Swap("a", "b"))
	fmt.Println(swapSlice(1).Swap([]int{1}, []int{2}))
	p := put(3)
	p.Put(map[int][]string{9: {"nine"}})
	fmt.Println(p.(*duo[int, string]).a, p.(headed[int]).Text())
	fmt.Println(label[bool](1.5).First(), label[int]("v").Text(), labelInt[string]().First(), labelPtr[string]().First())
	fmt.Printf("%T %T\n", label[bool](1.5), labelPtr[string]())
	fmt.Println(inPlace(1).Text(), inPlaceOver(2).First(), inPlaceOver("o").Text(), inPlaceOver(1) == inPlaceOver(1))

	f := farSet(3)
	f.Set("far set")
	fmt.Println(farText(1).Text(), f.Text(), f.(*lib.Duo[int, string]).B, farHead(2).First(), farLabel[int]().First(), farConv[int]("far conv").Text())
	fmt.Println(farMine("m").Text(), mineFar(1).Text(), farText(1) == farText(1), farText(1) == lib.Texter(lib.Duo[int, string]{A: 1, B: "far"}))
	fmt.Printf("%T %T\n", farText(1), farMine(true))

	l := localPartial(1)
	fmt.Println(l.Key(), l == localPartial(1), l == localPartial("1"))
	fmt.Printf("%T %T\n", l, localPartial(true))
	fmt.Println(asserted(1))
}
