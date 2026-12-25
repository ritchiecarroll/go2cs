package lib

import "reflect"

type A interface {
	Dec() string
	seal() string
}
type Only interface{ seal() string }
type Marker interface{ mark() }
type Num interface{ num(int) (int, error) }

type V struct{ N string }

func (v V) Dec() string  { return "dec " + v.N }
func (v V) seal() string { return "lib " + v.N }

var Marks int

func (v V) mark()                  { Marks++ }
func (v V) num(i int) (int, error) { return i, nil }

type P struct{ N int }

func (p *P) Dec() string  { return "pdec" }
func (p *P) seal() string { p.N++; return "lib p" }

type S struct{ A }
type SO struct{ Only }

func Call(a A) string         { return a.seal() }
func CallOnly(a Only) string  { return a.seal() }
func CallNum(a Num) int       { n, _ := a.num(3); return n }
func Mark(m Marker) int       { Marks = 0; m.mark(); return Marks }
func Value(a A) func() string { return a.seal }
func Expr(a A) string         { return A.seal(a) }
func Ask(v any) string {
	if a, ok := v.(A); ok {
		return a.seal()
	}
	return "no"
}
func AskOnly(v any) string {
	if a, ok := v.(Only); ok {
		return a.seal()
	}
	return "no"
}
func Switch(v any) string {
	switch a := v.(type) {
	case A:
		return a.seal()
	case Only:
		return "only " + a.seal()
	}
	return "none"
}
func Reflect(v any) bool {
	return reflect.TypeOf(v).Implements(reflect.TypeFor[A]())
}

type Teller interface{ Tell() string }
type Has struct{}

func (Has) Tell() string { return "tell" }
func (Has) own() string  { return "lib own" }
