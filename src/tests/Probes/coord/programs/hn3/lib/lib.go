package lib

type Ia interface{ A() int }

type Ib interface{ B() int }

type Ic interface{ C() string }

type j0 interface {
	Ia
	Ib
	D(int) int
}

type j1 interface {
	C() string
	B() int
}

type J2 interface{ j0 }

type J3 interface {
	Ib
	A() int
}

type j4 interface{ E() []int }

type J5 interface {
	Ia
	D(int) int
}

type G0[S j0] struct {
	V S
	L []S
}

func (x *G0[S]) Sum() int {
	t := x.V.A() + x.V.B() + x.V.D(2)
	for _, w := range x.L {
		t += w.A() + w.B() + w.D(2)
	}
	return t
}

type g1[S interface{ C() string }] struct {
	V S
	L []S
}

func (x *g1[S]) Sum() int {
	t := len(x.V.C())
	for _, w := range x.L {
		t += len(w.C())
	}
	return t
}

func (x *g1[S]) Any() any { return *x }

type G2[S j0] struct {
	V S
	L []S
}

func (x G2[S]) Sum() int {
	t := x.V.A() + x.V.B() + x.V.D(2)
	for _, w := range x.L {
		t += w.A() + w.B() + w.D(2)
	}
	return t
}

func (x *G2[S]) ToG0() *G0[S] { return &G0[S]{V: x.V, L: append([]S(nil), x.V)} }

type G3[S j0] struct {
	V S
	L []S
}

func (x G3[S]) Sum() int {
	t := x.V.A() + x.V.B() + x.V.D(2)
	for _, w := range x.L {
		t += w.A() + w.B() + w.D(2)
	}
	return t
}

func (x *G3[S]) ToG0() *G0[S] { return &G0[S]{V: x.V, L: append([]S(nil), x.V)} }

type g4[S J5] struct {
	V S
	L []S
}

func (x g4[S]) Sum() int {
	t := x.V.A() + x.V.D(2)
	for _, w := range x.L {
		t += w.A() + w.D(2)
	}
	return t
}

type G5[S interface {
	A() int
	B() int
}] struct {
	V S
	L []S
}

func (x G5[S]) Sum() int {
	t := x.V.A() + x.V.B()
	for _, w := range x.L {
		t += w.A() + w.B()
	}
	return t
}

func (x *G5[S]) Any() any { return *x }

type G6[S Ib] struct {
	V S
	L []S
}

func (x *G6[S]) Sum() int {
	t := x.V.B()
	for _, w := range x.L {
		t += w.B()
	}
	return t
}

type G7[S Ia] struct {
	V S
	L []S
}

func (x *G7[S]) Sum() int {
	t := x.V.A()
	for _, w := range x.L {
		t += w.A()
	}
	return t
}

type G8[S J3] struct {
	V S
	L []S
}

func (x *G8[S]) Sum() int {
	t := x.V.A() + x.V.B()
	for _, w := range x.L {
		t += w.A() + w.B()
	}
	return t
}

