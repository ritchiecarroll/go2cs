// Package lib has structs whose fields another package cannot see.
package lib

type Sealed struct {
	seed [4]byte
	n    int
}

func NewSealed(b byte) Sealed          { return Sealed{[4]byte{b, b + 1, b + 2, b + 3}, int(b)} }
func (s *Sealed) Fill(b byte)          { s.seed = [4]byte{b, b, b, b}; s.n++ }
func (s *Sealed) Poke(i int, b byte)   { s.seed[i] = b }
func (s *Sealed) Equal(o *Sealed) bool { return *s == *o }
func (s Sealed) Seed() [4]byte         { return s.seed }
func (s Sealed) Sum() (t int) {
	for _, b := range s.seed {
		t += int(b)
	}
	return t*10 + s.n
}

type Mixed struct {
	Pub  [2]int
	priv [2]int
}

func NewMixed(a int) Mixed   { return Mixed{[2]int{a, a + 1}, [2]int{a * 10, a*10 + 1}} }
func (m *Mixed) Bump()       { m.priv[0]++; m.Pub[1]++ }
func (m Mixed) Priv() [2]int { return m.priv }

type Plain struct {
	n int
	s string
}

func NewPlain(n int) Plain   { return Plain{n, "p"} }
func (p *Plain) Inc()        { p.n++; p.s += "+" }
func (p Plain) Text() string { return p.s }
func (p Plain) N() int       { return p.n }

type inner struct {
	a [3]int8
	b bool
}

type Nested struct {
	in  inner
	tag string
}

func NewNested(v int8) Nested       { return Nested{inner{[3]int8{v, v, v}, true}, "n"} }
func (n *Nested) Set(i int, v int8) { n.in.a[i] = v }
func (n Nested) Get() [3]int8       { return n.in.a }

type Gen[T any] struct {
	a [2]T
	n int
}

func NewGen[T any](x, y T) Gen[T] { return Gen[T]{[2]T{x, y}, 1} }
func (g *Gen[T]) Put(i int, v T)  { g.a[i] = v; g.n++ }
func (g Gen[T]) All() [2]T        { return g.a }
func (g Gen[T]) Count() int       { return g.n }

type Arr [3]uint16

type OfArr struct {
	a Arr
	u [16]byte
}

func NewOfArr(v uint16) OfArr           { return OfArr{Arr{v, v, v}, [16]byte{byte(v)}} }
func (o *OfArr) Set(v uint16)           { o.a[1] = v; o.u[15] = byte(v) }
func (o OfArr) Show() (Arr, byte, byte) { return o.a, o.u[0], o.u[15] }
