package lib

type Node struct{ V int }

type Cmp interface{ comparable }

type PT[T any] interface {
	*T
	comparable
}

func Inc[T interface {
	*int
	any
}](p T) {
	*p += 1
}

func Read[T interface {
	~*Node
	comparable
}](p T) int {
	return (*Node)(p).V
}

func Set[T any, P PT[T]](p P, v T) { *p = v }

type Hold[P interface {
	*Node
	Cmp
}] struct{ P P }

func (h Hold[P]) Read() int { return (*h.P).V }

type HoldApx[P interface {
	~*Node
	Cmp
}] struct{ P P }

func (h HoldApx[P]) Read() int { return (*Node)(h.P).V }
