package lib

type Ia interface{ A() int }

type Ib interface{ B() int }

type Ic interface{ C() string }

type j0 interface {
	A() int
	D(int) int
}

type J1 interface{ j0 }

type J2 interface {
	D(int) int
	A() int
}

type j3 interface {
	Ic
	B() int
	A() int
}

type J4 interface{ A() int }

type j5 interface {
	Ia
	B() int
	D(int) int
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

func (x G1[S]) Sum() int {
	t := x.V.A() + x.V.D(2)
	for _, w := range x.L {
		t += w.A() + w.D(2)
	}
	return t
}

func (x *G1[S]) ToG0() *G0[S] { return &G0[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G1[S]) Any() any { return *x }

type G2[S J2] struct {
	V S
	L []S
	N G1[S]
}

func (x G2[S]) Sum() int {
	t := x.V.A() + x.V.D(2)
	for _, w := range x.L {
		t += w.A() + w.D(2)
	}
	return t
}

func (x *G2[S]) ToG1() *G1[S] { return &G1[S]{V: x.V, L: append([]S(nil), x.V)} }

type G3[S Ia] struct {
	V S
	L []S
}

func (x G3[S]) Sum() int {
	t := x.V.A()
	for _, w := range x.L {
		t += w.A()
	}
	return t
}

func (x *G3[S]) ToG0() *G0[S] { return &G0[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G3[S]) Any() any { return *x }

type G4[S j5] struct {
	V S
	L []S
	K map[string]*G3[S]
}

func (x *G4[S]) Sum() int {
	t := x.V.A() + x.V.B() + x.V.D(2)
	for _, w := range x.L {
		t += w.A() + w.B() + w.D(2)
	}
	return t
}

type G5[S j0] struct {
	V S
	L []S
	N *G1[S]
}

func (x G5[S]) Sum() int {
	t := x.V.A() + x.V.D(2)
	for _, w := range x.L {
		t += w.A() + w.D(2)
	}
	return t
}

func (x *G5[S]) ToG1() *G1[S] { return &G1[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G5[S]) ToG3() *G3[S] { return &G3[S]{V: x.V, L: append([]S(nil), x.V)} }

type G6[S J4] struct {
	V S
	L []S
	Q func() *G0[S]
}

func (x G6[S]) Sum() int {
	t := x.V.A()
	for _, w := range x.L {
		t += w.A()
	}
	return t
}

func (x *G6[S]) ToG0() *G0[S] { return &G0[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G6[S]) ToG3() *G3[S] { return &G3[S]{V: x.V, L: append([]S(nil), x.V)} }

type G7[S Ia] struct {
	V S
	L []S
	N G6[S]
}

func (x *G7[S]) Sum() int {
	t := x.V.A()
	for _, w := range x.L {
		t += w.A()
	}
	return t
}

func (x *G7[S]) ToG3() *G3[S] { return &G3[S]{V: x.V, L: append([]S(nil), x.V)} }

type G8[S j5] struct {
	V S
	L []S
}

func (x G8[S]) Sum() int {
	t := x.V.A() + x.V.B() + x.V.D(2)
	for _, w := range x.L {
		t += w.A() + w.B() + w.D(2)
	}
	return t
}

func F0[S j5](v S) *G2[S] { return &G2[S]{V: v, L: []S{v}} }

func F1[S J2](v S) *G0[S] {
	if _, ok := any(&G0[S]{V: v, L: []S{v}}).(*G0[S]); !ok {
		panic("inside F1")
	}
	return &G0[S]{V: v, L: []S{v}}
}

func F2[S Ia](v S) *G7[S] { return &G7[S]{V: v, L: []S{v}} }

func F3[S J2](v S) []G1[S] {
	if _, ok := any(&G1[S]{V: v, L: []S{v}}).(*G1[S]); !ok {
		panic("inside F3")
	}
	return []G1[S]{G1[S]{V: v, L: []S{v}}}
}

func F5[S J4](v S) *G6[S] {
	if _, ok := any(&G6[S]{V: v, L: []S{v}}).(*G6[S]); !ok {
		panic("inside F5")
	}
	return &G6[S]{V: v, L: []S{v}}
}

func F6[S J2](v S) G5[S] { return G5[S]{V: v, L: []S{v}} }

func F7[S J2](v S) func() *G3[S] { return func() *G3[S] { return &G3[S]{V: v, L: []S{v}} } }

func F9[S Ia](v S) any {
	if _, ok := any(F5(v)).(*G6[S]); !ok {
		panic("inside F9")
	}
	return F5(v)
}

func F10[S J2](v S) map[string]*G6[S] { return map[string]*G6[S]{"k": &G6[S]{V: v, L: []S{v}}} }

func F11[S Ia](v S) *G3[S] { return &G3[S]{V: v, L: []S{v}} }

func F12[S Ia](v S) chan *G3[S] { c := make(chan *G3[S], 1); c <- &G3[S]{V: v, L: []S{v}}; return c }

func F13[S j5](v S) chan *G3[S] { c := make(chan *G3[S], 1); c <- F11(v); return c }

func F14[S J4](v S) *G7[S] {
	if _, ok := any(&G7[S]{V: v, L: []S{v}}).(*G7[S]); !ok {
		panic("inside F14")
	}
	return &G7[S]{V: v, L: []S{v}}
}

func F15[S J1](v S) []G0[S] { return []G0[S]{*(F1(v))} }

func F16[S J2](v S) G6[S] {
	if _, ok := any(F5(v)).(*G6[S]); !ok {
		panic("inside F16")
	}
	return *(F5(v))
}

func F17[S j5](v S) map[string]*G0[S] { return map[string]*G0[S]{"k": &G0[S]{V: v, L: []S{v}}} }

func F19[S j5](v S) any {
	if _, ok := any(F1(v)).(*G0[S]); !ok {
		panic("inside F19")
	}
	return F1(v)
}

func F20[S j0](v S) map[string]*G5[S] { return map[string]*G5[S]{"k": &G5[S]{V: v, L: []S{v}}} }

func F21[S j0](v S) chan *G2[S] {
	if _, ok := any(&G2[S]{V: v, L: []S{v}}).(*G2[S]); !ok {
		panic("inside F21")
	}
	c := make(chan *G2[S], 1)
	c <- &G2[S]{V: v, L: []S{v}}
	return c
}

func F22[S j0](v S) *G2[S] {
	if _, ok := any(&G2[S]{V: v, L: []S{v}}).(*G2[S]); !ok {
		panic("inside F22")
	}
	return &G2[S]{V: v, L: []S{v}}
}

func F23[S J4](v S) func() *G3[S] { return func() *G3[S] { return F11(v) } }

func F24[S j0](v S) func() *G5[S] { return func() *G5[S] { return &G5[S]{V: v, L: []S{v}} } }

func F25[S j5](v S) map[string]*G7[S] {
	if _, ok := any(F2(v)).(*G7[S]); !ok {
		panic("inside F25")
	}
	return map[string]*G7[S]{"k": F2(v)}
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
