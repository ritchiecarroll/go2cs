package main

import (
	"fmt"
	"math"
	"unsafe"
)

func try(n string, f func()) {
	defer func() { fmt.Println(n, recover()) }()
	f()
}

func main() {
	neg, big := -1, uint64(math.MaxUint64)
	const m = ^uintptr(0)
	last := (*byte)(unsafe.Pointer(m))
	try("s nil", func() { _ = unsafe.Slice((*int)(nil), 1) })
	try("s neg", func() { _ = unsafe.Slice(new(byte), neg) })
	try("s big", func() { _ = unsafe.Slice(new(byte), big) })
	try("s size", func() { _ = unsafe.Slice(new(uint64), m/8) })
	try("s size1", func() { _ = unsafe.Slice(new(uint64), m/8+1) })
	try("s last1", func() { _ = unsafe.Slice(last, 1) })
	try("s last2", func() { _ = unsafe.Slice(last, 2) })
	try("t nil", func() { _ = unsafe.String(nil, 1) })
	try("t neg", func() { _ = unsafe.String(new(byte), neg) })
	try("t big", func() { _ = unsafe.String(new(byte), big) })
	try("t last1", func() { _ = unsafe.String(last, 1) })
	try("t last2", func() { _ = unsafe.String(last, 2) })
}
