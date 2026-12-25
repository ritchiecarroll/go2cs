// Package lib declares generic constraints and its own value types under them, at instantiations the values' methods do
// not settle, and names those instantiations itself.
package lib

import "fmt"

type keyed[U any] interface {
	key() string
	Name() string
}

type Marker[U any] interface{ Name() string }

type Getter[T any] interface{ Get() T }

type Cloner[T any] interface{ Clone() T }

type Tag string

func (t Tag) Name() string { return "tag " + string(t) }
func (t Tag) key() string  { return "k:" + string(t) }

type Listed[E any] struct{ Elems []E }

func (l Listed[E]) Get() []E { return l.Elems }

type CM[K comparable, V any] map[K]V

func (m CM[K, V]) Clone() CM[K, V] {
	c := CM[K, V]{}
	for k, v := range m {
		c[k] = v
	}
	return c
}

type Marked[T Marker[U], U any] struct {
	V T
	U U
}

func (m Marked[T, U]) Name() string   { return m.V.Name() }
func (m Marked[T, U]) String() string { return fmt.Sprintf("%s/%v", m.V.Name(), m.U) }

type Keyed[T keyed[U], U any] struct{ V T }

func (k Keyed[T, U]) Key() string { return k.V.key() + "|" + k.V.Name() }

type Hold[T Getter[U], U any] struct{ V T }

func (h Hold[T, U]) First() U { return h.V.Get() }

type Store[K comparable, V Cloner[V]] struct{ m map[K]V }

func NewStore[K comparable, V Cloner[V]]() *Store[K, V] { return &Store[K, V]{m: map[K]V{}} }
func (s *Store[K, V]) Put(k K, v V)                     { s.m[k] = v.Clone() }
func (s *Store[K, V]) Get(k K) V                        { return s.m[k] }

func NameOf[T Marker[U], U any](t T, u U) string { return fmt.Sprint(t.Name(), " ", u) }

func Zero[T Getter[U], U any]() U {
	var t T
	return t.Get()
}

type TagInt = Marked[Tag, int]

type Wrap struct {
	Marked[Tag, string]
	N int
}

type Deep struct {
	H Hold[Listed[Marked[Tag, int]], []Marked[Tag, int]]
}

var Counter = NewStore[string, CM[string, int]]()

func MakeInt() TagInt              { return TagInt{V: "a", U: 1} }
func MakeStr() Marked[Tag, string] { return Marked[Tag, string]{V: "b", U: "s"} }
func MakeWrap() Wrap               { return Wrap{MakeStr(), 2} }

func Report() []string {
	out := []string{}
	out = append(out, MakeInt().Name(), MakeStr().String(), MakeWrap().Name())
	out = append(out, Keyed[Tag, bool]{V: "k"}.Key())
	h := Hold[Listed[int], []int]{Listed[int]{[]int{1, 2}}}
	out = append(out, fmt.Sprint(h.First(), len(Zero[Listed[string], []string]())))
	out = append(out, NameOf(Tag("n"), 3.5), NameOf(Tag("m"), "u"))
	Counter.Put("x", CM[string, int]{"a": 1})
	c := Counter.Get("x")
	c["a"] = 5
	Counter.Put("y", c)
	out = append(out, fmt.Sprint(Counter.Get("x"), Counter.Get("y")))
	f := MakeInt().Name
	var s fmt.Stringer = MakeStr()
	out = append(out, f(), s.String())
	var d Deep
	d.H.V.Elems = []Marked[Tag, int]{MakeInt()}
	out = append(out, d.H.First()[0].Name(), fmt.Sprintf("%T %T %T", MakeInt(), h, Counter))
	var a any = MakeStr()
	_, isInt := a.(Marked[Tag, int])
	_, isStr := a.(Marked[Tag, string])
	out = append(out, fmt.Sprint(isInt, isStr))
	return out
}
