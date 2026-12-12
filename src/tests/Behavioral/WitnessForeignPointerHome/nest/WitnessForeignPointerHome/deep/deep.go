// Package deep sits where its namespace chain repeats the module's first segment
// (go.WitnessForeignPointerHome.nest.WitnessForeignPointerHome), so a pair witness that named meta's type relative to
// the namespace would bind that segment to the nearer namespace.
package deep

import "WitnessForeignPointerHome/meta"

type Named interface {
	GetName() string
}

// Box's methods call T's, so it carries the witness.
type Box[T Named] struct{ items []T }

func (b *Box[T]) Add(t T) { b.items = append(b.items, t) }

func (b *Box[T]) Names() string {
	out := ""
	for _, t := range b.items {
		out += t.GetName() + ";"
	}
	return out
}

func Run() string {
	var b Box[*meta.ObjectMeta]
	b.Add(&meta.ObjectMeta{Name: "deep"})
	b.Add(&meta.ObjectMeta{Name: "nest"})
	return b.Names()
}
