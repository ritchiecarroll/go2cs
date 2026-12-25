package lib

type I interface{ Name() string }
type V struct{ N string }

func (v V) Name() string { return v.N }

type Wrap struct{ I }
type Below struct{ *Wrap }
type Kept[T any] interface {
	Name() string
	Keep(T) T
}
type WrapKept[T any] struct{ Kept[T] }
type K struct{ V }

func (K) Keep(n int) int { return n + 1 }

func NewBelow() Below        { return Below{&Wrap{V{"below"}}} }
func NewKept() WrapKept[int] { return WrapKept[int]{K{V{"kept"}}} }
func Call(is ...I) (s string) {
	for _, i := range is {
		s += " " + i.Name()
	}
	return
}
