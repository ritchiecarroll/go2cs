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
	Ia
	D(int) int
}

type j3 interface {
	C() string
	B() int
}

type j4 interface {
	A() int
	E() []int
}

type J5 interface {
	Ia
	J1
	B() int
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

type G4[S j4] struct {
	V S
	L []S
	K map[string]*G3[S]
}

func (x *G4[S]) Sum() int {
	t := x.V.A() + len(x.V.E())
	for _, w := range x.L {
		t += w.A() + len(w.E())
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

type G6[S J5] struct {
	V S
	L []S
	N *G5[S]
}

func (x G6[S]) Sum() int {
	t := x.V.A() + x.V.B() + x.V.D(2)
	for _, w := range x.L {
		t += w.A() + w.B() + w.D(2)
	}
	return t
}

func (x *G6[S]) ToG5() *G5[S] { return &G5[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G6[S]) ToG1() *G1[S] { return &G1[S]{V: x.V, L: append([]S(nil), x.V)} }

type G7[S j4] struct {
	V S
	L []S
}

func (x *G7[S]) Sum() int {
	t := x.V.A() + len(x.V.E())
	for _, w := range x.L {
		t += w.A() + len(w.E())
	}
	return t
}

func (x *G7[S]) ToG0() *G0[S] { return &G0[S]{V: x.V, L: append([]S(nil), x.V)} }

func (x *G7[S]) ToG3() *G3[S] { return &G3[S]{V: x.V, L: append([]S(nil), x.V)} }

func F0[S J5](v S) func() *G3[S] {
	if _, ok := any(&G3[S]{V: v, L: []S{v}}).(*G3[S]); !ok {
		panic("inside F0")
	}
	return func() *G3[S] { return &G3[S]{V: v, L: []S{v}} }
}

func F1[S j4](v S) chan *G4[S] { c := make(chan *G4[S], 1); c <- &G4[S]{V: v, L: []S{v}}; return c }

func F2[S J1](v S) G1[S] { return G1[S]{V: v, L: []S{v}} }

func F3[S j4](v S) *G4[S] { return &G4[S]{V: v, L: []S{v}} }

func F6[S Ia](v S) *G3[S] { return &G3[S]{V: v, L: []S{v}} }

func F7[S J2](v S) []G1[S] {
	if _, ok := any(&G1[S]{V: v, L: []S{v}}).(*G1[S]); !ok {
		panic("inside F7")
	}
	return []G1[S]{G1[S]{V: v, L: []S{v}}}
}

func F9[S J5](v S) *G2[S] {
	if _, ok := any(&G2[S]{V: v, L: []S{v}}).(*G2[S]); !ok {
		panic("inside F9")
	}
	return &G2[S]{V: v, L: []S{v}}
}

func F10[S J2](v S) G5[S] { return G5[S]{V: v, L: []S{v}} }

func F11[S J2](v S) func() *G3[S] {
	if _, ok := any(F6(v)).(*G3[S]); !ok {
		panic("inside F11")
	}
	return func() *G3[S] { return F6(v) }
}

func F12[S j0](v S) any { return &G2[S]{V: v, L: []S{v}} }

func F13[S J2](v S) []G0[S] { return []G0[S]{G0[S]{V: v, L: []S{v}}} }

func F14[S j4](v S) any {
	if _, ok := any(&G3[S]{V: v, L: []S{v}}).(*G3[S]); !ok {
		panic("inside F14")
	}
	return &G3[S]{V: v, L: []S{v}}
}

func F15[S Ia](v S) G3[S] { return *(F6(v)) }

func F16[S j4](v S) map[string]*G7[S] { return map[string]*G7[S]{"k": &G7[S]{V: v, L: []S{v}}} }

func F17[S j4](v S) map[string]*G7[S] { return map[string]*G7[S]{"k": &G7[S]{V: v, L: []S{v}}} }

func F18[S Ia](v S) func() *G3[S] { return func() *G3[S] { return &G3[S]{V: v, L: []S{v}} } }

func F19[S J2](v S) map[string]*G1[S] { return map[string]*G1[S]{"k": &G1[S]{V: v, L: []S{v}}} }

func F20[S J2](v S) *G0[S] { return &G0[S]{V: v, L: []S{v}} }

func F21[S J2](v S) any { return &G1[S]{V: v, L: []S{v}} }

func F23[S Ia](v S) map[string]*G0[S] { return map[string]*G0[S]{"k": &G0[S]{V: v, L: []S{v}}} }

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
