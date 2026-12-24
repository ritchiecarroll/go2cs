package lib

// Made answers the instantiation as an any: every package names one type for it.
func Made() any { return NewStore[*Word, *Equal[*Word]](&Equal[*Word]{}) }

// Generic instantiates the store over its own type parameter.
func Generic[T Item[T]](vs ...T) any {
	s := NewStore[T, *Equal[T]](new(Equal[T]))
	for _, v := range vs {
		s.Put(v)
	}
	return s
}

// Outer holds the comparator and hands its address to the store.
type Outer[T Item[T]] struct {
	Store *Store[T, *Equal[T]]
	Own   Equal[T]
}

func NewOuter[T Item[T]]() *Outer[T] {
	o := &Outer[T]{}
	o.Store = NewStore[T, *Equal[T]](&o.Own)
	return o
}

type Sizer interface{ Size() int }

// Box satisfies its own constraint, so it nests.
type Box[S Sizer] struct{ In S }

func (b *Box[S]) Size() int { return b.In.Size() + 1 }

type Nest[S Sizer] struct{ H Box[*Box[S]] }
