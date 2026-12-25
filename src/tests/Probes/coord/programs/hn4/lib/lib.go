package lib

type Ia interface{ A() int }

type Ib interface{ B() int }

type Ic interface{ C() string }

type J0 interface {
	D(int) int
	B() int
}

type J1 interface{ D(int) int }

type j2 interface {
	Ia
	E() []int
}

type j3 interface {
	Ic
	A() int
}

type J4 interface{ C() string }

type J5 interface{ C() string }

type G0[S J1] struct {
	V S
	L []S
}

func (x G0[S]) Sum() int {
	t := x.V.D(2)
	for _, w := range x.L {
		t += w.D(2)
	}
	return t
}

func (x *G0[S]) Any() any { return *x }

type G1[S J4] struct {
	V S
	L []S
}

func (x *G1[S]) Sum() int {
	t := len(x.V.C())
	for _, w := range x.L {
		t += len(w.C())
	}
	return t
}

func (x *G1[S]) Any() any { return *x }

type g2[S j3] struct {
	V S
	L []S
	K map[string]*G1[S]
}

func (x g2[S]) Sum() int {
	t := x.V.A() + len(x.V.C())
	for _, w := range x.L {
		t += w.A() + len(w.C())
	}
	return t
}

func (x *g2[S]) ToG1() *G1[S] { return &G1[S]{V: x.V, L: append([]S(nil), x.V)} }

type G3[S interface{ C() string }] struct {
	V S
	L []S
	N *G1[S]
}

func (x *G3[S]) Sum() int {
	t := len(x.V.C())
	for _, w := range x.L {
		t += len(w.C())
	}
	return t
}

func (x *G3[S]) ToG1() *G1[S] { return &G1[S]{V: x.V, L: append([]S(nil), x.V)} }

type g4[S Ic] struct {
	V S
	L []S
	N G3[S]
}

func (x *g4[S]) Sum() int {
	t := len(x.V.C())
	for _, w := range x.L {
		t += len(w.C())
	}
	return t
}

type G5[S J4] struct {
	V S
	L []S
	N *G3[S]
}

func (x G5[S]) Sum() int {
	t := len(x.V.C())
	for _, w := range x.L {
		t += len(w.C())
	}
	return t
}

func (x *G5[S]) Tog4() *g4[S] { return &g4[S]{V: x.V, L: append([]S(nil), x.V)} }

type G6[S J0] struct {
	V S
	L []S
}

func (x *G6[S]) Sum() int {
	t := x.V.B() + x.V.D(2)
	for _, w := range x.L {
		t += w.B() + w.D(2)
	}
	return t
}

func (x *G6[S]) ToG0() *G0[S] { return &G0[S]{V: x.V, L: append([]S(nil), x.V)} }

type G7[S interface{ D(int) int }] struct {
	V S
	L []S
}

func (x *G7[S]) Sum() int {
	t := x.V.D(2)
	for _, w := range x.L {
		t += w.D(2)
	}
	return t
}

type g8[S J5] struct {
	V S
	L []S
}

func (x *g8[S]) Sum() int {
	t := len(x.V.C())
	for _, w := range x.L {
		t += len(w.C())
	}
	return t
}

