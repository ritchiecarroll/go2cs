package lib

import "io"

// Backend's methods take and return structs and interfaces without a name.
type Backend interface {
	Name() string
	Each(f func(struct {
		W io.Writer
		F func(io.Writer) error
	}) int) int
	Rows(n int) (r []struct{ N int }, m map[string]*struct{ K int })
	Add(k struct{ K int }, more ...struct{ K int }) int
	Grow(x interface{ Len() int }) (y interface {
		Len() int
		Cap() int
	})
	Nest(x interface {
		In(y interface{ Len() int }) interface{ Len() int }
	}) int
}

type Impl struct{ N string }

func (i *Impl) Name() string { return i.N }
func (i *Impl) Each(f func(struct {
	W io.Writer
	F func(io.Writer) error
}) int) int {
	return f(struct {
		W io.Writer
		F func(io.Writer) error
	}{nil, func(w io.Writer) error { _, err := io.WriteString(w, "from "+i.N+"\n"); return err }})
}
func (i *Impl) Rows(n int) (r []struct{ N int }, m map[string]*struct{ K int }) {
	return []struct{ N int }{{n}, {n + 1}}, map[string]*struct{ K int }{"k": {n}}
}
func (i *Impl) Add(k struct{ K int }, more ...struct{ K int }) int {
	for _, m := range more {
		k.K += m.K
	}
	return k.K
}
func (i *Impl) Grow(x interface{ Len() int }) (y interface {
	Len() int
	Cap() int
}) {
	return make(List, x.Len(), 2*x.Len())
}
func (i *Impl) Nest(x interface {
	In(y interface{ Len() int }) interface{ Len() int }
}) int {
	return x.In(List{1, 2, 3}).Len()
}

// Pair is generic, and a struct or an interface without a name is its argument.
type Pair[A, B any] struct {
	A A
	B B
}

func (p Pair[A, B]) First() A { return p.A }

type Table struct {
	P *Pair[struct{ X int }, map[string]struct{ X int }]
}

func NewTable() Table {
	return Table{&Pair[struct{ X int }, map[string]struct{ X int }]{struct{ X int }{3}, map[string]struct{ X int }{"k": {4}}}}
}
func Pairs() []Pair[struct{ X int }, interface{ Len() int }] {
	return []Pair[struct{ X int }, interface{ Len() int }]{{struct{ X int }{1}, List{1, 2}}}
}
func Take(p Pair[struct{ X int }, int]) int { return p.A.X + p.B }

type List []int

func (l List) Len() int                                           { return len(l) }
func (l List) Cap() int                                           { return cap(l) }
func (l List) In(y interface{ Len() int }) interface{ Len() int } { return y }

// Walker's method takes a function of an interface without a name.
type Walker interface {
	Walk(fn func(interface{ Close() error }) error) error
}

func Walk(w Walker) error {
	return w.Walk(func(c interface{ Close() error }) error { return c.Close() })
}
