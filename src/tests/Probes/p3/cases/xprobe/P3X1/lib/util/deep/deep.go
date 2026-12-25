// Package deep is imported by util alone.
package deep

import (
	"fmt"
	"unsafe"
)

func Size[T any](v T) uintptr { return unsafe.Sizeof(v) }

// Show agrees: it only passes the value on.
func Show[T fmt.Stringer](v T) string { return "<" + v.String() + ">" }

// Kind tells the value from the interface.
func Kind[T any](v T) string { return fmt.Sprintf("%T", []T{v}) }
