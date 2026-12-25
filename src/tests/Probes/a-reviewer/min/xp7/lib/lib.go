// Package lib has a generic type whose methods call an unexported constraint method.
package lib

type Marked interface {
	mark(note string)
	Open() int
}

type Base struct{ Sum int }

func (b *Base) mark(note string) { b.Sum += len(note) }
func (b *Base) Open() int        { return b.Sum }

type Holder[T Marked] struct{ V T }

func (h Holder[T]) Bump() int   { h.V.mark("h"); return h.V.Open() }
func (h *Holder[T]) Twice() int { h.V.mark("p"); h.V.mark("q"); return h.V.Open() }

func NewHolder[T Marked](v T) *Holder[T] { return &Holder[T]{V: v} }

func Mark[T Marked](v T) int { v.mark("note"); return v.Open() }

func Run() (int, int) {
	b := &Base{}
	h := Holder[*Base]{V: b}
	return h.Bump(), NewHolder(b).Twice()
}
