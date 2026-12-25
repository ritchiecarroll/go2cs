package lib

import (
	"fmt"
	"unsafe"
)

// Key is a constraint with a method and comparison.
type Key interface {
	comparable
	String() string
}

// Tag is lib's own value type.
type Tag int

func (t Tag) String() string { return fmt.Sprint("tag", int(t)) }

// Size reads the memory of its value, so a caller's type parameter is witnessed.
func Size[S fmt.Stringer](s S) string { return fmt.Sprint(unsafe.Sizeof(s)) }

func Name[S fmt.Stringer](s S) string { return "<" + s.String() + ">" }

func Kind[S fmt.Stringer](s S) string { return fmt.Sprintf("%T/%v", s, s.String()) }

func Extra[S fmt.Stringer](s S) string {
	if e, ok := any(s).(interface{ Extra() int }); ok {
		return fmt.Sprint(s.String(), "+", e.Extra())
	}

	return s.String() + "+none"
}

func Id[S fmt.Stringer](s S) S {
	if any(s) != nil {
		_ = s.String()
	}

	return s
}

func Same[S Key](a, b S) bool { return a == b && a.String() == b.String() }

func Pair[A, B fmt.Stringer](a A, b B) string { return a.String() + "&" + b.String() }

func Each[S fmt.Stringer](ss []S, f func(S) string) string {
	out := ""

	for _, s := range ss {
		out += f(s) + s.String() + ";"
	}

	return out
}
