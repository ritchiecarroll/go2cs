// Package lib has constraints with methods only this package can name.
package lib

import "fmt"

type Marked interface {
	mark(note string)
	Open() int
}

type Sealed[T any] interface {
	seal(T) T
	Open() T
}

type Base struct{ Sum int }

func (b *Base) mark(note string) { b.Sum += len(note) }
func (b *Base) seal(v int) int   { b.Sum += v; return b.Sum * 2 }
func (b *Base) Open() int        { return b.Sum }

type Tag struct{ S string }

func (t Tag) label(prefix string) string { return prefix + t.S }
func (t Tag) pair() (string, int)        { return t.S, len(t.S) }
func (t Tag) many(xs ...int) int {
	n := len(t.S)
	for _, x := range xs {
		n += x
	}
	return n
}

type Labeled interface {
	label(string) string
	pair() (string, int)
	many(...int) int
}

func Mark[T Marked](v T) int {
	var z T
	_ = z
	v.mark("note")
	return v.Open()
}

func MarkAll[T Marked](vs ...T) (n int) {
	for _, v := range vs {
		v.mark("a")
		n += v.Open()
	}
	return n
}

func Later[T Marked](v T) func(string) int {
	var z T
	f := v.mark
	return func(s string) int { f(s); return v.Open() + len(fmt.Sprint(any(z) == nil)) }
}

func AsMarked[T Marked](v T) Marked { return v }
func ViaIface(m Marked) int         { m.mark("xx"); return m.Open() }

type Holder[T Marked] struct{ V T }

func (h Holder[T]) Bump() int { h.V.mark("h"); return h.V.Open() }

func Use[T any, S Sealed[T]](s S, v T) (T, T, bool) {
	var z S
	return s.seal(v), s.Open(), any(z) == nil
}

func Label[T Labeled](v T, p string) string {
	var z T
	s, n := v.pair()
	return fmt.Sprint(v.label(p), " ", s, " ", n, " ", v.many(), " ", v.many(1, 2), " ", any(z) == nil)
}

func Labels[T Labeled](vs []T) []string {
	var out []string
	for i, v := range vs {
		out = append(out, v.label(fmt.Sprint(i, ":")))
	}
	return out
}

func ZeroLabel[T Labeled]() string {
	var z T
	if any(z) == nil {
		return "nil"
	}
	return z.label("zero:") + fmt.Sprint(z.many(4))
}

func Both[A Marked, B Labeled](a A, b B) string {
	var za A
	var zb B
	a.mark(b.label(""))
	return fmt.Sprint(a.Open(), " ", b.label("b:"), " ", any(za) == nil, " ", any(zb) == nil)
}
