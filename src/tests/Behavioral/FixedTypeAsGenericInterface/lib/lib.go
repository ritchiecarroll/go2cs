package lib

type I[T I[T]] interface{ Same(T) bool }
type W struct{ n int }

func (w *W) Same(o *W) bool { return w == o }

type Option[T any] interface{ Name() string }
type Some[T any] struct{ V T }

func (s Some[T]) Name() string { return "lib some" }

type Couple[A, B any] struct {
	A A
	B B
}

func (c Couple[A, B]) Name() string { return "lib couple" }

type PCouple[A, B any] struct{ S string }

func (p *PCouple[A, B]) Name() string { return p.S }
