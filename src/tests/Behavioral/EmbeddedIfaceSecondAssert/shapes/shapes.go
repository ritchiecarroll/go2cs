// Package shapes declares an interface that another package gives an alias.
package shapes

type Shape interface {
	Area() int
	Name() string
	seal()
}

type Square struct{ Side int }

func (s Square) Area() int    { return s.Side * s.Side }
func (s Square) Name() string { return "square" }
func (s Square) seal()        {}
