package shapes

type Shape interface {
	Area() float64
	Name() string
}
type Base struct{ Label string }

func (b Base) Name() string      { return b.Label }
func (b *Base) Rename(s string)  { b.Label = s }

type Sq struct {
	Base
	S float64
}

func (s Sq) Area() float64 { return s.S * s.S }

const Pi = 3

type Event struct {
	Kind string
	Data interface{ Len() int }
}
