// heldArraySlices_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards sliceHeldArraysThroughTheirPointers: which slices of a struct's array name the array's place, and that every other
// slice is emitted as it is written. The behavioral row StructFromFieldSlice compares the values with Go.

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestASliceOfAStructsArrayNamesItsPlaceWhereTheStructIsFoundFromIt(t *testing.T) {
	const prologue = `package main

import "unsafe"

var _ unsafe.Pointer

type T struct {
	arr  [4]int
	rows [2][3]int8
	name string
}

type other struct {
	arr  [4]int
	name string
}

func main() {}

`
	const fromElement = "func of(s []int) *T { return (*T)(unsafe.Pointer(&s[0])) }\n"

	cases := []struct{ name, source, want string }{
		{"a field", fromElement + `func f(t *T) []int { return t.arr[:] }`, ".inItsPlace().slice()"},
		{"a field with bounds", fromElement + `func f(t *T) []int { return t.arr[1:3] }`, ".inItsPlace().slice(1, 3)"},
		{"a local", fromElement + `func f() []int { var t T; return t.arr[:] }`, ".inItsPlace().slice()"},
		{"a pointer to one", fromElement + `func f(p *[4]int) []int { return p[:] }`, "p.inItsPlace().slice()"},
		{"its dereference", fromElement + `func f(p *[4]int) []int { return (*p)[1:] }`, "p.inItsPlace().slice(1)"},
		{"a pointer from elsewhere", "func of(p unsafe.Pointer) *T { return (*T)(p) }\n" + `func f(t *T) []int8 { return t.rows[1][:] }`, ".inItsPlace().slice()"},
		{"converted to its own type", fromElement + `func f(t *T) []int { return (*[4]int)(unsafe.Pointer(&t.arr))[:2] }`, ".inItsPlace()).slice(0, 2)"},
		{"converted from an element", fromElement + `func f(t *T) []int { return (*[2]int)(unsafe.Pointer(&t.arr[0]))[:] }`, ".inItsPlace().slice()"},
		{"converted from another element", fromElement + `func f(s []int) []int { return (*[2]int)(unsafe.Pointer(&s[0]))[:] }`, ""},
		{"converted from an unsafe.Pointer", fromElement + `func f(p unsafe.Pointer) []int { return (*[4]int)(p)[:] }`, ""},
		{"a variable converted from an unsafe.Pointer", fromElement + `func f(p unsafe.Pointer) []int { q := (*[4]int)(p); return q[:] }`, ""},
		{"and given another value", fromElement + `func f(p unsafe.Pointer, t *T) []int { q := (*[4]int)(p); if t != nil { q = &t.arr }; return q[:] }`, "q.inItsPlace().slice()"},
		{"a variable converted from a pointer", fromElement + `func f(t *T) []int { q := (*[4]int)(unsafe.Pointer(&t.arr)); return q[:] }`, "q.inItsPlace().slice()"},
		{"no struct is found", `func f(t *T) []int { return t.arr[:] }`, ""},
		{"another struct", fromElement + `func f(o *other) []int { return o.arr[:] }`, ""},
		{"an element of another type", fromElement + `func f(t *T) []int8 { return t.rows[1][:] }`, ""},
		{"an array of another type", fromElement + `func f(p *[5]int) []int { return p[:] }`, ""},
		{"copied, cleared and appended", fromElement + `func f(t *T, b []int) []int { copy(b, t.arr[:]); clear(t.arr[1:]); return append(b, t.arr[:len(t.arr[:])]...) }`, ""},
		{"appended to", fromElement + `func f(t *T) []int { return append(t.arr[:0], 1) }`, ".inItsPlace().slice(0, 0)"},
		{"ranged over and a string", fromElement + `func f(t *T, l *letters) string { for range t.arr[:] { clear(t.arr[:]) }; return string(l.b[:]) }

type letters struct{ b [4]byte }

func lettersOf(s []byte) *letters { return (*letters)(unsafe.Pointer(&s[0])) }`, ""},
		{"an array alone", fromElement + `func f() []int { var a [4]int; return a[:] }`, ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			generated := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "held", map[string]string{"main.go": prologue + c.source}), "main.cs"))

			if c.want == "" && strings.Contains(generated, "inItsPlace") || !strings.Contains(generated, c.want) {
				t.Errorf("want %q in\n%s", c.want, generated)
			}
		})
	}
}

// Every package that the map keeps would be held with its syntax and types, in `-stdlib` the whole library once for each package.
func TestTheStructsFoundFromASliceAreKeptForOneLoad(t *testing.T) {
	for _, module := range []string{"first", "second"} {
		convertKnownIssueModule(t, module, map[string]string{"main.go": "package main\n\nimport \"unsafe\"\n\nvar _ unsafe.Pointer\n\nfunc main() {}\n"})

		for pkg := range packageHeldArrayOwners {
			if strings.HasPrefix(pkg.PkgPath, "example.com/") && pkg.PkgPath != "example.com/"+module {
				t.Errorf("%s is kept after the conversion of %s", pkg.PkgPath, module)
			}
		}
	}

	if len(packageHeldArrayOwners) == 0 {
		t.Error("no package is kept for its own load")
	}
}
