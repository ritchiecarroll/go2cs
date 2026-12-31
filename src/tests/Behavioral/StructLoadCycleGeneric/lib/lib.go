// Package lib declares a generic struct and structs that reach themselves through it.
package lib

type Wrap[T any] struct {
	Items []T
	n     int
}

func (w *Wrap[T]) Add(t T) { w.Items = append(w.Items, t); w.n++ }
func (w Wrap[T]) N() int   { return w.n }

type Pub struct {
	In PubIn
	ID int
}
type PubIn struct {
	Kids  Wrap[Pub]
	small Wrap[Pub]
}

func (p *PubIn) Small() *Wrap[Pub] { return &p.small }

type Holder struct{ PubIn }

// List closes its cycle with a slice, stored as golib's cell.
type List struct {
	In ListIn
	ID int
}
type ListIn struct{ Lists []List }
