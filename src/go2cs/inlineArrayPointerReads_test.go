// inlineArrayPointerReads_test.go - Gbtc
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

// A type whose array's address, element's address or slice the package makes a pointer to an array from keeps its arrays
// outside, whether the two are one expression or the value is kept or passed between them. The forms that need no array
// behind the pointer keep it inline.
func TestInlineArrayAdmissionKeepsOutAnArrayPointer(t *testing.T) {
	const fixture = `package lib

import (
	"strings"
	"unsafe"
)

type rec struct {
	Id uint32
	A  [4]uint32
}

type view struct{ x, y uint32 }

func at(p unsafe.Pointer) *rec { return (*rec)(p) }

func door(p unsafe.Pointer) *[4]uint32 { DOOR }

func numbers(p uintptr) unsafe.Pointer { NUMBER }

func words(s []uint32) *[4]uint32 { WORDS }

func use(rs []rec, r *rec) any { USE }

var _ = strings.ToLower
`

	const pointerDoor, numberDoor, sliceDoor = "return (*[4]uint32)(p)", "return unsafe.Pointer(p)", "return (*[4]uint32)(s)"

	for _, test := range []struct {
		name, door, number, words, use string
		want                           string // what the warning says, or "" where the type stays inline
	}{
		{"an element's field, at once", "", "", "", "return (*[4]uint32)(unsafe.Pointer(&rs[1].A))", "(*[N]T)(unsafe.Pointer(&x.f)), at lib.go:"},
		{"a variable's field, at once", "", "", "", "p := (*[4]uint32)(unsafe.Pointer(&r.A)); return *p", "(*[N]T)(unsafe.Pointer(&x.f)), at lib.go:"},
		{"an array of another type", "", "", "", "p := (*[16]byte)(unsafe.Pointer(&r.A)); return p[0]", "(*[N]T)(unsafe.Pointer(&x.f)), at lib.go:"},
		{"an element, at once", "", "", "", "return (*[2]uint32)(unsafe.Pointer(&r.A[2]))", "(*[N]T)(unsafe.Pointer(&x.f)), at lib.go:"},
		{"moved, at once", "", "", "", "return (*[2]uint32)(unsafe.Add(unsafe.Pointer(&r.A), 4))", "(*[N]T)(unsafe.Pointer(&x.f)), at lib.go:"},
		{"a slice, at once", "", "", "", "return (*[2]uint32)(r.A[1:])", "(*[N]T)(x.f[:]), at lib.go:"},
		{"a pointer passed", pointerDoor, "", "", "return door(unsafe.Pointer(&r.A))", "its address (unsafe.Pointer(&x.f)), which the package makes a pointer to an array from at lib.go:"},
		{"a pointer kept", pointerDoor, "", "", "p := unsafe.Pointer(&r.A); return p", "its address (unsafe.Pointer(&x.f)), which"},
		{"an element's pointer passed", pointerDoor, "", "", "return door(unsafe.Pointer(&r.A[0]))", "an element's address (&x.f[i]), which"},
		{"an element's address kept", pointerDoor, "", "", "p := &r.A[1]; return p", "an element's address (&x.f[i]), which"},
		{"a number passed", pointerDoor, numberDoor, "", "return door(numbers(uintptr(unsafe.Pointer(&r.A))))", "its address (unsafe.Pointer(&x.f)), which"},
		{"a slice passed", "", "", sliceDoor, "return words(r.A[:])", "sliced (x.f[:]), which"},
		{"a slice's first element", pointerDoor, "", "", "s := r.A[:]; return door(unsafe.Pointer(&s[0]))", "sliced (x.f[:]), which"},

		{"no pointer to an array", "", "", "", "s := r.A[1:]; return []any{s, &r.A[2], unsafe.Pointer(&r.A)}", ""},
		{"a pointer to a struct, read at once", pointerDoor, "", "", "return *(*view)(unsafe.Pointer(&r.A))", ""},
		{"an element's address read at once", pointerDoor, "", "", "return *(&r.A[1]) + r.A[2]", ""},
		{"compared", pointerDoor, "", sliceDoor, "return unsafe.Pointer(&r.A) == nil", ""},
		{"copied from a slice", pointerDoor, "", sliceDoor, "return append([]uint32(nil), r.A[:]...)", ""},
		{"copied into", pointerDoor, "", sliceDoor, "return copy(r.A[:], r.A[2:])", ""},
		{"a slice of another element", "", "", "return (*[4]uint32)(s)", "return unsafe.Slice((*byte)(unsafe.Pointer(&r.A)), 16)", ""},
		{"sliced at once", "", "", "", "return (*[1 << 20]uint32)(unsafe.Pointer(&r.A[0]))[:2:2]", ""},
		{"only sliced", "", "", "", "p := (*[0xffff]uint32)(unsafe.Pointer(&r.A[0])); return p[1:3]", ""},
		{"a copy through the pointer", "v := *(*[4]uint32)(p); return &v", "", "", "return door(unsafe.Pointer(&r.A))", ""},
		{"an element through the pointer", "(*[4]uint32)(p)[1] = 2; return nil", "", "", "return door(unsafe.Pointer(&r.A))", ""},
	} {
		or := func(body string, none string) string {
			if body == "" {
				return none
			}

			return body
		}

		source := strings.NewReplacer("DOOR", or(test.door, "return nil"), "NUMBER", or(test.number, "return nil"), "WORDS", or(test.words, "return nil"), "USE", test.use).Replace(fixture)
		a, _ := admitFixture(t, "", Options{}, [2]string{"lib.go", source})

		if test.want == "" {
			if got := admittedKeys(a); !strings.Contains(got, "example.com/lib.rec") || len(a.warnings) != 0 {
				t.Errorf("%s: admitted %q, warnings %v, want rec inline", test.name, got, a.warnings)
			}

			continue
		}

		if len(a.warnings) != 1 || !strings.Contains(a.warnings[0].text, "keeps array<T> storage: field A is") || !strings.Contains(a.warnings[0].text, test.want) {
			t.Errorf("%s: warnings %v, want one that says %q", test.name, a.warnings, test.want)
		}
	}
}
