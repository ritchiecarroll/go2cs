// foreignGenericValueCall_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestForeignValueCallReadsTheWholeBody: a call that gives another package's constrained generic a value C# cannot make
// implement the constraint names the interface only where the callee's body cannot tell the two apart. A body that asks
// package unsafe about the value, itself or through another generic, can: its own package gives it a witness, and the
// value keeps its type. A body that hands the value to a package the program does not import is read as well. A package
// between the two, whose S has a witness of its own, hands lib.Name the interface.
func TestForeignValueCallReadsTheWholeBody(t *testing.T) {
	dir := convertKnownIssueModule(t, "fvu", map[string]string{
		"util/util.go": `package util

import "unsafe"

func Same[T comparable](a, b T) bool { return a == b }

func Size[T any](v T) uintptr { return unsafe.Sizeof(v) }
`,
		"lib/lib.go": `package lib

import (
	"unsafe"
	. "unsafe"

	"example.com/fvu/util"
)

type Keyed interface {
	comparable
	String() string
}

func SameUtil[K Keyed](a, b K) bool { return util.Same(a, b) && a.String() != "" }

func SizeUtil[K Keyed](k K) uintptr { _ = k.String(); return util.Size(k) }

func Size[K Keyed](k K) uintptr { _ = k.String(); return unsafe.Sizeof(k) }

func Bits[K Keyed](k K) int64 { _ = k.String(); return *(*int64)((unsafe.Pointer)(&k)) }

func Data[K Keyed](ks ...K) int64 { _ = ks[0].String(); return *(*int64)(unsafe.Pointer(unsafe.SliceData(ks))) }

func Dotted[K Keyed](k K) uintptr { _ = k.String(); return Sizeof(k) }

func From[K Keyed](n int64) string { v := n; k := *(*K)(unsafe.Pointer(&v)); return k.String() }

func Name[K Keyed](k K) string { return k.String() }

func Counted[K Keyed](k K) uintptr { n := len(k.String()); return unsafe.Sizeof(n) + uintptr(*(*int)(unsafe.Pointer(&n))) }
`,
		"main.go": `package main

import (
	"time"

	"example.com/fvu/lib"
	"example.com/fvu/mid"
)

func main() {
	println(lib.SameUtil(time.Second, time.Hour))
	println(lib.SizeUtil(time.Second), lib.Size(time.Second), lib.Bits(time.Second), lib.Data(time.Second))
	println(lib.Counted(time.Second))
	println(lib.Dotted(time.Second), lib.From[time.Duration](7), mid.Report(time.Second))
}
`,
		"mid/mid.go": `package mid

import "example.com/fvu/lib"

func Report[K lib.Keyed](k K) string { println(lib.Size(k)); return lib.Name(k) }
`,
	})

	emitted := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, want := range []string{
		"lib.SameUtil<lib.Keyed>(new time_DurationᴠKeyed(time.Second), new time_DurationᴠKeyed(time.Hour))",
		"lib.SizeUtil<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Size<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Bits<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Data<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second)",
		"lib.Dotted<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second)",
		"lib.From<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(7)",
		"lib.Counted<lib.Keyed>(new time_DurationᴠKeyed(time.Second))",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("the emission lacks %s:\n%s", want, emitted)
		}
	}
	if want, middle := "lib.Name<lib.Keyed>(((any)(k).OrTypedNilOf())?._<lib.Keyed>())", readGenerated(t, filepath.Join(dir, "mid", "mid.cs")); !strings.Contains(middle, want) {
		t.Errorf("mid's emission lacks %s:\n%s", want, middle)
	}
}
