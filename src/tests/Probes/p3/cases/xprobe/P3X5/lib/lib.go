package lib

import (
	"fmt"
	"unsafe"
)

// FromBits reads an S out of other memory.
func FromBits[S fmt.Stringer](s S, v int64) string {
	t := *(*S)(unsafe.Pointer(&v))
	return s.String() + ":" + t.String()
}

// DotLess is Size without the method call.
func Round[S fmt.Stringer](s S) string {
	t := *(*S)(unsafe.Pointer(&s))
	return s.String() + ":" + t.String()
}
