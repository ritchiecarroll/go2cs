package lib

type Ia interface{ A() int }

type Ib interface{ B() int }

type Ic interface{ C() string }

type j0 interface {
	Ic
	E() []int
	A() int
}

type J1 interface{ B() int }

type J2 interface {
	J1
	D(int) int
}

type j3 interface{ A() int }

type j4 interface {
	C() string
	B() int
}

type J5 interface{ B() int }

type j6 interface {
	j3
	Ic
}

type G0[S Ia] struct {
	V S
	L []S
}

func (x G0[S]) Sum() int {
	t := x.V.A()
	for _, w := range x.L {
		t += w.A()
	}
	return t
}

func (x *G0[S]) Any() any { return *x }

type G1[S J1] struct {
	V S
	L []S
}

func (x *G1[S]) Sum() int {
	t := x.V.B()
	for _, w := range x.L {
		t += w.B()
	}
	return t
}

func (x *G1[S]) Any() any { return *x }

type G2[S j0] struct {
	V S
	L []S
	N G0[S]
}

func (x *G2[S]) Sum() int {
	t := x.V.A() + len(x.V.C()) + len(x.V.E())
	for _, w := range x.L {
		t += w.A() + len(w.C()) + len(w.E())
	}
	return t
}

func (x *G2[S]) ToG0() *G0[S] { return &G0[S]{V: x.V, L: append([]S(nil), x.V)} }

type G3[S J5] struct {
	V S
	L []S
	Q func() *G1[S]
}

func (x *G3[S]) Sum() int {
	t := x.V.B()
	for _, w := range x.L {
		t += w.B()
	}
	return t
}

