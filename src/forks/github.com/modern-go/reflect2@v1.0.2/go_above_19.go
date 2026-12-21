// Changed by the go2cs authors in 2026 for the go2cs project, under the Apache License 2.0 (LICENSE):
// the makemap linkname and makeMapWithSize are removed. See FORK.md.

//+build go1.9

package reflect2

import (
	"unsafe"
)

//go:linkname resolveTypeOff reflect.resolveTypeOff
func resolveTypeOff(rtype unsafe.Pointer, off int32) unsafe.Pointer

// go2cs fork: makemap and makeMapWithSize are gone; UnsafeMakeMap uses reflect.MakeMapWithSize.