func (x *g8[S]) ToG3() *G3[S] { return &G3[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *g8[S]) ToG5() *G5[S] { return &G5[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *g8[S]) Any() any { return *x }

type G9[S J1] struct {
	V S
	L []S
}

func (x *G9[S]) Sum() int {
	t := x.V.D(2)
	for _, w := range x.L {
		t += w.D(2)
	}
	return t
}

type G10[S J4] struct {
	V S
	L []S
	N *g4[S]
}

func (x *G10[S]) Sum() int {
	t := len(x.V.C())
	for _, w := range x.L {
		t += len(w.C())
	}
	return t
}

func (x *G10[S]) Any() any { return *x }

type G11[S Ia] struct {
	V S
	L []S
}

func (x G11[S]) Sum() int {
	t := x.V.A()
	for _, w := range x.L {
		t += w.A()
	}
	return t
}

type G12[S j3] struct {
	V S
	L []S
	N *G1[S]
}

func (x *G12[S]) Sum() int {
	t := x.V.A() + len(x.V.C())
	for _, w := range x.L {
		t += w.A() + len(w.C())
	}
	return t
}

func (x *G12[S]) Tog4() *g4[S] { return &g4[S]{V: x.V, L: append([]S(nil), x.V)} }

type G13[S J0] struct {
	V S
	L []S
	Q func() *G6[S]
}

func (x G13[S]) Sum() int {
	t := x.V.B() + x.V.D(2)
	for _, w := range x.L {
		t += w.B() + w.D(2)
	}
	return t
}

func (x *G13[S]) ToG6() *G6[S] { return &G6[S]{V: x.V, L: append([]S(nil), x.V)} }

func F0[S Ia](v S) []G11[S] {
	if _, ok := any(&G11[S]{V: v, L: []S{v}}).(*G11[S]); !ok {
		panic("inside F0")
	}
	return []G11[S]{G11[S]{V: v, L: []S{v}}}
}

func F1[S j3](v S) map[string]*g4[S] { return map[string]*g4[S]{"k": &g4[S]{V: v, L: []S{v}}} }

func F2[S J1](v S) func() *G0[S] {
	if _, ok := any(&G0[S]{V: v, L: []S{v}}).(*G0[S]); !ok {
		panic("inside F2")
	}
	return func() *G0[S] { return &G0[S]{V: v, L: []S{v}} }
}

func F3[S J4](v S) *g8[S] { return &g8[S]{V: v, L: []S{v}} }

func F4[S J5](v S) *G10[S] { return &G10[S]{V: v, L: []S{v}} }

func F6[S J5](v S) G3[S] { return G3[S]{V: v, L: []S{v}} }

func F7[S j2](v S) any { return &G11[S]{V: v, L: []S{v}} }

func F8[S J1](v S) any { return &G7[S]{V: v, L: []S{v}} }

func F10[S J1](v S) map[string]*G9[S] {
	if _, ok := any(&G9[S]{V: v, L: []S{v}}).(*G9[S]); !ok {
		panic("inside F10")
	}
	return map[string]*G9[S]{"k": &G9[S]{V: v, L: []S{v}}}
}

func F11[S Ic](v S) *g4[S] { return &g4[S]{V: v, L: []S{v}} }

func F12[S j2](v S) any { return &G11[S]{V: v, L: []S{v}} }

func F13[S J0](v S) map[string]*G0[S] { return map[string]*G0[S]{"k": &G0[S]{V: v, L: []S{v}}} }

func F14[S Ia](v S) *G11[S] { return &G11[S]{V: v, L: []S{v}} }

func F15[S J5](v S) *G3[S] { return &G3[S]{V: v, L: []S{v}} }

func F16[S J0](v S) func() *G6[S] { return func() *G6[S] { return &G6[S]{V: v, L: []S{v}} } }

func F17[S j3](v S) chan *G11[S] { c := make(chan *G11[S], 1); c <- F14(v); return c }

func F19[S j2](v S) G11[S] { return *(F14(v)) }

func F20[S j3](v S) []G1[S] { return []G1[S]{G1[S]{V: v, L: []S{v}}} }

func F23[S j3](v S) any { return F14(v) }

func F24[S j2](v S) *G11[S] { return F14(v) }

func F25[S J5](v S) chan *G5[S] {
	if _, ok := any(&G5[S]{V: v, L: []S{v}}).(*G5[S]); !ok {
		panic("inside F25")
	}
	c := make(chan *G5[S], 1)
	c <- &G5[S]{V: v, L: []S{v}}
	return c
}

func F26[S J0](v S) chan *G7[S] { c := make(chan *G7[S], 1); c <- &G7[S]{V: v, L: []S{v}}; return c }

func F27[S j3](v S) func() *G3[S] {
	if _, ok := any(&G3[S]{V: v, L: []S{v}}).(*G3[S]); !ok {
		panic("inside F27")
	}
	return func() *G3[S] { return &G3[S]{V: v, L: []S{v}} }
}

func F28[S Ic](v S) chan *g4[S] {
	if _, ok := any(&g4[S]{V: v, L: []S{v}}).(*g4[S]); !ok {
		panic("inside F28")
	}
	c := make(chan *g4[S], 1)
	c <- &g4[S]{V: v, L: []S{v}}
	return c
}

func F29[S Ia](v S) *G11[S] {
	if _, ok := any(&G11[S]{V: v, L: []S{v}}).(*G11[S]); !ok {
		panic("inside F29")
	}
	return &G11[S]{V: v, L: []S{v}}
}

func F31[S j2](v S) *G11[S] { return F24(v) }

func F32[S J4](v S) G3[S] { return G3[S]{V: v, L: []S{v}} }

func F33[S Ia](v S) chan *G11[S] { c := make(chan *G11[S], 1); c <- &G11[S]{V: v, L: []S{v}}; return c }

func F34[S j3](v S) chan *G11[S] { c := make(chan *G11[S], 1); c <- F29(v); return c }

func F35[S J4](v S) func() *G10[S] { return func() *G10[S] { return F4(v) } }

func F36[S Ic](v S) func() *g4[S] { return func() *g4[S] { return F11(v) } }

func F39[S J5](v S) G10[S] { return *(F4(v)) }

func F40[S J1](v S) *G0[S] { return &G0[S]{V: v, L: []S{v}} }

func F42[S J4](v S) G1[S] {
	if _, ok := any(&G1[S]{V: v, L: []S{v}}).(*G1[S]); !ok {
		panic("inside F42")
	}
	return G1[S]{V: v, L: []S{v}}
}

func F43[S j2](v S) *G11[S] { return F31(v) }

func F44[S J0](v S) []G13[S] { return []G13[S]{G13[S]{V: v, L: []S{v}}} }

func F45[S J5](v S) map[string]*g8[S] { return map[string]*g8[S]{"k": &g8[S]{V: v, L: []S{v}}} }

func F46[S J1](v S) map[string]*G7[S] { return map[string]*G7[S]{"k": &G7[S]{V: v, L: []S{v}}} }

func F47[S j3](v S) chan *G12[S] { c := make(chan *G12[S], 1); c <- &G12[S]{V: v, L: []S{v}}; return c }

func F48[S J5](v S) any { return &g8[S]{V: v, L: []S{v}} }

func F49[S j2](v S) *G11[S] { return F43(v) }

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
