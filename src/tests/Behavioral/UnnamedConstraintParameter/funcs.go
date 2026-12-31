// Func types, and value types of another package, under such constraints: the pair witness is generic over the parameter.
package main

import (
	"fmt"
	"time"

	"UnnamedConstraintParameter/lib"
)

type Key[K comparable, V any] interface{ Get(V) string }
type Stringish[E any] interface{ String() string }
type Said func() string
type Gen[U any] func(U) string
type GetSaid func(int) string

func (f Said) Name() string        { return f() }
func (g Gen[U]) Name() string      { var u U; return "gen " + g(u) }
func (g GetSaid) Get(n int) string { return g(n) }

func KeyOf[T Key[K, V], K comparable, V any](t T, k K, v V) string { return t.Get(v) + fmt.Sprint(k) }
func Text[T Stringish[E], E any](t T, e E) string                  { return t.String() + fmt.Sprintf(" %T", e) }
func viaFunc[E any](e E) string {
	return NameOf[Gen[E], E](func(E) string { return "in" }, e) + NameOf[Gen[E], []E](func(E) string { return "in" }, nil) + lib.NameOf[Said, E](func() string { return "fn" }, e)
}

func funcs() {
	f := Said(func() string { return "f" })
	g := Gen[int](func(i int) string { return fmt.Sprint("g", i) })
	fmt.Println(NameOf(f, 1), NameOf(f, "s"), NameOf(g, 1), NameOf(g, "s"))
	fmt.Println(lib.NameOf(f, 1), lib.NameOf(f, "s"), lib.NameOf(g, 1), lib.NameOf(g, "s"))
	fmt.Println(KeyOf(GetSaid(func(i int) string { return fmt.Sprint(i, "!") }), "k", 5), KeyOf(GetSaid(func(i int) string { return "z" }), 1.5, 5))
	fmt.Println(Text(time.Second, 1), Text(time.Second, "s"), Text(time.Monday, true))
	fmt.Println(viaFunc(true), Marked[Said, int]{f}.Say(), Marked[Said, string]{f}.Say(), Marked[Gen[int], string]{g}.Say())
	fmt.Printf("%T\n", Marked[Said, string]{f})
}

type Marked[T Marker[U], U any] struct{ T T }

func (m Marked[T, U]) Say() string { return m.T.Name() }
