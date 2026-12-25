package lib

type Tri interface {
	A() string
	B() string
	C() string
}

type AOnly interface{ A() string }

type BC interface {
	B() string
	C() string
}

type T3 struct{ S string }

func (t T3) A() string { return t.S + ".A" }
func (t T3) B() string { return t.S + ".B" }
func (t T3) C() string { return t.S + ".C" }

type A1 struct{ S string }

func (a A1) A() string { return a.S + ".A1" }

type TApp struct {
	Tri
	Tag string
}

type HTri interface {
	Name() string
	hidden() int
	Other() int
}

type HT struct {
	S string
	V int
}

func (h HT) Name() string { return h.S }
func (h HT) hidden() int  { return h.V }
func (h HT) Other() int   { return h.V * 10 }

func UseHidden(h HTri) int { return h.hidden() }

type HTApp struct{ HTri }
