package lib2

type C struct{ Kind string }
type B struct{ C }
type A struct{ N int }

func (a A) Kind() string  { return "A.Kind" }
func (a *A) Mark() string { return "A.Mark" }

type S struct {
	A
	B
}
type G[T any] struct {
	Kind T
}
type H[T any] struct{ G[T] }

func (h *H[T]) Kind() string { return "H.Kind" }

type HD[T any] H[T]
