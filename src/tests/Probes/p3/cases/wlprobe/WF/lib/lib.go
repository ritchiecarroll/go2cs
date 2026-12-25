package lib

type Box[T any] struct {
	Val  T
	Tag  int
	Vals []T
	M    map[string]T
	P    *T
	F    func(T) T
	note string
}

func NewBox[T any](v T) Box[T] {
	return Box[T]{Val: v, Tag: 1, Vals: []T{v}, M: map[string]T{"k": v}, note: "n"}
}

func (b Box[T]) Note() string { return b.note }

func (b *Box[T]) SetNote(s string) { b.note = s }

type Pair[K comparable, V any] struct {
	Key   K
	Value V
	Index map[K][]V
}

type Inner[T any] struct{ In T }

// Mid embeds a generic of its own package: In is two levels down for an embedder of Mid.
type Mid[T any] struct {
	Inner[T]
	MidTag string
}

type List[T any] []T

func (l List[T]) Len() int { return len(l) }

type Ints []int

func (l Ints) Len() int { return len(l) }
