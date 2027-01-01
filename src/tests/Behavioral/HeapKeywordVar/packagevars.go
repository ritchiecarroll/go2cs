package main

import "fmt"

type record struct {
	n     int
	event [2]int
	in    struct{ out int }
}

func (r *record) inc()          { r.n++ }
func (r *record) self() *record { return r }

// Package variables whose names C# reserves. The box of `params` is named `Ꮡparams`, whatever is taken of it: the
// variable, a field, an element, or the receiver of a pointer method.
var (
	params [3]int
	lock   record
	event  [2]record
	fixed  [2][2]int
	ref    = make([]record, 2)
	object = &record{}
)

func plus(p *int, n int) *int { *p += n; return p }

func packageVars() {
	p := &params[1]
	*p = 1
	i := 2
	plus(&params[i], 5)
	whole := &params
	whole[0] = 9
	fmt.Println(params, *p)

	q := &lock.n
	*q = 2
	in := &lock.in
	in.out = 3
	plus(&lock.event[1], 4)
	plus(&lock.in.out, 1)
	lock.self().inc()
	inc := lock.inc
	inc()
	fmt.Println(lock, *q)

	e := &event[1]
	e.n = 6
	plus(&event[i-1].n, 1)
	event[0].self().inc()
	arr := &event[0].event
	arr[1] = 7
	fmt.Println(event)

	plus(&fixed[1][1], 8)
	row := fixed[1][:]
	row[0] = 9
	plus(&ref[1].n, 10)
	plus(&object.event[0], 11)
	fmt.Println(fixed, ref, *object)
}
