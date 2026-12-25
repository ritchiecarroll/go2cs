// Package mid hands its witnessed type parameter on to lib.
package mid

import (
	"fmt"

	"go2cs/P3Z1/lib"
)

func Report[S fmt.Stringer](s S) string { _ = lib.Size(s); return lib.Name(s) }

func Kind[S fmt.Stringer](s S) string { _ = lib.Size(s); return lib.Kind(s) }

func Extra[S fmt.Stringer](s S) string { _ = lib.Size(s); return lib.Extra(s) }

func Echo[S fmt.Stringer](s S) S { _ = lib.Size(s); return lib.Id(s) }

func Twice[S fmt.Stringer](s S) string { _ = lib.Size(s); return lib.Name(lib.Id(s)) + lib.Name[S](s) }

func Later[S fmt.Stringer](s S) func() string {
	_ = lib.Size(s)

	return func() string { return lib.Name(s) }
}

func Deferred[S fmt.Stringer](s S) (out string) {
	_ = lib.Size(s)

	defer func() { out += lib.Name(s) }()

	return "d"
}

func Mix[S fmt.Stringer](s S) string {
	_ = lib.Size(s)
	return lib.Pair(s, lib.Tag(3)) + lib.Pair(lib.Tag(4), s)
}

func Same[S lib.Key](a, b S) string { _ = lib.Size(a); return fmt.Sprint(lib.Same(a, b)) }

// Holder keeps a value of its type parameter.
type Holder[S fmt.Stringer] struct{ V S }

func (h Holder[S]) Show() string { return lib.Name(h.V) }

func Hold[S fmt.Stringer](s S) string { _ = lib.Size(s); return Holder[S]{V: s}.Show() }
