package lib

type narrow interface{ Size() int }

type Both interface {
	Label() string
	Size() int
}

// An unexported type under an unexported constraint, answered by an exported function.
type pile[S narrow] struct{ S []S }

func (p *pile[S]) Total() (n int) {
	for _, x := range p.S {
		n += x.Size()
	}
	return n
}

func Pile[S Both](s ...S) *pile[S] { return &pile[S]{s} }

// The same, its constraint written in place.
type stack[S interface{ Size() int }] struct{ s []S }

func (p *stack[S]) Total() (n int) {
	for _, x := range p.s {
		n += x.Size()
	}
	return n
}

func Stack[S Both](s ...S) *stack[S] { return &stack[S]{s} }

// Used in a body alone.
type heap[S interface{ Label() string }] struct{ s []S }

func (p heap[S]) all() (r string) {
	for _, x := range p.s {
		r += x.Label()
	}
	return r
}

func Heap[S Both](s ...S) (string, any) {
	h := heap[S]{s}
	return h.all(), h
}

func IsHeap[S Both](x any) bool { _, ok := x.(heap[S]); return ok }

// An exported type holding an unexported one.
type Yard[S Both] struct{ p pile[S] }

func NewYard[S Both](s ...S) Yard[S] { return Yard[S]{pile[S]{s}} }

func (y Yard[S]) Total() int { return y.p.Total() }
