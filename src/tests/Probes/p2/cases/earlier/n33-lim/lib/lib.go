// Package lib is generic.
package lib

import "fmt"

func Zero[S fmt.Stringer]() string { var s S; return s.String() }

func Named[S fmt.Stringer](s S) (r S) { _ = s.String(); r = s; return }

func Describe[S fmt.Stringer](s S) string { return "<" + s.String() + ">" }

type numStr interface {
	~int64
	String() string
}

func Num[S numStr](s S) string { return s.String() }

func Keys[S interface {
	comparable
	fmt.Stringer
}](m map[S]int) int {
	n := 0
	for k := range m {
		n += len(k.String())
	}
	return n
}
