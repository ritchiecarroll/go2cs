// Package lib declares constraints whose type argument no method settles, and names its own instantiations of them
// with values of every kind and with methods of unusual names and signatures.
package lib

import (
	"fmt"

	"P3WK/base"
)

type Namer[U any] interface{ ToString() string }
type Hasher[U any] interface{ GetHashCode() int }
type Typer[U any] interface{ GetType() string }
type Eq[U any] interface{ Equals(o int) bool }
type Self[U any] interface{ Tag() string }
type Marker[U any] interface{ Name() string }
type Multi[U any] interface {
	Pair() (int, string)
	Sum(xs ...int) int
	Each(fn func(int))
	Reset()
}

type Tag string

func (t Tag) ToString() string    { return "ts " + string(t) }
func (t Tag) GetHashCode() int    { return len(t) }
func (t Tag) GetType() string     { return "type " + string(t) }
func (t Tag) Equals(o int) bool   { return len(t) == o }
func (t Tag) Tag() string         { return "self " + string(t) }
func (t Tag) Name() string        { return "name " + string(t) }
func (t Tag) Pair() (int, string) { return len(t), string(t) }
func (t Tag) Reset()              {}
func (t Tag) Sum(xs ...int) int {
	n := len(t)
	for _, x := range xs {
		n += x
	}
	return n
}
func (t Tag) Each(fn func(int)) {
	for i := range len(t) {
		fn(i)
	}
}

type Num int

func (n Num) Name() string { return fmt.Sprint("num ", int(n)) }

type Words []string

func (w Words) Name() string { return fmt.Sprint("words ", len(w)) }

type Dict map[string]int

func (d Dict) Name() string { return fmt.Sprint("dict ", len(d)) }

type Arr [2]int

func (a Arr) Name() string { return fmt.Sprint("arr ", a[0]+a[1]) }

type Ch chan int

func (c Ch) Name() string { return fmt.Sprint("ch ", cap(c)) }

type Rec struct{ A, B int }

func (r Rec) Name() string { return fmt.Sprint("rec ", r.A+r.B) }

type Outer struct{ Tag }

type OuterP struct{ *Rec }

type Far struct {
	base.Tag
	N int
}

type PRec struct{ n int }

func (p *PRec) Name() string { return fmt.Sprint("prec ", p.n) }

type Iface interface{ Name() string }

type Marked[T Marker[U], U any] struct {
	V T
	U U
}

func (m Marked[T, U]) Name() string { return fmt.Sprint(m.V.Name(), "/", m.U) }

func NameOf[T Marker[U], U any](t T, u U) string  { return fmt.Sprint(t.Name(), " ", u) }
func ShowNamer[T Namer[U], U any](t T, u U) string { return fmt.Sprint(t.ToString(), " ", u) }
func ShowHasher[T Hasher[U], U any](t T, u U) string {
	return fmt.Sprint(t.GetHashCode(), " ", u)
}
func ShowTyper[T Typer[U], U any](t T, u U) string { return fmt.Sprint(t.GetType(), " ", u) }
func ShowEq[T Eq[U], U any](t T, u U) string       { return fmt.Sprint(t.Equals(3), " ", u) }
func ShowSelf[T Self[U], U any](t T, u U) string   { return fmt.Sprint(t.Tag(), " ", u) }
func ShowMulti[T Multi[U], U any](t T, u U) string {
	n, s := t.Pair()
	total := 0
	t.Each(func(i int) { total += i })
	t.Reset()
	return fmt.Sprint(n, s, t.Sum(), t.Sum(1, 2), total, u)
}

func Report() []string {
	out := []string{}
	t := Tag("abc")
	out = append(out, ShowNamer(t, 1), ShowHasher(t, "h"), ShowTyper(t, 2.5), ShowEq(t, true), ShowSelf(t, 'x'), ShowMulti(t, 7))
	f := ShowNamer[Tag, string]
	out = append(out, f(t, "f"))
	out = append(out, NameOf(Num(4), 1), NameOf(Words{"a", "b"}, 1), NameOf(Dict{"a": 1}, 1), NameOf(Arr{1, 2}, 1),
		NameOf(make(Ch, 3), 1), NameOf(Rec{1, 2}, 1))
	out = append(out, NameOf(Outer{"o"}, 1), NameOf(OuterP{&Rec{2, 3}}, 1), NameOf(Far{base.Tag("far"), 1}, 1),
		NameOf(base.Tag("bt"), 1))
	out = append(out,
		Marked[Num, string]{4, "s"}.Name(), Marked[Words, string]{Words{"a"}, "s"}.Name(), Marked[Dict, string]{Dict{}, "s"}.Name(),
		Marked[Arr, string]{Arr{3, 4}, "s"}.Name(), Marked[Ch, string]{make(Ch, 1), "s"}.Name(), Marked[Outer, string]{Outer{"p"}, "s"}.Name(),
		Marked[OuterP, string]{OuterP{&Rec{1, 1}}, "s"}.Name(), Marked[Far, string]{Far{"f", 2}, "s"}.Name(),
		Marked[base.Tag, string]{"bt", "s"}.Name())
	out = append(out, fmt.Sprintf("%T", Marked[Far, string]{}))
	return out
}
