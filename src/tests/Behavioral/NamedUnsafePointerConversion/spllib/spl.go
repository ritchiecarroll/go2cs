// Package spl declares a defined type over unsafe.Pointer for another package to convert to.
package spl

import "unsafe"

// Ptr is a defined type whose underlying type is unsafe.Pointer.
type Ptr unsafe.Pointer

var kept [2]Ptr

// ReadInt reads the int a Ptr points at, plus add.
func ReadInt(p Ptr, add int) int {
	return *(*int)(unsafe.Pointer(p)) + add
}

// Keep holds p in slot as the only reference to what it points at; ReadKept reads it back.
func Keep(slot int, p Ptr) { kept[slot] = p }

func ReadKept(slot int) int { return ReadInt(kept[slot], 0) }
