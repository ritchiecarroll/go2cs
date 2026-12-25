// Package lib exports aliases of unnamed types, and its own types called like the runtime library's.
package lib

import "unsafe"

type None = struct{}
type Any = any
type Err = error
type Str = string
type Bytes = []byte
type Set = map[string]struct{}
type Done = chan struct{}
type Make = func() struct{}
type Ptr = *struct{}
type Two = [2]struct{}
type Rune = rune
type Cx = complex128
type Up = unsafe.Pointer
type Word = uintptr

// lib's own types with reserved names.
type EmptyStruct struct{ N int }
type ES = EmptyStruct
type slice struct{ L int }
type Slice = slice
type Keys[K comparable] map[K]None

func (k Keys[K]) Add(key K) Keys[K] { k[key] = None{}; return k }

func NewSlice(n int) Slice { return slice{n} }
func Fail(s Str) Err       { return failure(s) }

type failure string

func (f failure) Error() string { return string(f) }
