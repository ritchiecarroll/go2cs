package main

// A nil pointer whose value is a slice, a map, a pointer, an interface, a func or a channel, or is of a type parameter's
// type. The converter reads and writes such a value through ValueSlot, which may hold a null; the nil pointer itself has
// no slot. It is one object for all nil pointers of its type, so a store into it was read back through every other one.

import "fmt"

var steps int

type pslice *[]int

type slot[P any] struct{ p P }

func try(name string, f func()) {
	steps = 0
	defer func() {
		r := recover()
		fmt.Println(name, "steps", steps, "panic", r)
	}()
	f()
}

func discard[P ~*T, T any](p P)            { _ = *p; steps++ }
func discardLocal[P ~*T, T any](p P)       { q := p; _ = *q; steps++ }
func discardTwo[P ~*T, T any](p, q P)      { _, _ = *p, *q; steps++ }
func discardField[P ~*T, T any](s slot[P]) { _ = *s.p; steps++ }
func discardCall[P ~*T, T any](f func() P) { _ = *f(); steps++ }
func discardSlice[P ~*[]int](p P)          { _ = *p; steps++ }

func discardInner[P ~*Q, Q ~*T, T any](p P) { _ = **p; steps++ }

func discardCaptured[P ~*T, T any](p P) {
	func() { _ = *p }()
	steps++
}

func unread[P ~*T, T any](p P) {
	x := *p
	_ = x
	steps++
}

func compared[P ~*T, T comparable](p P) {
	if *p == *p {
	}
	switch *p {
	}
	steps++
}

func load[P ~*T, T any](p P) T { return *p }

func store[P ~*T, T any](p P, x T) {
	*p = x
	steps++
}

func same[T any](p *T) *T { return p }

func loadSame[T any](p *T) T {
	q := same(p)
	return *q
}

func storeSame[T any](p *T, x T) {
	q := same(p)
	*q = x
	steps++
}

func slots() {
	one := 1
	pi := &one
	var np *int

	try("discard", func() { discard(pi) })
	try("discard nil", func() { discard[*int](nil) })
	try("discard nil node", func() { discard[*node](nil) })
	try("discard nil slice", func() { discard[*[]int](nil) })
	try("discard nil any", func() { discard[*any](nil) })
	try("discard nil defined", func() { discard[pslice](nil) })
	try("discard nil, core", func() { discardSlice[*[]int](nil) })
	try("discard nil local", func() { discardLocal[*int](nil) })
	try("discard nil, second", func() { discardTwo(pi, nil) })
	try("discard nil, first", func() { discardTwo(nil, pi) })
	try("discard nil field", func() { discardField(slot[*int]{}) })
	try("discard nil field, given", func() { discardField(slot[*int]{nil}) })
	try("discard nil result", func() { discardCall(func() *int { return nil }) })
	try("discard nil inner", func() { discardInner(&np) })
	try("discard nil outer", func() { discardInner[**int](nil) })
	try("discard nil captured", func() { discardCaptured[*int](nil) })
	try("unread nil", func() { unread[*int](nil) })
	try("compared nil", func() { compared[*int](nil) })

	try("store nil", func() { store[*int](nil, 7) })
	try("load nil", func() { fmt.Println(load[*int](nil)) })
	try("store nil slice", func() { store[*[]int](nil, []int{7}) })
	try("load nil slice", func() { fmt.Println(load[*[]int](nil)) })
	try("load nil node", func() { fmt.Println(load[*node](nil)) })
	try("load nil any", func() { fmt.Println(load[*any](nil)) })
	try("store nil, same", func() { storeSame(nil, 7) })
	try("load nil, same", func() { fmt.Println(loadSame[int](nil)) })
	try("load and store", func() { store(pi, 7); fmt.Println(load(pi), loadSame(pi)) })

	try("store converted nil", func() { *(*[]int)(nil) = []int{7}; steps++ })
	try("load converted nil", func() { p := (*[]int)(nil); fmt.Println(*p) })
	try("append to converted nil", func() { p := (*[]int)(nil); *p = append(*p, 7); steps++ })
	try("map of converted nil", func() { p := (*map[string]int)(nil); (*p)["a"] = 7; steps++ })
	try("pointer of converted nil", func() { p := (**node)(nil); *p = &node{}; steps++ })
	try("func of converted nil", func() { p := (*func())(nil); fmt.Println(*p == nil) })
	try("chan of converted nil", func() { p := (*chan int)(nil); fmt.Println(*p == nil) })
	try("error of converted nil", func() { p := (*error)(nil); fmt.Println(*p) })
	try("range of asserted nil", func() {
		var a any = (*[]int)(nil)
		for range *a.(*[]int) {
		}
		steps++
	})

	// What a pointer that is not nil holds may be nil.
	try("held nils", func() {
		var s []int
		var e error
		var f func()
		fmt.Println(load(&s) == nil, load(&e) == nil, load(&f) == nil, load(&np) == nil)
	})
}
