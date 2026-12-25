package lib

type Namer interface{ Name() string }

type Base struct{ ID string }

func (b Base) Name() string { return b.ID }

type PBase struct{ ID string }

func (b *PBase) Name() string { return b.ID }

type Mid struct{ Base }

type ViaStruct[T any] struct {
	Base
	V T
}

type ViaPtr[T any] struct {
	*PBase
	V T
}

type Deep[T any] struct {
	Mid
	V T
}

type Keyed interface{ Key() string }

type Entry[K comparable, V any] struct {
	K K
	V V
}

func (e Entry[K, V]) Key() K { return e.K }

type Conv[A, B any] interface{ Do(A) B }

type Fixed[T any] struct{}

func (Fixed[T]) Do(x T) int { return 1 }

type Tagged[T any] interface{ Tag() string }

type Same[A, B any] struct{}

func (Same[A, B]) Tag() string { return "same" }
