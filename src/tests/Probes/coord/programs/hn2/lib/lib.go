package lib

type Ia interface{ A() int }

type Ib interface{ B() int }

type Ic interface{ C() string }

type J0 interface {
	B() int
	C() string
}

type J1 interface {
	Ib
	Ic
	E() []int
}

type j2 interface {
	D(int) int
	C() string
}

type j3 interface {
	J1
	A() int
}

type J4 interface {
	J0
	D(int) int
}

type g0[S j2] struct {
	V S
	L []S
}

func (x g0[S]) Sum() int {
	t := len(x.V.C()) + x.V.D(2)
	for _, w := range x.L {
		t += len(w.C()) + w.D(2)
	}
	return t
}

func (x *g0[S]) Any() any { return *x }

type G1[S Ic] struct {
	V S
	L []S
}

func (x G1[S]) Sum() int {
	t := len(x.V.C())
	for _, w := range x.L {
		t += len(w.C())
	}
	return t
}

type g2[S Ic] struct {
	V S
	L []S
	K map[string]*G1[S]
}

func (x *g2[S]) Sum() int {
	t := len(x.V.C())
	for _, w := range x.L {
		t += len(w.C())
	}
	return t
}

func (x *g2[S]) ToG1() *G1[S] { return &G1[S]{V: x.V, L: append([]S(nil), x.V)} }

type G3[S j2] struct {
	V S
	L []S
	N g2[S]
}

func (x G3[S]) Sum() int {
	t := len(x.V.C()) + x.V.D(2)
	for _, w := range x.L {
		t += len(w.C()) + w.D(2)
	}
	return t
}

