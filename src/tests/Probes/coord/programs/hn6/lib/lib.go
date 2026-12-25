package lib

type Ia interface{ A() int }

type Ib interface{ B() int }

type Ic interface{ C() string }

type J0 interface {
	Ia
	B() int
}

type j1 interface {
	J0
	Ic
}

type J2 interface {
	J0
	D(int) int
}

type j3 interface {
	j1
	E() []int
}

type j4 interface{ j3 }

type g0[S Ib] struct {
	V S
	L []S
}

func (x *g0[S]) Sum() int {
	t := x.V.B()
	for _, w := range x.L {
		t += w.B()
	}
	return t
}

type G1[S j4] struct {
	V S
	L []S
}

func (x G1[S]) Sum() int {
	t := x.V.A() + x.V.B() + len(x.V.C()) + len(x.V.E())
	for _, w := range x.L {
		t += w.A() + w.B() + len(w.C()) + len(w.E())
	}
	return t
}

type g2[S J0] struct {
	V S
	L []S
}

func (x g2[S]) Sum() int {
	t := x.V.A() + x.V.B()
	for _, w := range x.L {
		t += w.A() + w.B()
	}
	return t
}

type G3[S Ia] struct {
	V S
	L []S
}

func (x *G3[S]) Sum() int {
	t := x.V.A()
	for _, w := range x.L {
		t += w.A()
	}
	return t
}

type G4[S Ib] struct {
	V S
	L []S
}

func (x G4[S]) Sum() int {
	t := x.V.B()
	for _, w := range x.L {
		t += w.B()
	}
	return t
}

func (x *G4[S]) Tog0() *g0[S] { return &g0[S]{V: x.V, L: append([]S(nil), x.V)} }

type G5[S j3] struct {
	V S
	L []S
	N *G1[S]
}

func (x *G5[S]) Sum() int {
	t := x.V.A() + x.V.B() + len(x.V.C()) + len(x.V.E())
	for _, w := range x.L {
		t += w.A() + w.B() + len(w.C()) + len(w.E())
	}
	return t
}

