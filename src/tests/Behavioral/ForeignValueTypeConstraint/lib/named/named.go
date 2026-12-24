// Package named holds an interface with fmt.Stringer's method set, and generics over it and over io.Reader.
package named

import (
	"fmt"
	"io"
)

type Namer interface{ String() string }

func Own[S Namer](s S) string { return fmt.Sprintf("own %s %T", s.String(), s) }

func Read[S io.Reader](s S) string {
	b := make([]byte, 8)
	n, err := s.Read(b)
	return fmt.Sprintf("%q %v %T", b[:n], err, s)
}
