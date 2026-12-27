// elementPlace_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"strings"
	"testing"
)

// TestNumberAtAnElementPlace pins which dereferences elementPlace.go takes: a plain number, read or written in place, at an
// offset from an element of a slice or an array of plain numbers. Every control lacks one of the three and keeps its pointers.
func TestNumberAtAnElementPlace(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertErasedFixture(t, "place", `package main

import (
	"fmt"
	"unsafe"
)

type word uint32
type octets []byte
type pair struct{ a, b uint16 }

func sum(b []byte, i int) uint32 {
	return *(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + uintptr(i)))
}
func less(b []byte) uint32 {
	return *(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[8])) - 4))
}
func added(b []byte, n int64) uint32 {
	return *(*uint32)(unsafe.Add(unsafe.Pointer(&b[1]), n))
}
func stored(a *[4]uint64) {
	var l [4]uint16
	*(*uint32)(unsafe.Add(unsafe.Pointer(&l[0]), 4)) |= 7
	fmt.Println(l, a[0])
}

func noOffset(b []byte) uint32       { return *(*uint32)(unsafe.Pointer(&b[0])) }
func kept(b []byte) *uint32          { return (*uint32)(unsafe.Add(unsafe.Pointer(&b[0]), 4)) }
func address(b []byte) *uint32       { return &*(*uint32)(unsafe.Add(unsafe.Pointer(&b[0]), 4)) }
func ofAStruct(b []byte) uint16      { return (*pair)(unsafe.Add(unsafe.Pointer(&b[0]), 4)).b }
func whole(b []byte) pair            { return *(*pair)(unsafe.Add(unsafe.Pointer(&b[0]), 4)) }
func definedNumber(b []byte) word    { return *(*word)(unsafe.Add(unsafe.Pointer(&b[0]), 4)) }
func definedSlice(b octets) uint32   { return *(*uint32)(unsafe.Add(unsafe.Pointer(&b[0]), 4)) }
func pointers(b []*int) uintptr      { return *(*uintptr)(unsafe.Add(unsafe.Pointer(&b[0]), 8)) }
func throughArray(a *[8]byte) uint32 { return *(*uint32)(unsafe.Add(unsafe.Pointer(&a[0]), 4)) }
func rounded(b []byte) uint32        { return *(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[4])) &^ 3)) }
func ofPointer(p unsafe.Pointer) uint32 { return *(*uint32)(unsafe.Add(p, 4)) }

func main() {
	b := make([]byte, 32)
	var a [4]uint64
	var c [8]byte
	stored(&a)
	fmt.Println(sum(b, 4), less(b), added(b, 3), noOffset(b), *kept(b), *address(b), ofAStruct(b), whole(b), definedNumber(b),
		definedSlice(b), throughArray(&c), rounded(b) == 0, ofPointer(unsafe.Pointer(&b[0])), pointers(make([]*int, 2)))
}
`)

	body := func(name string) string {
		for _, line := range strings.Split(mainCs, "\n") {
			if strings.Contains(line, " "+name+"(") && strings.HasSuffix(line, "}") {
				return line
			}
		}

		return emittedFunctionBody(t, mainCs, name)
	}

	for _, arm := range []struct{ function, want string }{
		{"sum", "@unsafe.At<byte, uint32>(b, 0, (uintptr)i)"},
		{"less", "@unsafe.At<byte, uint32>(b, 8, (uintptr)0 - 4)"},
		{"added", "@unsafe.At<byte, uint32>(b, 1, (nint)(n))"},
		{"stored", "@unsafe.At<uint16, uint32>(l, 0, 4) |= 7"},
	} {
		if text := body(arm.function); !strings.Contains(text, arm.want) {
			t.Errorf("%s: want %q, got:\n%s", arm.function, arm.want, text)
		}
	}

	for _, control := range []string{"noOffset", "kept", "address", "ofAStruct", "whole", "definedNumber", "definedSlice", "pointers", "throughArray", "rounded", "ofPointer"} {
		if text := body(control); strings.Contains(text, "@unsafe.At<") {
			t.Errorf("%s: this form keeps its pointers, got:\n%s", control, text)
		}
	}
}
