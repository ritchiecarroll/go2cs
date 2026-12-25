// Package api has an interface with a method no other package can name.
package api

type Shape interface {
	Area() int
	hidden() int
}

type Square struct{ Side int }

func (s Square) Area() int   { return s.Side * s.Side }
func (s Square) hidden() int { return -s.Side }

func Hidden(s Shape) int { return s.hidden() }