func (x *G8[S]) ToG7() *G7[S] { return &G7[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G8[S]) ToG5() *G5[S] { return &G5[S]{V: x.V, L: append([]S(nil), x.V)} }

type G9[S j0] struct {
	V S
	L []S
	K map[string]*G0[S]
}

func (x G9[S]) Sum() int {
	t := x.V.A() + x.V.B() + x.V.D(2)
	for _, w := range x.L {
		t += w.A() + w.B() + w.D(2)
	}
	return t
}

func (x *G9[S]) ToG7() *G7[S] { return &G7[S]{V: x.V, L: append([]S(nil), x.V)} }

type G10[S j4] struct {
	V S
	L []S
}

func (x G10[S]) Sum() int {
	t := len(x.V.E())
	for _, w := range x.L {
		t += len(w.E())
	}
	return t
}

type G11[S j4] struct {
	V S
	L []S
}

func (x G11[S]) Sum() int {
	t := len(x.V.E())
	for _, w := range x.L {
		t += len(w.E())
	}
	return t
}

func (x *G11[S]) ToG10() *G10[S] { return &G10[S]{V: x.V, L: append([]S(nil), x.V)} }

func F0[S j4](v S) *G11[S] { return &G11[S]{V: v, L: []S{v}} }

func F1[S J5](v S) any { return &g4[S]{V: v, L: []S{v}} }

func F2[S Ic](v S) func() *g1[S] { return func() *g1[S] { return &g1[S]{V: v, L: []S{v}} } }

func F3[S J5](v S) chan *G7[S] {
	if _, ok := any(&G7[S]{V: v, L: []S{v}}).(*G7[S]); !ok {
		panic("inside F3")
	}
	c := make(chan *G7[S], 1)
	c <- &G7[S]{V: v, L: []S{v}}
	return c
}

func F4[S Ia](v S) func() *G7[S] {
	if _, ok := any(&G7[S]{V: v, L: []S{v}}).(*G7[S]); !ok {
		panic("inside F4")
	}
	return func() *G7[S] { return &G7[S]{V: v, L: []S{v}} }
}

func F5[S j1](v S) func() *G6[S] {
	if _, ok := any(&G6[S]{V: v, L: []S{v}}).(*G6[S]); !ok {
		panic("inside F5")
	}
	return func() *G6[S] { return &G6[S]{V: v, L: []S{v}} }
}

func F6[S Ic](v S) func() *g1[S] { return func() *g1[S] { return &g1[S]{V: v, L: []S{v}} } }

func F7[S J3](v S) any {
	if _, ok := any(&G7[S]{V: v, L: []S{v}}).(*G7[S]); !ok {
		panic("inside F7")
	}
	return &G7[S]{V: v, L: []S{v}}
}

func F8[S Ia](v S) []G7[S] { return []G7[S]{G7[S]{V: v, L: []S{v}}} }

func F9[S J3](v S) func() *G6[S] {
	if _, ok := any(&G6[S]{V: v, L: []S{v}}).(*G6[S]); !ok {
		panic("inside F9")
	}
	return func() *G6[S] { return &G6[S]{V: v, L: []S{v}} }
}

func F10[S j0](v S) *G2[S] { return &G2[S]{V: v, L: []S{v}} }

func F11[S J5](v S) chan *g4[S] { c := make(chan *g4[S], 1); c <- &g4[S]{V: v, L: []S{v}}; return c }

func F12[S Ic](v S) func() *g1[S] { return func() *g1[S] { return &g1[S]{V: v, L: []S{v}} } }

func F13[S J2](v S) []G8[S] {
	if _, ok := any(&G8[S]{V: v, L: []S{v}}).(*G8[S]); !ok {
		panic("inside F13")
	}
	return []G8[S]{G8[S]{V: v, L: []S{v}}}
}

func F14[S Ib](v S) map[string]*G6[S] { return map[string]*G6[S]{"k": &G6[S]{V: v, L: []S{v}}} }

func F15[S Ic](v S) func() *g1[S] { return func() *g1[S] { return &g1[S]{V: v, L: []S{v}} } }

func F16[S Ib](v S) G6[S] { return G6[S]{V: v, L: []S{v}} }

func F17[S j4](v S) chan *G11[S] {
	if _, ok := any(F0(v)).(*G11[S]); !ok {
		panic("inside F17")
	}
	c := make(chan *G11[S], 1)
	c <- F0(v)
	return c
}

func F18[S j0](v S) any {
	if _, ok := any(&G0[S]{V: v, L: []S{v}}).(*G0[S]); !ok {
		panic("inside F18")
	}
	return &G0[S]{V: v, L: []S{v}}
}

func F19[S Ia](v S) any { return &G7[S]{V: v, L: []S{v}} }

func F20[S J2](v S) chan *G0[S] { c := make(chan *G0[S], 1); c <- &G0[S]{V: v, L: []S{v}}; return c }

func F21[S j4](v S) func() *G11[S] { return func() *G11[S] { return &G11[S]{V: v, L: []S{v}} } }

func F22[S J3](v S) map[string]*G5[S] {
	if _, ok := any(&G5[S]{V: v, L: []S{v}}).(*G5[S]); !ok {
		panic("inside F22")
	}
	return map[string]*G5[S]{"k": &G5[S]{V: v, L: []S{v}}}
}

func F23[S j4](v S) any { return &G10[S]{V: v, L: []S{v}} }

func F24[S Ia](v S) *G7[S] {
	if _, ok := any(&G7[S]{V: v, L: []S{v}}).(*G7[S]); !ok {
		panic("inside F24")
	}
	return &G7[S]{V: v, L: []S{v}}
}

func F25[S J3](v S) *G6[S] { return &G6[S]{V: v, L: []S{v}} }

func F26[S j0](v S) *G0[S] { return &G0[S]{V: v, L: []S{v}} }

func F27[S J3](v S) *G8[S] { return &G8[S]{V: v, L: []S{v}} }

func F28[S J2](v S) *G2[S] { return F10(v) }

func F29[S Ic](v S) chan *g1[S] { c := make(chan *g1[S], 1); c <- &g1[S]{V: v, L: []S{v}}; return c }

func F30[S j0](v S) []G0[S] {
	if _, ok := any(F26(v)).(*G0[S]); !ok {
		panic("inside F30")
	}
	return []G0[S]{*(F26(v))}
}

func F31[S J5](v S) *g4[S] { return &g4[S]{V: v, L: []S{v}} }

func F32[S Ia](v S) *G7[S] { return F24(v) }

func F33[S Ib](v S) func() *G6[S] {
	if _, ok := any(&G6[S]{V: v, L: []S{v}}).(*G6[S]); !ok {
		panic("inside F33")
	}
	return func() *G6[S] { return &G6[S]{V: v, L: []S{v}} }
}

func F34[S Ib](v S) any { return &G6[S]{V: v, L: []S{v}} }

func F35[S J3](v S) []G7[S] { return []G7[S]{*(F32(v))} }

func F36[S Ic](v S) any { return &g1[S]{V: v, L: []S{v}} }

func F37[S Ic](v S) func() *g1[S] { return func() *g1[S] { return &g1[S]{V: v, L: []S{v}} } }

func F38[S j4](v S) *G11[S] { return &G11[S]{V: v, L: []S{v}} }

func F39[S J5](v S) func() *G7[S] { return func() *G7[S] { return F32(v) } }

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
