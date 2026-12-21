// Package spl declares a defined type over unsafe.Pointer for another package to convert to.
package spl

import (
	"bytes"
	"sync/atomic"
	"unsafe"
)

// Ptr is a defined type whose underlying type is unsafe.Pointer.
type Ptr unsafe.Pointer

var kept [2]Ptr

type secret struct{ v int }

// P is an exported defined pointer type over an unexported element.
type P *secret

func NewP(v int) P { return &secret{v: v} }

func GetP(p P) int { return p.v }

// R is a defined pointer type over a type from a package its importer need not import.
type R *bytes.Buffer

func NewR(s string) R { return bytes.NewBufferString(s) }

func LenR(r R) int { return (*bytes.Buffer)(r).Len() }

// ReadInt reads the int a Ptr points at, plus add.
func ReadInt(p Ptr, add int) int {
	return *(*int)(unsafe.Pointer(p)) + add
}

// Keep holds p in slot as the only reference to what it points at; ReadKept reads it back.
func Keep(slot int, p Ptr) { kept[slot] = p }

func ReadKept(slot int) int { return ReadInt(kept[slot], 0) }

// LoadPtr loads the pointer at ptr into dst, as protobuf's Export.AtomicLoadPointer does.
func LoadPtr(ptr Ptr, dst Ptr) {
	*(*unsafe.Pointer)(unsafe.Pointer(dst)) = atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(ptr)))
}

// InitPtr sets *ptr = *dst when *ptr is nil, and *dst = *ptr otherwise (Export.AtomicInitializePointer).
func InitPtr(ptr Ptr, dst Ptr) {
	if !atomic.CompareAndSwapPointer((*unsafe.Pointer)(ptr), unsafe.Pointer(nil), *(*unsafe.Pointer)(dst)) {
		*(*unsafe.Pointer)(unsafe.Pointer(dst)) = atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(ptr)))
	}
}
