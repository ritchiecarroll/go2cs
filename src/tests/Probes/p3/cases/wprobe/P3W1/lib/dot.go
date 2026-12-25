package lib

import (
	"fmt"
	. "unsafe"
)

// DotSize asks through a dot import.
func DotSize[S fmt.Stringer](s S) string { return fmt.Sprint(s.String(), Sizeof(s), Alignof(s)) }

func DotBits[S fmt.Stringer](s S) string { return fmt.Sprint(s.String(), *(*int64)(Pointer(&s))) }
