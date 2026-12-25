package lib

import "fmt"

// Public members that name the same unnamed types.
var Shape = struct {
	A struct{ X int }
}{A: struct{ X int }{X: 7}}

type WithField struct {
	R interface{ Read() int }
	H struct{ H hidden }
	N struct{ N int }
	p struct{ X, Y int }
}

func Describe() string { return register() + fmt.Sprint(" ", takes(one{1})) }

func New(n int) WithField {
	return WithField{R: one{n}, H: struct{ H hidden }{hidden{n}}, N: gan, p: pair()}
}

func (w WithField) Sum() int { return w.R.Read() + w.H.H.n + w.N.N + w.p.X + w.p.Y }

func (w WithField) Pair() (int, int) { return w.p.X, w.p.Y }
