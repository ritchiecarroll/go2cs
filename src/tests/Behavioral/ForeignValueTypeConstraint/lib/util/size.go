package util

import "unsafe"

func size[T any](v T) uintptr { return unsafe.Sizeof(v) }
