package lib

import (
	"fmt"
	"unsafe"
)

// Stringish is lib's own name for the method.
type Stringish interface{ String() string }

// Size reads the memory of its value, so a caller's type parameter is witnessed.
func Size[S fmt.Stringer](s S) string { return fmt.Sprint(unsafe.Sizeof(s)) }

func Name[S fmt.Stringer](s S) string { return "<" + s.String() + ">" }

func Ext[U Stringish](u U) string { return "[" + u.String() + "]" }

func Id[S fmt.Stringer](s S) S { _ = s.String(); return s }

func Kind[S fmt.Stringer](s S) string { return fmt.Sprintf("%T", s) + s.String() }
