// Package util is imported by lib alone.
package util

import (
	"fmt"
	"unsafe"

	"go2cs/P3W1/lib/util/deep"
)

func Size[T any](v T) uintptr { return unsafe.Sizeof(v) }

func DeepSize[T any](v T) uintptr { return deep.Size(v) }

func PtrSize[P any](p *P) uintptr { return unsafe.Sizeof(*p) }

func Show[T fmt.Stringer](v T) string { return deep.Show(v) + "!" }

func Kind[T any](v T) string { return deep.Kind(v) }

func Twice[T fmt.Stringer](v T) string { return v.String() + v.String() }
