// Package lib holds generic interfaces over a method constraint, as an ordinary library exports them: no method of
// them names a generic struct, so none carries a witness.
package lib

import "fmt"

type Object interface{ Name() string }

// Handler uses T only as a plain parameter.
type Handler[T Object] interface{ OnAdd(o T) }

// Informer holds the interface.
type Informer[T Object] struct{ h Handler[T] }

func (i *Informer[T]) SetHandler(h Handler[T]) { i.h = h }

func (i *Informer[T]) Add(o T) {
	fmt.Println("adding", o.Name())
	i.h.OnAdd(o)
}

// Holder holds one and has no methods.
type Holder[T Object] struct{ H Handler[T] }

// Lister uses T in a slice.
type Lister[T Object] interface{ List() []T }

// Names takes the interface in an exported function that calls T's method.
func Names[T Object](l Lister[T]) []string {
	var names []string
	for _, o := range l.List() {
		names = append(names, o.Name())
	}
	return names
}

// Notify takes the interface and calls no method of T.
func Notify[T Object](h Handler[T], items ...T) {
	for _, o := range items {
		h.OnAdd(o)
	}
}

// Store embeds both.
type Store[T Object] interface {
	Handler[T]
	Lister[T]
	Get(name string) (T, bool)
}

// Printer is over another package's constraint.
type Printer[T fmt.Stringer] interface{ Print(v T) string }

type Printers[T fmt.Stringer] struct{ All []Printer[T] }

func (p Printers[T]) Print(v T) (out []string) {
	for _, one := range p.All {
		out = append(out, one.Print(v)+"/"+v.String())
	}
	return out
}

// Node is a constraint itself, over T.
type Node[T Object] interface {
	Value() T
	Next() bool
}

// Walk is over a parameter constrained by the generic interface.
func Walk[T Object, N Node[T]](n N) []string {
	var names []string
	for n.Next() {
		names = append(names, n.Value().Name())
	}
	return names
}

// Mem implements Store inside the library.
type Mem[T Object] struct{ items []T }

func NewMem[T Object]() Store[T] { return &Mem[T]{} }

func (m *Mem[T]) OnAdd(o T) { m.items = append(m.items, o) }
func (m *Mem[T]) List() []T { return m.items }
func (m *Mem[T]) Get(name string) (found T, ok bool) {
	for _, o := range m.items {
		if o.Name() == name {
			return o, true
		}
	}
	return found, false
}

// Walker is a type over a parameter constrained by the generic interface.
type Walker[T Object, N Node[T]] struct{ Start N }

func (w Walker[T, N]) First() string {
	w.Start.Next()
	return w.Start.Value().Name()
}

// Sink is over a constraint written in place.
type Sink[T interface{ Name() string }] interface{ Put(o T) int }

type Sinks[T interface{ Name() string }] struct{ All []Sink[T] }

func (s *Sinks[T]) Put(o T) (sum int) {
	for _, one := range s.All {
		sum += one.Put(o) + len(o.Name())
	}
	return sum
}
