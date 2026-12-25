package base

type driver interface {
	Err() error
	Area() int
}
type D struct{ N int }

func (d D) Err() error { return nil }
func (d D) Area() int  { return d.N }

type I driver
type B struct{ I }

func Make() B { return B{D{3}} }
