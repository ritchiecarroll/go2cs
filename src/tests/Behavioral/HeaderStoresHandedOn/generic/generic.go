// Package generic stores through pointers to values of its type parameters.
package generic

func Set[T any](p *T, v T) { *p = v }
func SetIf[T any](p *T, v T, ok bool) (old T) {
	old = *p
	if ok {
		*p = v
	}
	return old
}
func Swap[T any](a, b *T)            { *a, *b = *b, *a }
func Zero[T any](p *T)               { var z T; *p = z }
func Add[T int | float64](p *T, v T) { *p += v; *p = *p + v }

type Holder[T any] struct{ P *T }

func (h Holder[T]) Set(v T)  { *h.P = v }
func (h *Holder[T]) Put(v T) { *h.P = v }
func Each[T any](ps []*T, v T) {
	for _, p := range ps {
		*p = v
	}
}
func Later[T any](p *T, v T) func() { return func() { *p = v } }
func Slot[T comparable](p *T, v T) bool {
	if *p == v {
		return false
	}
	*p = v
	return true
}
func Ptr[T any, P ~*T](p P, v T) { *p = v }
func Cloned[T any](p, q *T)      { *p = *q }

func Last[T any](p *T, values []T) {
	for _, *p = range values {
	}
}

func Receive[T any](p *T, c chan T) (ok bool) {
	select {
	case *p, ok = <-c:
	}
	return ok
}
