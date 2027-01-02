// typedConstBoxing_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards which constants take a cast when they box into an `any` (untypedConstBoxCast, J631). A constant declared in
// C# at Go's own type, `const nint col = 30;`, boxes as that type with no cast: `fmt.Println(col)`. The cast stays
// wherever C# would box another type without it: a bare literal (a System.Int32), a constant whose C# declaration is a
// golib Untyped* wrapper, and arithmetic over constants, whose C# type the converter does not follow.

package main

import (
	"strings"
	"testing"
)

func TestATypedConstantNameBoxesWithNoCast(t *testing.T) {
	mainCs := convertTypeParamArrayProbe(t, "typedconstbox", `package main

import "fmt"

const width = 80
const Depth int = 4

func main() {
	const col = 30
	const ratio = 2.5
	const mark = 'x'
	const z = 2i
	const typed int = 7
	fmt.Println(col, ratio, mark, z)
	fmt.Println(typed, (typed), Depth)
	var held any = col
	list := []any{col, typed}
	byKey := map[any]any{typed: col}
	fmt.Println(held, list, byKey)
	fmt.Println(width, 30)
	fmt.Println(typed+1, -typed)
}
`)

	for _, want := range []string{
		"const nint col = 30;",
		"const nint typed = 7;",
		"fmt.Println(col, ratio, mark, z);",
		"fmt.Println(typed, (typed), Depth);",
		"any held = col;",
		"slice<any>([col, typed])",
		"{[typed] = col}",
		// These box another type without the cast.
		"fmt.Println((nint)(width), (nint)30);",
		"(nint)(typed + 1)",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("expected %q in the emission:\n%s", want, mainCs)
		}
	}

	for _, gone := range []string{"(nint)(col)", "(nint)(typed)", "(nint)(Depth)", "(float64)(ratio)", "(int32)(mark)", "(complex128)(z)"} {
		if strings.Contains(mainCs, gone) {
			t.Errorf("a constant declared at its own type still takes the cast %q:\n%s", gone, mainCs)
		}
	}
}
