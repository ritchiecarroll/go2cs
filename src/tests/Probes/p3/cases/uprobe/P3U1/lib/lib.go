// Package lib has interfaces and structs with unexported methods.
package lib

import "fmt"

type Sealed interface {
	Dec() string
	seal() string
}

type Only interface{ seal() string }

type V struct{ Name string }

func (v V) Dec() string  { return "dec " + v.Name }
func (v V) seal() string { return "lib " + v.Name }

type Counter struct{ N int }

func (c *Counter) Dec() string  { return fmt.Sprint("counter ", c.N) }
func (c *Counter) seal() string { c.N++; return "lib counter" }

type Holder struct{ Sealed }

func Seal(s Sealed) string   { return s.seal() + "/" + s.Dec() }
func SealOnly(o Only) string { return o.seal() }

func Ask(value any) string {
	result := "no"
	if s, ok := value.(Sealed); ok {
		result = s.seal()
	}
	if o, ok := value.(Only); ok {
		result += "+" + o.seal()
	}
	return result
}

type Shape interface {
	Area() int
	Name() string
}

type Base struct{ W, H int }

func (b Base) Area() int    { return b.W * b.H }
func (b Base) Name() string { return "base" + b.tag() }
func (b Base) tag() string  { return "#" }

func Describe(s Shape) string { return fmt.Sprint(s.Name(), " ", s.Area()) }

type tagged interface{ tag() string }

func Tag(value any) string {
	if t, ok := value.(tagged); ok {
		return t.tag()
	}
	return "none"
}
