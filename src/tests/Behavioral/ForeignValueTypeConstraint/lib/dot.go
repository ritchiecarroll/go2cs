package lib

import (
	"fmt"
	. "unsafe"
)

// DotSize names package unsafe's functions through a dot import, From reads S out of a number's memory.
func DotSize[S fmt.Stringer](s S) string {
	return fmt.Sprint(s.String(), Sizeof(s), Alignof(s), (Alignof)(s))
}

func From[S fmt.Stringer](n int64) string { v := n; s := *(*S)(Pointer(&v)); return s.String() }
