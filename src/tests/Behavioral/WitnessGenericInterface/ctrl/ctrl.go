// Package ctrl holds another package's generic interface over its own type parameter.
package ctrl

import (
	"errors"

	"WitnessGenericInterface/lib"
)

type Controller[T lib.Object] struct{ Handler lib.Handler[T] }

func (c Controller[T]) Run(o T) string {
	c.Handler.OnAdd(o)
	return "ran " + o.Name()
}

// Reconciler is this package's own generic interface over lib's constraint.
type Reconciler[T lib.Object] interface{ Reconcile(o T) error }

type Request struct{ Name string }

type PlainReconciler interface{ Reconcile(r Request) error }

type adapter[T lib.Object] struct {
	objects map[string]T
	inner   Reconciler[T]
}

var ErrNotFound = errors.New("not found")

func (a *adapter[T]) Reconcile(r Request) error {
	o, ok := a.objects[r.Name]
	if !ok {
		return ErrNotFound
	}
	return a.inner.Reconcile(o)
}

// AsReconciler makes a plain reconciler from a typed one.
func AsReconciler[T lib.Object](inner Reconciler[T], objects ...T) PlainReconciler {
	a := &adapter[T]{objects: map[string]T{}, inner: inner}
	for _, o := range objects {
		a.objects[o.Name()] = o
	}
	return a
}

// Stored converts lib's own implementation to lib's interface inside this package's generic function.
func Stored[T lib.Object](items ...T) lib.Store[T] {
	m := &lib.Mem[T]{}
	for _, o := range items {
		m.OnAdd(o)
	}
	return m
}
