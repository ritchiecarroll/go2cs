package lib

import (
	"errors"
	"fmt"
	"net"
	"sort"
	"strings"

	"WitnessOfAForeignEmbed/deep"
)

type Entity interface {
	ID() int
	fmt.Stringer
}

func Join[S fmt.Stringer](xs []S, sep string) string {
	var ss []string
	for _, x := range xs {
		ss = append(ss, x.String())
	}
	return strings.Join(ss, sep)
}
func List[E Entity](xs []E) string { return fmt.Sprint(xs[0].ID(), " ", Join(xs, "+")) }

type Store[E Entity] struct{ items []E }

func (s *Store[E]) Add(xs ...E) *Store[E] { s.items = append(s.items, xs...); return s }
func (s *Store[E]) String() string        { return List(s.items) + "|" + Join(s.items, ",") }

type Failure interface {
	error
	Code() int
}

func texts[E error](es []E) (r string) {
	for _, e := range es {
		r += e.Error() + ";"
	}
	return
}
func Failures[F Failure](fs []F) string {
	sort.Slice(fs, func(i, j int) bool { return fs[i].Code() < fs[j].Code() })
	return texts(fs) + errors.Join(all(fs)...).Error()
}
func all[E error](es []E) (r []error) {
	for _, e := range es {
		r = append(r, e)
	}
	return
}

// Net reaches error through net.Error, which has no witness here.
func Net[N net.Error](ns []N) string { return fmt.Sprint(ns[0].Timeout(), " ", texts(ns)) }

type Item interface {
	deep.Titled
	deep.Shower
	deep.Holder[int]
	Entity
}

func held[V any, H deep.Holder[V]](hs []H) (r []V) {
	for _, h := range hs {
		r = append(r, h.Held())
	}
	return
}
func Items[I Item](is []I) string {
	is[len(is)-1] = is[0]
	return fmt.Sprint(is[0].Title(), " ", Join(is, "&"), " ", deep.Show(is), " ", List(is), " ", held[int](is), " ", is[0].Show(), is[0].Held(), is[0].String())
}
