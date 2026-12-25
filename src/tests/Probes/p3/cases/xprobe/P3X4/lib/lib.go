package lib

import (
	"fmt"
	"unsafe"
)

// Size reads the memory of its value; Name only calls its method.
func Size[S fmt.Stringer](s S) string { return fmt.Sprint(s.String(), ":", unsafe.Sizeof(s)) }

func Name[S fmt.Stringer](s S) string { return "<" + s.String() + ">" }
