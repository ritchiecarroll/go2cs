package plib

import "fmt"

type Namer interface{ String() string }

func Name[S fmt.Stringer](s S) string { return "name:" + s.String() }

func Own[S Namer](s S) string { return "own:" + s.String() }

func IsNil[S fmt.Stringer](s S) bool { return any(s) == nil }

func Kind[S fmt.Stringer](s S) string { return fmt.Sprintf("%T", s) }

func Same[S fmt.Stringer](a, b S) bool { return any(a) == any(b) }

func Two[A fmt.Stringer, B Namer](a A, b B) string { return a.String() + "/" + b.String() }
