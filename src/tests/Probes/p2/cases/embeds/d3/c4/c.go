// Package c4: types of the package have the promoted methods' names, and C#'s words.
package c4

type Shape interface {
	Area() float64
	Kind() Kind
	lock() bool
	string() string
	String() string
}

type Area struct{ n int }

type Kind int

type square struct{}

func (square) Area() float64  { return 4 }
func (square) Kind() Kind     { return 2 }
func (square) lock() bool     { return true }
func (square) string() string { return "lower" }
func (square) String() string { return "upper" }

type wrap struct{ Shape }

type S struct{ wrap }

type T struct{ *wrap }

func (T) String() string { return "own" }

func Run() string {
	s := S{wrap{square{}}}
	t := T{&wrap{square{}}}
	return s.wrap.string() + t.String()
}
