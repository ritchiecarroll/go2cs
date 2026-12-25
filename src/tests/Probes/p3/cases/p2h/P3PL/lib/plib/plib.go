package plib

import (
	"fmt"
	"io"
)

type Box[T any] interface {
	String() string
	Get() T
}

type Sealed interface {
	String() string
	sealed()
}

type seal int

func (s seal) String() string { return fmt.Sprint("seal", int(s)) }
func (seal) sealed()          {}

func NewSealed(n int) Sealed { return seal(n) }

func Name[S fmt.Stringer](s S) string { return "name:" + s.String() }

func Rd[S io.Reader](s S) string {
	p := make([]byte, 3)
	n, _ := s.Read(p)
	return string(p[:n])
}

func First[S fmt.Stringer](ss []S) S { return ss[0] }

func All[S fmt.Stringer](ss ...S) string {
	out := ""
	for _, s := range ss {
		out += s.String() + ";"
	}
	return out
}
