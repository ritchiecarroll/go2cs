// noEscapeIdentity_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards normalizeNoEscapeIdentitiesInLoad: the body that hides a pointer from Go's escape analysis emits what
// returning the pointer emits. The behavioral row UnsafeWordHeaders compares the values with Go.

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestTheBodyThatHidesAPointerEmitsThePointer(t *testing.T) {
	const prologue = `package main

import "unsafe"

type rec struct {
	next *rec
}

func main() {}

`

	emission := func(text string) string {
		return readGenerated(t, filepath.Join(convertKnownIssueModule(t, "hide", map[string]string{"main.go": prologue + text}), "main.cs"))
	}

	// Each pair is the hiding spelling and the plain one.
	for _, pair := range [][2]string{
		{"func f(p unsafe.Pointer) unsafe.Pointer {\n\tx := uintptr(p)\n\treturn unsafe.Pointer(x ^ 0)\n}", "func f(p unsafe.Pointer) unsafe.Pointer {\n\treturn p\n}"},
		{"func f(p unsafe.Pointer) unsafe.Pointer {\n\tx := uintptr(p)\n\treturn (unsafe.Pointer)((x ^ 0x0))\n}", "func f(p unsafe.Pointer) unsafe.Pointer {\n\treturn p\n}"},
		{"func f(p *rec) *rec {\n\tx := uintptr(unsafe.Pointer(p))\n\treturn (*rec)(unsafe.Pointer(x ^ 0))\n}", "func f(p *rec) *rec {\n\treturn (*rec)(unsafe.Pointer(p))\n}"},
		{"func f[T any](p *T) *T {\n\tx := uintptr(unsafe.Pointer(p))\n\treturn (*T)(unsafe.Pointer(x ^ 0))\n}", "func f[T any](p *T) *T {\n\treturn (*T)(unsafe.Pointer(p))\n}"},
	} {
		if hiding, plain := emission(pair[0]), emission(pair[1]); hiding != plain {
			t.Errorf("%s emits\n%s\nwant, as %s,\n%s", pair[0], hiding, pair[1], plain)
		}
	}

	// These do arithmetic, or are numbers in Go too.
	for _, text := range []string{
		"func f(p unsafe.Pointer) unsafe.Pointer {\n\tx := uintptr(p)\n\treturn unsafe.Pointer(x ^ 1)\n}",
		"func f(p unsafe.Pointer) uintptr {\n\tx := uintptr(p)\n\treturn uintptr(x ^ 0)\n}",
		"func f(p uintptr) unsafe.Pointer {\n\tx := uintptr(p)\n\treturn unsafe.Pointer(x ^ 0)\n}",
	} {
		if text := emission(text); !strings.Contains(text, "x ^ ") {
			t.Errorf("the arithmetic is gone:\n%s", text)
		}
	}
}
