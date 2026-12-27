package main

import (
	"errors"
	"fmt"

	"SlicesOfPointersToGenerics/lib"
)

type failure struct{ s string }

func (f *failure) Error() string { return f.s }

type code int

func (c code) Error() string { return fmt.Sprint("code ", int(c)) }

func each[E error](es []E, f func(int)) (r string) {
	for i := range es {
		f(i)
		r += es[i].Error() + ";"
	}
	return
}

func through[E error](es []E, f func()) string { return lib.After(f, es...) }

func first[E error](es []E) (func() string, error) {
	return func() string { return es[0].Error() }, es[0]
}

func turn[E error](es []E) string {
	es[0], es[1] = es[1], es[0]
	return es[0].Error()
}

type group[E error] struct{ all []E }

func (g *group[E]) text(f func()) string { f(); return lib.Texts(g.all) }

// errorsToo gives a []*T to functions over error: they have the caller's slice as well.
func errorsToo() {
	a, b := &failure{"a"}, &failure{"b"}
	es := []*failure{a, b}
	fmt.Println(lib.Texts(es), lib.Texts([]code{1, 2}), lib.Texts([]error{a, code(3)}), lib.Texts[*failure](nil) == "")
	fmt.Println(each(es, func(i int) { es[1] = &failure{"during"} }))
	fmt.Println(lib.After(func() { es[0] = b }, es...), lib.After(func() { b = nil }, a, a))
	fmt.Println(through(es, func() { es[1] = a }))
	read, e := first(es)
	es[0] = &failure{"later"}
	fmt.Println(read(), e, errors.Is(e, e))
	fmt.Println(turn(es), es[0], es[1])
	g := &group[*failure]{all: es}
	fmt.Println(g.text(func() { es[0] = &failure{"held"} }))
	f := each[*failure]
	fmt.Println(f(es, func(i int) { es[i] = a }))
	mixed := []error{a, code(4)}
	fmt.Println(each(mixed, func(i int) { mixed[1] = es[0] }), turn(mixed) == "a")
}