func (x *G3[S]) ToG1() *G1[S] { return &G1[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G3[S]) Any() any { return *x }

type g4[S Ia] struct {
	V S
	L []S
	N *G0[S]
}

func (x *g4[S]) Sum() int {
	t := x.V.A()
	for _, w := range x.L {
		t += w.A()
	}
	return t
}

func (x *g4[S]) ToG0() *G0[S] { return &G0[S]{V: x.V, L: append([]S(nil), x.V)} }

type G5[S Ic] struct {
	V S
	L []S
}

func (x *G5[S]) Sum() int {
	t := len(x.V.C())
	for _, w := range x.L {
		t += len(w.C())
	}
	return t
}

type G6[S interface{ A() int }] struct {
	V S
	L []S
	Q func() *g4[S]
}

func (x G6[S]) Sum() int {
	t := x.V.A()
	for _, w := range x.L {
		t += w.A()
	}
	return t
}

func (x *G6[S]) Tog4() *g4[S] { return &g4[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G6[S]) Any() any { return *x }

type G7[S Ib] struct {
	V S
	L []S
	N G3[S]
}

func (x G7[S]) Sum() int {
	t := x.V.B()
	for _, w := range x.L {
		t += w.B()
	}
	return t
}

func (x *G7[S]) ToG1() *G1[S] { return &G1[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G7[S]) ToG3() *G3[S] { return &G3[S]{V: x.V, L: append([]S(nil), x.V)} }

type G8[S J2] struct {
	V S
	L []S
	K map[string]*G1[S]
}

func (x *G8[S]) Sum() int {
	t := x.V.B() + x.V.D(2)
	for _, w := range x.L {
		t += w.B() + w.D(2)
	}
	return t
}

func (x *G8[S]) Any() any { return *x }

type G9[S j6] struct {
	V S
	L []S
	K map[string]*g4[S]
}

func (x *G9[S]) Sum() int {
	t := x.V.A() + len(x.V.C())
	for _, w := range x.L {
		t += w.A() + len(w.C())
	}
	return t
}

func (x *G9[S]) Tog4() *g4[S] { return &g4[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G9[S]) Any() any { return *x }

type g10[S Ia] struct {
	V S
	L []S
	N G0[S]
}

func (x g10[S]) Sum() int {
	t := x.V.A()
	for _, w := range x.L {
		t += w.A()
	}
	return t
}

type G11[S j0] struct {
	V S
	L []S
	N *G2[S]
}

func (x *G11[S]) Sum() int {
	t := x.V.A() + len(x.V.C()) + len(x.V.E())
	for _, w := range x.L {
		t += w.A() + len(w.C()) + len(w.E())
	}
	return t
}

func (x *G11[S]) ToG6() *G6[S] { return &G6[S]{V: x.V, L: append([]S(nil), x.V)} }

type G12[S j4] struct {
	V S
	L []S
	Q func() *G5[S]
}

func (x *G12[S]) Sum() int {
	t := x.V.B() + len(x.V.C())
	for _, w := range x.L {
		t += w.B() + len(w.C())
	}
	return t
}

func (x *G12[S]) Any() any { return *x }

type g13[S j4] struct {
	V S
	L []S
}

func (x *g13[S]) Sum() int {
	t := x.V.B() + len(x.V.C())
	for _, w := range x.L {
		t += w.B() + len(w.C())
	}
	return t
}

func F0[S j4](v S) func() *G12[S] {
	if _, ok := any(&G12[S]{V: v, L: []S{v}}).(*G12[S]); !ok {
		panic("inside F0")
	}
	return func() *G12[S] { return &G12[S]{V: v, L: []S{v}} }
}

func F1[S J5](v S) *G7[S] { return &G7[S]{V: v, L: []S{v}} }

func F2[S J5](v S) []G7[S] {
	if _, ok := any(&G7[S]{V: v, L: []S{v}}).(*G7[S]); !ok {
		panic("inside F2")
	}
	return []G7[S]{G7[S]{V: v, L: []S{v}}}
}

func F3[S J2](v S) G7[S] { return *(F1(v)) }

func F4[S J2](v S) []G7[S] { return []G7[S]{*(F1(v))} }

func F5[S J5](v S) any { return F1(v) }

func F6[S j3](v S) func() *G6[S] { return func() *G6[S] { return &G6[S]{V: v, L: []S{v}} } }

func F7[S j4](v S) map[string]*G3[S] { return map[string]*G3[S]{"k": &G3[S]{V: v, L: []S{v}}} }

func F8[S j3](v S) *G6[S] { return &G6[S]{V: v, L: []S{v}} }

func F9[S j0](v S) any { return &g4[S]{V: v, L: []S{v}} }

func F10[S j4](v S) []g13[S] { return []g13[S]{g13[S]{V: v, L: []S{v}}} }

func F11[S Ia](v S) g4[S] { return g4[S]{V: v, L: []S{v}} }

func F12[S j6](v S) g10[S] {
	if _, ok := any(&g10[S]{V: v, L: []S{v}}).(*g10[S]); !ok {
		panic("inside F12")
	}
	return g10[S]{V: v, L: []S{v}}
}

func F13[S Ic](v S) chan *G5[S] { c := make(chan *G5[S], 1); c <- &G5[S]{V: v, L: []S{v}}; return c }

func F14[S Ic](v S) G5[S] {
	if _, ok := any(&G5[S]{V: v, L: []S{v}}).(*G5[S]); !ok {
		panic("inside F14")
	}
	return G5[S]{V: v, L: []S{v}}
}

func F15[S Ic](v S) map[string]*G5[S] { return map[string]*G5[S]{"k": &G5[S]{V: v, L: []S{v}}} }

func F16[S j0](v S) func() *G11[S] { return func() *G11[S] { return &G11[S]{V: v, L: []S{v}} } }

func F17[S j6](v S) map[string]*G0[S] {
	if _, ok := any(&G0[S]{V: v, L: []S{v}}).(*G0[S]); !ok {
		panic("inside F17")
	}
	return map[string]*G0[S]{"k": &G0[S]{V: v, L: []S{v}}}
}

func F18[S J5](v S) func() *G1[S] { return func() *G1[S] { return &G1[S]{V: v, L: []S{v}} } }

func F19[S J2](v S) *G8[S] { return &G8[S]{V: v, L: []S{v}} }

func F20[S j4](v S) *G5[S] { return &G5[S]{V: v, L: []S{v}} }

func F21[S J2](v S) []G1[S] { return []G1[S]{G1[S]{V: v, L: []S{v}}} }

func F22[S J5](v S) []G7[S] { return []G7[S]{G7[S]{V: v, L: []S{v}}} }

func F23[S j0](v S) func() *g10[S] { return func() *g10[S] { return &g10[S]{V: v, L: []S{v}} } }

func F24[S Ic](v S) chan *G5[S] { c := make(chan *G5[S], 1); c <- &G5[S]{V: v, L: []S{v}}; return c }

func F25[S Ic](v S) func() *G5[S] { return func() *G5[S] { return &G5[S]{V: v, L: []S{v}} } }

func F26[S Ia](v S) *g10[S] { return &g10[S]{V: v, L: []S{v}} }

func F27[S j6](v S) G9[S] { return G9[S]{V: v, L: []S{v}} }

func F28[S j6](v S) any { return F8(v) }

func F29[S j3](v S) any { return &g10[S]{V: v, L: []S{v}} }

func F30[S j6](v S) []G9[S] { return []G9[S]{G9[S]{V: v, L: []S{v}}} }

func F31[S J2](v S) []G8[S] { return []G8[S]{*(F19(v))} }

func F32[S J2](v S) []G8[S] {
	if _, ok := any(F19(v)).(*G8[S]); !ok {
		panic("inside F32")
	}
	return []G8[S]{*(F19(v))}
}

func F33[S j6](v S) map[string]*G6[S] { return map[string]*G6[S]{"k": F8(v)} }

func F34[S Ia](v S) []g10[S] { return []g10[S]{*(F26(v))} }

func F35[S J1](v S) []G3[S] { return []G3[S]{G3[S]{V: v, L: []S{v}}} }

func F36[S J2](v S) chan *G7[S] { c := make(chan *G7[S], 1); c <- &G7[S]{V: v, L: []S{v}}; return c }

func F37[S j6](v S) *g10[S] { return F26(v) }

func F38[S j4](v S) func() *g13[S] { return func() *g13[S] { return &g13[S]{V: v, L: []S{v}} } }

func F39[S j4](v S) chan *G1[S] { c := make(chan *G1[S], 1); c <- &G1[S]{V: v, L: []S{v}}; return c }

func F40[S j6](v S) *g4[S] {
	if _, ok := any(&g4[S]{V: v, L: []S{v}}).(*g4[S]); !ok {
		panic("inside F40")
	}
	return &g4[S]{V: v, L: []S{v}}
}

func F41[S j4](v S) *G7[S] { return &G7[S]{V: v, L: []S{v}} }

func F42[S Ia](v S) any { return F26(v) }

func F43[S j0](v S) any { return &G11[S]{V: v, L: []S{v}} }

func F44[S J1](v S) chan *G3[S] { c := make(chan *G3[S], 1); c <- &G3[S]{V: v, L: []S{v}}; return c }

func F45[S Ib](v S) *G3[S] { return &G3[S]{V: v, L: []S{v}} }

func F46[S j0](v S) chan *G6[S] {
	if _, ok := any(&G6[S]{V: v, L: []S{v}}).(*G6[S]); !ok {
		panic("inside F46")
	}
	c := make(chan *G6[S], 1)
	c <- &G6[S]{V: v, L: []S{v}}
	return c
}

func F47[S j3](v S) func() *g10[S] { return func() *g10[S] { return F26(v) } }

func F48[S Ia](v S) map[string]*G0[S] {
	if _, ok := any(&G0[S]{V: v, L: []S{v}}).(*G0[S]); !ok {
		panic("inside F48")
	}
	return map[string]*G0[S]{"k": &G0[S]{V: v, L: []S{v}}}
}

func F49[S Ib](v S) *G1[S] { return &G1[S]{V: v, L: []S{v}} }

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
