package lib

import "fmt"

type Closer interface {
	Close() error
}
type Namer interface {
	Close() error
	Name() string
}
type Two interface {
	Closer
	Namer
}
type Deep interface {
	Two
	Sizer
}
type Sizer interface {
	Size() int
	Name() string
}
type Holder[S Two] struct{ S S }

func (h Holder[S]) Do() string                { return h.S.Name() + fmt.Sprint(h.S.Close()) }
func Hold[S Two](s S) Holder[S]               { return Holder[S]{s} }
func HoldDeep[S Deep](s S) string             { return s.Name() + Hold(s).Do() + fmt.Sprint(s.Size(), s.Close()) }
func Shut[S Closer](s S) error                { return s.Close() }
func ShutTwo[S interface{ Closer }](s S) error { return s.Close() }
