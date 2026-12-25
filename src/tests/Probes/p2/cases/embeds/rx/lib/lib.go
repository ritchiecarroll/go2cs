package lib

var Marks string

type Val struct{ N string }

func (v Val) Name() string      { return v.N + ".Name" }
func (v Val) Kind() string      { return v.N + ".Kind" }
func (v Val) seal(n int) string { return v.N + ".seal" + string(rune(48+n)) }
func (v Val) mark()             { Marks += v.N + " " }
func New(n string) Val          { return Val{n} }

type A interface {
	Kind() string
	mark()
	seal(n int) string
}
type B interface {
	Name() string
	seal(n int) string
}
type C interface {
	seal(n int) string
	mark()
	Name() string
}
type D interface {
	Name() string
	seal(n int) string
}
type Lx0 struct {
	A
}

func MkLx0() Lx0 {
	var v Lx0
	v.A = New("A")
	return v
}

type lx1 struct {
	D
	A
}

func Mklx1() lx1 {
	var v lx1
	v.D = New("D")
	v.A = New("A")
	return v
}

type lx2 struct {
	B
}

func Mklx2() lx2 {
	var v lx2
	v.B = New("B")
	return v
}

type Lx3 struct {
	A
	C
	B int
}

func MkLx3() Lx3 {
	var v Lx3
	v.A = New("A")
	v.C = New("C")
	return v
}

type lx4 struct {
	A
}

func Mklx4() lx4 {
	var v lx4
	v.A = New("A")
	return v
}
func Is(v any) string {
	r := ""
	Marks = ""
	if x, ok := v.(A); ok {
		r += " A"
		r += "," + x.Kind()
		x.mark()
		r += "," + x.seal(3)
	}
	if x, ok := v.(B); ok {
		r += " B"
		r += "," + x.Name()
		r += "," + x.seal(3)
	}
	if x, ok := v.(C); ok {
		r += " C"
		r += "," + x.seal(3)
		x.mark()
		r += "," + x.Name()
	}
	if x, ok := v.(D); ok {
		r += " D"
		r += "," + x.Name()
		r += "," + x.seal(3)
	}
	return r + " | " + Marks
}
