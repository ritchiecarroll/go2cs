package lib

type E interface {
	Dec() string
	Num(int) (int, error)
}
type V struct{ N string }

func (v V) Dec() string { return "dec " + v.N }

type T struct{ Z int }

func (t T) Num(i int) (int, error) { return i + t.Z, nil }

type Mid struct {
	V
	T
}
type Str string

func (s Str) Other() string { return string(s) }
