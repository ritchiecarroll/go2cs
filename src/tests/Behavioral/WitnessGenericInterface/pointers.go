package main

import (
	"fmt"

	"WitnessGenericInterface/ctrl"
	"WitnessGenericInterface/lib"
)

// pod carries its methods by pointer, so a handler of *pod sees the caller's own value.
type pod struct{ name string }

func (p *pod) Name() string   { return p.name }
func (p *pod) String() string { return "*" + p.name }

type renaming struct{ seen []*pod }

func (r *renaming) OnAdd(o *pod) {
	o.name += "!"
	r.seen = append(r.seen, o)
}
func (r *renaming) List() []*pod           { return r.seen }
func (r *renaming) Print(v *pod) string    { return "print " + v.name }
func (r *renaming) Reconcile(o *pod) error { o.name += "?"; return nil }

// local is this package's own generic interface and holder, unexported and instantiated with a pointer.
type named interface{ Name() string }

type local[T named] interface{ OnAdd(o T) }

type localHolder[T named] struct{ l local[T] }

func (h localHolder[T]) add(o T) string {
	h.l.OnAdd(o)
	return o.Name()
}

func pointers() {
	a := &pod{"a"}
	r := &renaming{}

	inf := &lib.Informer[*pod]{}
	inf.SetHandler(r)
	inf.Add(a)
	lib.Notify[*pod](r, a)
	fmt.Println(a.name, lib.Names[*pod](r), r.seen[0] == a)

	held := lib.Holder[*pod]{H: r}
	held.H.OnAdd(a)
	fmt.Println(a.name, lib.Printers[*pod]{All: []lib.Printer[*pod]{r}}.Print(a))

	store := lib.NewMem[*pod]()
	store.OnAdd(a)
	got, ok := store.Get(a.name)
	fmt.Println(got == a, ok)

	plain := ctrl.AsReconciler[*pod](r, a)
	fmt.Println(plain.Reconcile(ctrl.Request{Name: a.name}), a.name)
	fmt.Println(localHolder[*pod]{r}.add(a))
	fmt.Println(localHolder[item]{printing{"local"}}.add(item{"i"}))
}
