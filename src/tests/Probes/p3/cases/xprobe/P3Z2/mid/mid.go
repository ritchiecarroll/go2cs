// Package mid hands its witnessed type parameters on to lib.
package mid

import (
	"fmt"
	"unsafe"

	"go2cs/P3Z2/lib"
)

func Report[S fmt.Stringer](s S) string {
	_ = lib.Size(s)
	return lib.Name(s) + lib.Ext(s) + lib.Kind(s)
}

func Echo[S fmt.Stringer](s S) S { _ = lib.Size(s); return lib.Id(s) }

// Own reads the memory itself.
func Own[S fmt.Stringer](s S) string { return fmt.Sprint(unsafe.Sizeof(s), lib.Name(s)) }

// Both hands two type parameters on.
func Both[A, B fmt.Stringer](a A, b B) string { _ = lib.Size(a); return lib.Name(a) + lib.Name(b) }
