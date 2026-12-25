package base

type I interface {
	Err() error
	Get(k string) (int, bool)
}
type D struct{ N int }

func (d D) Err() error { return nil }
func (d D) Get(k string) (int, bool) { return d.N, true }

type B struct {
	I
	Size int
}

func Make() B { return B{D{3}, 2} }
