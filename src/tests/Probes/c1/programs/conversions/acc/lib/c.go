package lib

import "fmt"

type Outer struct {
	inner
	N int
}

type hid struct{ Y struct{ Z int } }
type hid2 struct{ Y struct{ Z int } }

// an exported function names an unexported type
func Hid(n int) hid       { var h hid; h.Y.Z = n; return h }
func (h hid) Val() int    { return h.Y.Z }
func (h *hid) Ptr() *hid2 { return &hid2{h.Y} }

type Gen[T any] struct{ g gin[T] }
type gin[T any] struct {
	Row  struct{ K int }
	Rows []struct{ V T }
}
type gin2[T any] struct {
	Row  struct{ K int }
	Rows []struct{ V T }
}

func (g *Gen[T]) Add(v T) int {
	g.g.Rows = append(g.g.Rows, struct{ V T }{v})
	x := gin2[T]{Row: g.g.Row}
	return len(g.g.Rows) + x.Row.K
}

func NewOuter() Outer {
	var o Outer
	o.Pro.X1 = 4
	o.ProI = impl(5)
	c := c1{o.Pro}
	o.N = c.Pro.X1
	return o
}

func Run() {
	a := a1{I: impl(1), J: map[string]struct{ D [2]int }{"j": {[2]int{1, 2}}}, T: impl(2)}
	a.F.A, a.L.H.N = 3, 4
	a.G = append(a.G, struct{ C int }{5})
	a.K = func(x struct{ E int }) struct{ E2 int } { return struct{ E2 int }{x.E * 2} }
	a.P = &struct{ Q int }{6}
	a.R = make(chan struct{ S int }, 1)
	a.R <- struct{ S int }{7}
	b := b1{a.F, a.G, a.I, a.J, a.K, a.L, a.P, a.R, a.T}
	b.F.B, b.P.Q = 8, 9
	fmt.Println(a.F, b.F, b.G, b.I.M1(), b.J, b.K(struct{ E int }{3}), b.L, *a.P, <-b.R, b.T.M2())
	v1.W = 10
	w := b2{v1}
	w.V.W++
	fmt.Println(v1, w, any(v1) == any(struct{ W int }{10}))
	fmt.Printf("%T %T\n", a.F, b.J)
}
