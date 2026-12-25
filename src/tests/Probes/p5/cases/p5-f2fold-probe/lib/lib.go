package lib

type Keyed interface{ Key() string }

type Entry[K comparable, V any] struct {
	K K
	V V
}

func (e Entry[K, V]) Key() K { return e.K }

type Conv[T, R any] interface{ Do(T) R }

type Fixed[T any] struct{ N int }

func (f Fixed[T]) Do(T) int { return f.N }

type Named interface{ Name() string }

type Inner struct{ S string }

func (i Inner) Name() string { return i.S }

type Wrap[T any] struct {
	Inner
	V T
}

type PtrWrap[T any] struct {
	*Inner
	V T
}

type Mid[T any] struct{ Wrap[T] }

type Agent interface{ ID() string }

type Agg interface{ Count() int }

type Funcs[T Agent] struct{ Items []T }

func (f Funcs[T]) Count() int {
	n := 0
	for _, it := range f.Items {
		if it.ID() != "" {
			n++
		}
	}
	return n
}

type Tagged[T any] interface{ Tag() string }

type Same[A, B any] struct{}

func (Same[A, B]) Tag() string { return "same" }
