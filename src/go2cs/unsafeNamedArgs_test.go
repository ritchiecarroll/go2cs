// unsafeNamedArgs_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the casts of an argument whose type Go declares, in a call of unsafe.Slice, SliceData, String or Add
// (castUnsafeBuiltinArgs). The behavioral row UnsafeSliceDataAliasing runs the same shapes.

package main

import (
	"strings"
	"testing"
)

func TestAnUnsafeFunctionTakesANamedTypeAsItsUnderlyingType(t *testing.T) {
	mainCs := convertTypeParamArrayProbe(t, "unsafenamed", `package main

import "unsafe"

type units []uint16
type size int
type ptr *byte

func lengths[N ~int | ~uint8](p *byte, n N) []byte { return unsafe.Slice(p, n) }

func main() {
	d := units{1, 2}
	p := unsafe.SliceData(d)
	n := size(2)
	b := []byte("hi")
	var q ptr = &b[0]
	println(*p, len(unsafe.Slice(p, n)), unsafe.String(q, n), len(unsafe.Slice(q, 1)), len(lengths(&b[0], n)))
	println(*(*byte)(unsafe.Add(unsafe.Pointer(&b[0]), n-1)), *unsafe.SliceData(b), len(unsafe.Slice(p, 1)))
}
`)

	for _, want := range []string{
		"SliceData((slice<uint16>)(d))",
		"Slice(p, (nint)(n))",
		// The pointer of String is no generic parameter, so C# converts the wrapper by itself.
		"String(q, (nint)(n))",
		"Slice((ж<byte>)(q), 1)",
		"Slice(p, (nint)builtin.ConvertToUInt64<N>(n))",
		// An unnamed type says all there is to say.
		"SliceData(b)",
		"Slice(p, 1)",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("expected %q in the emission:\n%s", want, mainCs)
		}
	}
}