func (x *G5[S]) Tog2() *g2[S] { return &g2[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G5[S]) ToG4() *G4[S] { return &G4[S]{V: x.V, L: append([]S(nil), x.V)} }

type G6[S j3] struct {
	V S
	L []S
}

func (x *G6[S]) Sum() int {
	t := x.V.A() + x.V.B() + len(x.V.C()) + len(x.V.E())
	for _, w := range x.L {
		t += w.A() + w.B() + len(w.C()) + len(w.E())
	}
	return t
}

func (x *G6[S]) ToG5() *G5[S] { return &G5[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G6[S]) ToG3() *G3[S] { return &G3[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G6[S]) Any() any { return *x }

type G7[S j4] struct {
	V S
	L []S
}

func (x G7[S]) Sum() int {
	t := x.V.A() + x.V.B() + len(x.V.C()) + len(x.V.E())
	for _, w := range x.L {
		t += w.A() + w.B() + len(w.C()) + len(w.E())
	}
	return t
}

func (x *G7[S]) ToG3() *G3[S] { return &G3[S]{V: x.V, L: append([]S(nil), x.V)} }

type G8[S j3] struct {
	V S
	L []S
	K map[string]*G7[S]
}

func (x *G8[S]) Sum() int {
	t := x.V.A() + x.V.B() + len(x.V.C()) + len(x.V.E())
	for _, w := range x.L {
		t += w.A() + w.B() + len(w.C()) + len(w.E())
	}
	return t
}

func (x *G8[S]) Any() any { return *x }

type G9[S J2] struct {
	V S
	L []S
}

func (x *G9[S]) Sum() int {
	t := x.V.A() + x.V.B() + x.V.D(2)
	for _, w := range x.L {
		t += w.A() + w.B() + w.D(2)
	}
	return t
}

func (x *G9[S]) Tog0() *g0[S] { return &g0[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G9[S]) Tog2() *g2[S] { return &g2[S]{V: x.V, L: append([]S(nil), x.V)} }

func F0[S j1](v S) []g2[S] { return []g2[S]{g2[S]{V: v, L: []S{v}}} }

func F1[S j1](v S) any { return &G3[S]{V: v, L: []S{v}} }

func F2[S j3](v S) []G7[S] { return []G7[S]{G7[S]{V: v, L: []S{v}}} }

func F3[S j4](v S) G7[S] { return G7[S]{V: v, L: []S{v}} }

func F4[S j4](v S) chan *G4[S] { c := make(chan *G4[S], 1); c <- &G4[S]{V: v, L: []S{v}}; return c }

func F6[S j3](v S) func() *G4[S] { return func() *G4[S] { return &G4[S]{V: v, L: []S{v}} } }

func F7[S j4](v S) []g2[S] { return []g2[S]{g2[S]{V: v, L: []S{v}}} }

func F8[S j4](v S) g0[S] {
	if _, ok := any(&g0[S]{V: v, L: []S{v}}).(*g0[S]); !ok {
		panic("inside F8")
	}
	return g0[S]{V: v, L: []S{v}}
}

func F9[S Ib](v S) func() *G4[S] { return func() *G4[S] { return &G4[S]{V: v, L: []S{v}} } }

func F10[S j4](v S) map[string]*g0[S] {
	if _, ok := any(&g0[S]{V: v, L: []S{v}}).(*g0[S]); !ok {
		panic("inside F10")
	}
	return map[string]*g0[S]{"k": &g0[S]{V: v, L: []S{v}}}
}

func F11[S J2](v S) *G9[S] { return &G9[S]{V: v, L: []S{v}} }

func F12[S j4](v S) chan *G1[S] {
	if _, ok := any(&G1[S]{V: v, L: []S{v}}).(*G1[S]); !ok {
		panic("inside F12")
	}
	c := make(chan *G1[S], 1)
	c <- &G1[S]{V: v, L: []S{v}}
	return c
}

func F13[S j1](v S) G3[S] { return G3[S]{V: v, L: []S{v}} }

func F14[S J0](v S) G3[S] {
	if _, ok := any(&G3[S]{V: v, L: []S{v}}).(*G3[S]); !ok {
		panic("inside F14")
	}
	return G3[S]{V: v, L: []S{v}}
}

func F15[S Ib](v S) *g0[S] { return &g0[S]{V: v, L: []S{v}} }

func F16[S j4](v S) *G1[S] { return &G1[S]{V: v, L: []S{v}} }

func F18[S Ib](v S) []g0[S] { return []g0[S]{g0[S]{V: v, L: []S{v}}} }

func F19[S j4](v S) *G7[S] { return &G7[S]{V: v, L: []S{v}} }

func F21[S J0](v S) chan *G4[S] { c := make(chan *G4[S], 1); c <- &G4[S]{V: v, L: []S{v}}; return c }

func F22[S j4](v S) []G8[S] { return []G8[S]{G8[S]{V: v, L: []S{v}}} }

func F23[S Ib](v S) func() *G4[S] {
	if _, ok := any(&G4[S]{V: v, L: []S{v}}).(*G4[S]); !ok {
		panic("inside F23")
	}
	return func() *G4[S] { return &G4[S]{V: v, L: []S{v}} }
}

func F24[S Ia](v S) []G3[S] {
	if _, ok := any(&G3[S]{V: v, L: []S{v}}).(*G3[S]); !ok {
		panic("inside F24")
	}
	return []G3[S]{G3[S]{V: v, L: []S{v}}}
}

func F25[S j4](v S) chan *G6[S] { c := make(chan *G6[S], 1); c <- &G6[S]{V: v, L: []S{v}}; return c }

func F26[S Ia](v S) map[string]*G3[S] { return map[string]*G3[S]{"k": &G3[S]{V: v, L: []S{v}}} }

func F27[S J0](v S) g0[S] {
	if _, ok := any(F15(v)).(*g0[S]); !ok {
		panic("inside F27")
	}
	return *(F15(v))
}

func F28[S J0](v S) func() *G4[S] { return func() *G4[S] { return &G4[S]{V: v, L: []S{v}} } }

func F30[S Ib](v S) G4[S] { return G4[S]{V: v, L: []S{v}} }

func F31[S j4](v S) G1[S] {
	if _, ok := any(F16(v)).(*G1[S]); !ok {
		panic("inside F31")
	}
	return *(F16(v))
}

func F34[S J2](v S) any { return &g2[S]{V: v, L: []S{v}} }

func F35[S J0](v S) any { return &g2[S]{V: v, L: []S{v}} }

func F36[S j1](v S) *g2[S] { return &g2[S]{V: v, L: []S{v}} }

func F37[S j3](v S) func() *G3[S] { return func() *G3[S] { return &G3[S]{V: v, L: []S{v}} } }

func F38[S j4](v S) any { return &g0[S]{V: v, L: []S{v}} }

func F40[S J0](v S) []G3[S] { return []G3[S]{G3[S]{V: v, L: []S{v}}} }

func F44[S j3](v S) *G1[S] { return F16(v) }

func F45[S Ib](v S) func() *g0[S] { return func() *g0[S] { return F15(v) } }

func F46[S j3](v S) []G3[S] {
	if _, ok := any(&G3[S]{V: v, L: []S{v}}).(*G3[S]); !ok {
		panic("inside F46")
	}
	return []G3[S]{G3[S]{V: v, L: []S{v}}}
}

func F47[S Ib](v S) g0[S] { return g0[S]{V: v, L: []S{v}} }

func F48[S Ib](v S) *g0[S] {
	if _, ok := any(&g0[S]{V: v, L: []S{v}}).(*g0[S]); !ok {
		panic("inside F48")
	}
	return &g0[S]{V: v, L: []S{v}}
}

func F49[S j3](v S) []G4[S] { return []G4[S]{G4[S]{V: v, L: []S{v}}} }

func F50[S J0](v S) []g2[S] { return []g2[S]{g2[S]{V: v, L: []S{v}}} }

func F51[S J2](v S) func() *G9[S] {
	if _, ok := any(&G9[S]{V: v, L: []S{v}}).(*G9[S]); !ok {
		panic("inside F51")
	}
	return func() *G9[S] { return &G9[S]{V: v, L: []S{v}} }
}

func F52[S Ia](v S) func() *G3[S] { return func() *G3[S] { return &G3[S]{V: v, L: []S{v}} } }

func F53[S J0](v S) func() *g0[S] { return func() *g0[S] { return &g0[S]{V: v, L: []S{v}} } }

func F54[S j3](v S) func() *g0[S] { return func() *g0[S] { return F15(v) } }

func F55[S j4](v S) chan *g0[S] {
	if _, ok := any(&g0[S]{V: v, L: []S{v}}).(*g0[S]); !ok {
		panic("inside F55")
	}
	c := make(chan *g0[S], 1)
	c <- &g0[S]{V: v, L: []S{v}}
	return c
}

func F56[S J2](v S) g2[S] {
	if _, ok := any(&g2[S]{V: v, L: []S{v}}).(*g2[S]); !ok {
		panic("inside F56")
	}
	return g2[S]{V: v, L: []S{v}}
}

func F58[S J0](v S) any { return &G4[S]{V: v, L: []S{v}} }

func F59[S j4](v S) []G4[S] {
	if _, ok := any(&G4[S]{V: v, L: []S{v}}).(*G4[S]); !ok {
		panic("inside F59")
	}
	return []G4[S]{G4[S]{V: v, L: []S{v}}}
}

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
