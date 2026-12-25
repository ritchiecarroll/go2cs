package def

import (
	"unsafe"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(unsafe.Pointer) *Loc, m map[Key]unsafe.Pointer) int
}