func (x *G3[S]) Tog2() *g2[S] { return &g2[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G3[S]) ToG1() *G1[S] { return &G1[S]{V: x.V, L: append([]S(nil), x.V)} }

type g4[S j3] struct {
	V S
	L []S
	Q func() *g2[S]
}

func (x g4[S]) Sum() int {
	t := x.V.A() + x.V.B() + len(x.V.C()) + len(x.V.E())
	for _, w := range x.L {
		t += w.A() + w.B() + len(w.C()) + len(w.E())
	}
	return t
}

func (x *g4[S]) ToG1() *G1[S] { return &G1[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *g4[S]) Tog2() *g2[S] { return &g2[S]{V: x.V, L: append([]S(nil), x.V)} }

type G5[S j3] struct {
	V S
	L []S
}

func (x G5[S]) Sum() int {
	t := x.V.A() + x.V.B() + len(x.V.C()) + len(x.V.E())
	for _, w := range x.L {
		t += w.A() + w.B() + len(w.C()) + len(w.E())
	}
	return t
}

func (x *G5[S]) Tog4() *g4[S] { return &g4[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G5[S]) Tog2() *g2[S] { return &g2[S]{V: x.V, L: append([]S(nil), x.V)} }

type G6[S J0] struct {
	V S
	L []S
	K map[string]*G1[S]
}

func (x G6[S]) Sum() int {
	t := x.V.B() + len(x.V.C())
	for _, w := range x.L {
		t += w.B() + len(w.C())
	}
	return t
}

type G7[S Ib] struct {
	V S
	L []S
}

func (x *G7[S]) Sum() int {
	t := x.V.B()
	for _, w := range x.L {
		t += w.B()
	}
	return t
}

type G8[S Ib] struct {
	V S
	L []S
	N G7[S]
}

func (x G8[S]) Sum() int {
	t := x.V.B()
	for _, w := range x.L {
		t += w.B()
	}
	return t
}

type G9[S Ia] struct {
	V S
	L []S
}

func (x *G9[S]) Sum() int {
	t := x.V.A()
	for _, w := range x.L {
		t += w.A()
	}
	return t
}

func (x *G9[S]) Any() any { return *x }

func F0[S Ib](v S) *G7[S] { return &G7[S]{V: v, L: []S{v}} }

func F1[S Ia](v S) []G9[S] {
	if _, ok := any(&G9[S]{V: v, L: []S{v}}).(*G9[S]); !ok {
		panic("inside F1")
	}
	return []G9[S]{G9[S]{V: v, L: []S{v}}}
}

func F2[S Ic](v S) *G1[S] { return &G1[S]{V: v, L: []S{v}} }

func F3[S Ia](v S) G9[S] { return G9[S]{V: v, L: []S{v}} }

func F4[S Ia](v S) *G9[S] {
	if _, ok := any(&G9[S]{V: v, L: []S{v}}).(*G9[S]); !ok {
		panic("inside F4")
	}
	return &G9[S]{V: v, L: []S{v}}
}

func F5[S j3](v S) []G1[S] { return []G1[S]{*(F2(v))} }

func F6[S j2](v S) chan *G1[S] {
	if _, ok := any(&G1[S]{V: v, L: []S{v}}).(*G1[S]); !ok {
		panic("inside F6")
	}
	c := make(chan *G1[S], 1)
	c <- &G1[S]{V: v, L: []S{v}}
	return c
}

func F7[S J4](v S) *G8[S] {
	if _, ok := any(&G8[S]{V: v, L: []S{v}}).(*G8[S]); !ok {
		panic("inside F7")
	}
	return &G8[S]{V: v, L: []S{v}}
}

func F8[S Ic](v S) chan *g2[S] { c := make(chan *g2[S], 1); c <- &g2[S]{V: v, L: []S{v}}; return c }

func F9[S Ic](v S) []g2[S] {
	if _, ok := any(&g2[S]{V: v, L: []S{v}}).(*g2[S]); !ok {
		panic("inside F9")
	}
	return []g2[S]{g2[S]{V: v, L: []S{v}}}
}

func F10[S j2](v S) g0[S] { return g0[S]{V: v, L: []S{v}} }

func F11[S J1](v S) G1[S] { return *(F2(v)) }

func F12[S J0](v S) *G8[S] { return &G8[S]{V: v, L: []S{v}} }

func F13[S J0](v S) *G7[S] { return F0(v) }

func F14[S J4](v S) any {
	if _, ok := any(&g2[S]{V: v, L: []S{v}}).(*g2[S]); !ok {
		panic("inside F14")
	}
	return &g2[S]{V: v, L: []S{v}}
}

func F15[S Ia](v S) *G9[S] {
	if _, ok := any(F4(v)).(*G9[S]); !ok {
		panic("inside F15")
	}
	return F4(v)
}

func F16[S Ib](v S) *G7[S] { return F0(v) }

func F17[S Ib](v S) *G7[S] { return F16(v) }

func F18[S j2](v S) map[string]*G1[S] { return map[string]*G1[S]{"k": &G1[S]{V: v, L: []S{v}}} }

func F19[S Ia](v S) any { return &G9[S]{V: v, L: []S{v}} }

func F20[S Ib](v S) func() *G8[S] {
	if _, ok := any(&G8[S]{V: v, L: []S{v}}).(*G8[S]); !ok {
		panic("inside F20")
	}
	return func() *G8[S] { return &G8[S]{V: v, L: []S{v}} }
}

func F21[S Ib](v S) []G8[S] { return []G8[S]{G8[S]{V: v, L: []S{v}}} }

func F22[S J4](v S) *g2[S] { return &g2[S]{V: v, L: []S{v}} }

func F23[S j2](v S) *g0[S] { return &g0[S]{V: v, L: []S{v}} }

func F24[S Ia](v S) *G9[S] { return F15(v) }

func F25[S Ib](v S) []G7[S] { return []G7[S]{*(F16(v))} }

func F26[S Ib](v S) chan *G7[S] { c := make(chan *G7[S], 1); c <- F17(v); return c }

func F27[S j3](v S) func() *g4[S] { return func() *g4[S] { return &g4[S]{V: v, L: []S{v}} } }

func F28[S Ib](v S) *G8[S] {
	if _, ok := any(&G8[S]{V: v, L: []S{v}}).(*G8[S]); !ok {
		panic("inside F28")
	}
	return &G8[S]{V: v, L: []S{v}}
}

func F29[S J4](v S) any { return &G7[S]{V: v, L: []S{v}} }

type Val struct{ n int }

func (v Val) A() int      { return v.n }
func (v Val) B() int      { return v.n * 2 }
func (v Val) C() string   { return "ccc"[:v.n%3] }
func (v Val) D(a int) int { return v.n + a }
func (v Val) E() []int    { return make([]int, v.n%4) }

type Ptr struct{ n int }

func (v *Ptr) A() int      { return v.n * 3 }
func (v *Ptr) B() int      { return v.n * 5 }
func (v *Ptr) C() string   { return "pp"[:v.n%2] }
func (v *Ptr) D(a int) int { return v.n * a }
func (v *Ptr) E() []int    { return make([]int, v.n%5) }

func NewVal(n int) Val { return Val{n} }

func NewPtr(n int) *Ptr { return &Ptr{n} }
