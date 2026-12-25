// Package shape has a few figures.
package shape

import (
	"errors"
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}
type Named interface {
	Shape
	fmt.Stringer
}
type Point struct{ X, Y int }
type Rect struct {
	Min, Max Point
	label    string
}
type Circle struct {
	Point
	R float64
}
type Kind uint8

const (
	KindRect Kind = 1 << iota
	KindCircle
	KindAll = KindRect | KindCircle
)

var (
	ErrEmpty = errors.New("shape: empty")
	Origin   Point
	Unit     = NewRect(0, 0, 1, 1).Label("unit")
	registry = map[Kind]func(...float64) (Shape, error){}
)

func init() {
	Register(KindRect, func(d ...float64) (Shape, error) {
		if len(d) < 2 {
			return nil, ErrEmpty
		}
		return NewRect(0, 0, int(d[0]), int(d[1])), nil
	})
}
func init() {
	Register(KindCircle, func(d ...float64) (Shape, error) {
		if len(d) != 1 || d[0] <= 0 {
			return nil, &ParamError{KindCircle, d}
		}
		return Circle{R: d[0]}, nil
	})
}

type ParamError struct {
	Kind Kind
	Args []float64
}

func (e *ParamError) Error() string {
	return fmt.Sprintf("shape: bad params %v for %v", e.Args, e.Kind)
}
func (e *ParamError) Is(t error) bool { return t == ErrEmpty && len(e.Args) == 0 }
func (k Kind) String() string {
	switch k {
	case KindRect:
		return "rect"
	case KindCircle:
		return "circle"
	}
	return fmt.Sprintf("Kind(%d)", uint8(k))
}
func Register(k Kind, f func(...float64) (Shape, error)) { registry[k] = f }
func New(k Kind, dims ...float64) (Shape, error) {
	f, ok := registry[k]
	if !ok {
		return nil, fmt.Errorf("no shape for %v", k)
	}
	return f(dims...)
}
func NewRect(x0, y0, x1, y1 int) *Rect { return &Rect{Min: Point{x0, y0}, Max: Point{x1, y1}} }
func (r *Rect) Label(s string) *Rect   { r.label = s; return r }
func (r Rect) Dx() int                 { return r.Max.X - r.Min.X }
func (r Rect) Area() float64           { return float64(r.Dx() * (r.Max.Y - r.Min.Y)) }
func (r Rect) Perimeter() float64      { return 2 * float64(r.Dx()+r.Max.Y-r.Min.Y) }
func (r Rect) String() string          { return r.label + fmt.Sprint(r.Min, r.Max) }
func (c Circle) Area() float64         { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64    { return 2 * math.Pi * c.R }
func (p *Point) Shift(dx, dy int)      { p.X, p.Y = p.X+dx, p.Y+dy }
