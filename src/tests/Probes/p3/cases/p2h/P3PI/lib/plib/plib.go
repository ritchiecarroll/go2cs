package plib

import (
	"fmt"
	"io"
)

type Big interface {
	String() string
	Extra() int
}

func Name[S fmt.Stringer](s S) string { return "name:" + s.String() }

func Wr[S io.Writer](s S, p string) int {
	n, _ := s.Write([]byte(p))
	return n
}

func Rd[S io.Reader](s S) int {
	n, _ := s.Read(make([]byte, 4))
	return n
}

func Kind[S fmt.Stringer](s S) string {
	if any(s) == nil {
		return "nil"
	}

	return fmt.Sprintf("%T:%s", s, s.String())
}

func Same[S fmt.Stringer](a, b S) bool { return any(a) == any(b) && a.String() == b.String() }
