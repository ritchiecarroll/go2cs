package main

import (
	"fmt"
	"reflect"
	"slices"
)

type S struct {
	id [3]int
	n  int
}

type plain struct {
	name string
	n    int
}

type named [2]int

type Box[T any] struct{ v T }

type Pair[K, V any] struct {
	k K
	v V
}

type nest[T any] struct {
	in  Box[T]
	arr [2]T
	n   int
}

type outer struct {
	b Box[S]
	n int
}

type embed[T any] struct {
	Box[T]
	n int
}

type mixed[T any] struct {
	Pub T
	pri T
}

type wrap Box[S]

func zeros[T any](n int) []T        { return make([]T, n) }
func zerosCap[T any](n, c int) []T  { return make([]T, n, c) }
func boxes[T any](n int) []Box[T]   { return make([]Box[T], n) }
func arr[T any]() [2]T              { var a [2]T; return a }
func newArr[T any]() *[2]T          { return new([2]T) }
func lit[T any](x T) [3]T           { return [3]T{x} }
func sparse[T any](x T) [3]T        { return [3]T{1: x} }
func sparseSlice[T any](x T) []T    { return []T{2: x} }
func missBox[T any]() Box[T]        { m := map[string]Box[T]{}; return m["x"] }
func varBox[T any]() Box[T]         { var b Box[T]; return b }
func newBox[T any]() *Box[T]        { return new(Box[T]) }
func emptyLit[T any]() Box[T]       { return Box[T]{} }
func half[K, V any](k K) Pair[K, V] { return Pair[K, V]{k: k} }
func grow[T any](s []T, n int) []T  { return append(s, make([]T, n)...) }
func chans[T any]() T               { c := make(chan Box[T], 1); close(c); b := <-c; return b.v }
func nested[T any]() [][]T          { s := make([][]T, 2); s[0] = make([]T, 1); return s }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func write(s []S) any { s[0].id[1] = 7; return s }

func main() {
	try("make", func() any { return zeros[S](2) })
	try("make ==", func() any { return zeros[S](2)[0] == S{} })
	try("make write", func() any { return write(zeros[S](2)) })
	try("make cap", func() any { return zerosCap[S](0, 3)[:3] })
	try("make named", func() any { return zeros[named](2) })
	try("make plain", func() any { return zeros[plain](2) })
	try("make int", func() any { return zeros[int](2) })
	try("make string", func() any { return len(zeros[string](2)) })
	try("make outer", func() any { return zeros[outer](1) })
	try("make wrap", func() any { return zeros[wrap](1) })
	try("make boxes", func() any { return boxes[S](2) })
	try("array", func() any { return arr[S]() })
	try("new array", func() any { return *newArr[S]() })
	try("array lit", func() any { return lit(S{n: 1}) })
	try("array sparse", func() any { return sparse(S{n: 1}) })
	try("slice sparse", func() any { return sparseSlice(S{n: 1}) })
	try("map miss box", func() any { return missBox[S]() })
	try("var box", func() any { return varBox[S]() })
	try("new box", func() any { return *newBox[S]() })
	try("empty lit", func() any { return emptyLit[S]() })
	try("half lit", func() any { return half[int, S](1) })
	try("grow", func() any { return grow([]S{{n: 1}}, 2) })
	try("closed chan box", func() any { return chans[S]() })
	try("nested make", func() any { return nested[S]() })
	try("concrete var", func() any { var b Box[S]; return b })
	try("concrete var write", func() any { var b Box[S]; b.v.id[1] = 5; return b })
	try("concrete ==", func() any { var b Box[S]; return b == Box[S]{} })
	try("concrete miss", func() any { m := map[int]Box[S]{}; return m[1] })
	try("concrete make", func() any { return make([]Box[S], 2) })
	try("concrete new", func() any { return *new(Box[S]) })
	try("concrete pair", func() any { return Pair[S, int]{} })
	try("concrete half", func() any { return Pair[int, S]{k: 1} })
	try("concrete array", func() any { var a [2]Box[S]; return a })
	try("nest", func() any { var x nest[S]; return x })
	try("nest lit", func() any { return nest[S]{n: 1} })
	try("nest plain", func() any { return nest[plain]{n: 1} })
	try("outer", func() any { var o outer; return o })
	try("outer lit", func() any { return outer{n: 1} })
	try("embed", func() any { var e embed[S]; return e })
	try("embed lit", func() any { return embed[S]{n: 1} })
	try("mixed", func() any { return mixed[S]{Pub: S{n: 1}} })
	try("wrap", func() any { var w wrap; return w })
	try("box box", func() any { var b Box[Box[S]]; return b })
	try("reflect zero", func() any { return reflect.Zero(reflect.TypeFor[Box[S]]()).Interface() })
	try("reflect new", func() any { return reflect.New(reflect.TypeFor[Box[S]]()).Elem().Interface() })
	try("reflect make", func() any { return reflect.MakeSlice(reflect.TypeFor[[]Box[S]](), 2, 2).Interface() })
	try("slices.Grow", func() any { return slices.Grow([]S(nil), 2)[:2] })
	try("slices.Insert", func() any { return slices.Insert([]S{{n: 1}}, 0, S{n: 2}) })
	try("distinct", func() any { s := zeros[S](2); s[0].id[0] = 1; return s[1].id[0] })
}
