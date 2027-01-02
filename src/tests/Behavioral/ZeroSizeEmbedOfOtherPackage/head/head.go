// Package head has structs with empty structs at their head, in their middle and at their end.
package head

type noCopy struct{}
type other struct{}
type both struct {
	noCopy
	a other
	b other
}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

type Empty struct{}

func (Empty) Name() string { return "empty" }

// Head begins with an embedded empty struct, as a struct that must not be copied does.
type Head struct {
	noCopy
	N int
}
type Small struct {
	noCopy
	B byte
	C int16
}
type Flag struct {
	noCopy
	OK bool
}
type Float struct {
	noCopy
	F float64
}
type Two struct {
	noCopy
	other
	N int
	M int
}
type Middle struct {
	A byte
	noCopy
	B byte
	other
	C byte
}
type Nested struct {
	both
	N int
}
type Deep struct {
	Head
	K int
}
type Last struct {
	N int
	noCopy
}
type Exported struct {
	Empty
	N int
}
type Named struct {
	E Empty
	N int
	F Empty
	M int
}
type Mixed struct {
	noCopy
	N int
	m int
}
type Array struct {
	noCopy
	A [2]int
}
type Text struct {
	noCopy
	S string
	N int
}
type Generic[T any] struct {
	noCopy
	V T
	N int
}
type Zeros struct {
	z [0]int
	noCopy
	N int
}

func NewHead(n int) Head             { return Head{N: n} }
func NewFull(n int) Head             { return Head{noCopy{}, n} }
func NewMixed(n, m int) Mixed        { return Mixed{N: n, m: m} }
func (m Mixed) Sum() int             { return m.N + m.m }
func (h *Head) Inc()                 { h.noCopy = noCopy{}; h.Lock(); h.N++ }
func NewNamed(n int) Named           { return Named{N: n, M: n + 1} }
func NewNamed2(n int) Named          { return Named{Empty{}, n, Empty{}, n + 1} }
func NewMiddle(a, b, c byte) Middle  { return Middle{A: a, B: b, C: c} }
func NewMiddle2(a, b, c byte) Middle { return Middle{a, noCopy{}, b, other{}, c} }

// Mark is an empty struct whose method has a pointer receiver, as noCopy's Lock.
type Mark struct{}

func (*Mark) Set() string { return "set" }

type Marked struct {
	Mark
	N int
}

// OverMarked is defined over a struct that begins with an empty one.
type OverMarked Marked
