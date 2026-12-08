// negativeConstCast_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

// A beyond-int32 native-int constant is emitted `static readonly` with an unchecked cast. A NEGATIVE one read
// `unchecked((nint)-9223372036854775808)`, CS0075 (json-iterator v1.1.12's `const minInt = -maxInt - 1`,
// extra/fuzzy_decoder.go; lane H 2026-12-05). A constant of a NAMED type over int took no cast at all, so its long
// literal had no conversion to the wrapper: CS0266, positive or negative.

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestBeyondInt32ConstantsCastAsCSharpAllows(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

const maxInt = int(^uint(0) >> 1)

const minInt = -maxInt - 1

type Native int

const minNative = Native(-maxInt - 1)

const bigNative Native = 1 << 40

const negNative Native = -3

type Big int64

const minBig Big = -1 << 63

func main() {
	const localMin = -maxInt - 1

	fmt.Println(minInt, minNative, bigNative, negNative, minBig, localMin)
}
`)

	out := convertFieldAccessModule(t, root)
	cs := readGenerated(t, filepath.Join(out, "main.cs"))

	for _, want := range []string{
		"unchecked((nint)(-9223372036854775808));",                              // package-level, parenthesized
		"localMin = /* -maxInt - 1 */ unchecked((nint)(-9223372036854775808));", // local
		"unchecked((Native)(-9223372036854775808));",                            // named int, negative
		"unchecked((Native)1099511627776);",                                     // named int, positive beyond int32
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want %q:\n%s", want, cs)
		}
	}

	if strings.Contains(cs, ")-9223372036854775808") {
		t.Errorf("a negative cast operand must be parenthesized (CS0075):\n%s", cs)
	}

	// Controls: an int-range named int keeps its plain literal, and a named int64 binds its long literal directly.
	for _, want := range []string{"Native negNative => -3;", "Big minBig => /* -1 << 63 */ -9223372036854775808;"} {
		if !strings.Contains(cs, want) {
			t.Errorf("control: want %q:\n%s", want, cs)
		}
	}
}
