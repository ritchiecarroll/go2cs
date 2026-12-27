package lib

import (
	"errors"
	"fmt"
)

type LibErr struct{ N int }

func (e *LibErr) Error() string {
	if e == nil {
		return "nil lib error"
	}
	return fmt.Sprint("lib ", e.N)
}

type Plain struct{ S string }

func (p Plain) Error() string { return "plain " + p.S }

func Show[T error](e T) string { return e.Error() }

func Zero[T error]() string {
	var e T
	return e.Error()
}

func Parse[T error](raw string) error {
	var e T
	if raw == "" {
		return errors.New("empty")
	}
	return e
}

type Box[E error] struct {
	Err  E
	Seen []E
}

func (b *Box[E]) Add(e E) { b.Err = e; b.Seen = append(b.Seen, e) }

func (b *Box[E]) Text() string {
	s := b.Err.Error()
	for _, e := range b.Seen {
		s += "," + e.Error()
	}
	return s
}

func NewBox[E error](e E) *Box[E] { b := &Box[E]{}; b.Add(e); return b }

type Pair[K comparable, E error] struct {
	Key K
	Err E
}

func Collect[K comparable, E error](m map[K]E, k K) (Pair[K, E], bool) {
	e, ok := m[k]
	return Pair[K, E]{k, e}, ok
}

func Join[E error](es ...E) error {
	var all []error
	for _, e := range es {
		all = append(all, e)
	}
	return errors.Join(all...)
}

func Fill[E error](es []E, e E) []E {
	es[0] = e
	return append(es, e)
}

func As[T error](err error) (T, bool) {
	var t T
	ok := errors.As(err, &t)
	return t, ok
}
