package lib

import "fmt"

type counter struct {
	N int
	A [3]int
	M map[string]int
}

func (c counter) Read() string   { return fmt.Sprint(c.N, c.A, len(c.M)) }
func (c *counter) Inc(d int) int { c.N += d; c.A[1] += d; return c.N }

// two hidden pointers, one over the other
type mid struct{ *counter }
type Two struct{ *mid }

func NewTwo(n int) Two        { return Two{&mid{&counter{N: n, M: map[string]int{}}}} }
func (t Two) SwapLow(n int)   { t.mid.counter = &counter{N: n} }
func (t *Two) SwapHigh(n int) { t.mid = &mid{&counter{N: n}} }

// a value below a pointer below a value
type low struct{ counter }
type wrap struct{ *low }
type Mixed struct{ wrap }

func NewMixed(n int) Mixed  { return Mixed{wrap{&low{counter{N: n}}}} }
func (m *Mixed) Swap(n int) { m.wrap.low = &low{counter{N: n}} }

// an interface below a hidden pointer
type Namer interface{ Name(p string) string }
type nm struct{ s string }

func (n nm) Name(p string) string { return p + n.s }

type holder struct{ Namer }
type hidden interface{ Hid() string }
type hid struct{ s string }

func (h *hid) Hid() string { return h.s }

type holder2 struct{ hidden }
type Named struct {
	*holder
	*holder2
}

func NewNamed(s string) Named { return Named{&holder{nm{s}}, &holder2{&hid{s}}} }
func (n Named) Set(s string)  { n.holder.Namer = nm{s}; n.holder2.hidden = &hid{s} }

// generic
type cell[T any] struct{ v T }

func (c cell[T]) Get() T   { return c.v }
func (c *cell[T]) Put(v T) { c.v = v }

type Box[T any] struct{ *cell[T] }

func NewBox[T any](v T) *Box[T] { return &Box[T]{&cell[T]{v}} }
func (b *Box[T]) Swap(v T)      { b.cell = &cell[T]{v} }
