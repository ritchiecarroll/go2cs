// methodExprInPlaceType_test.go - Gbtc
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

// TestAMethodExpressionDeclaresItsInPlaceType guards the operand of a method expression that is a type written in place:
// its lift is declared, and the delegate names it (convSelectorExpr). Without the declaration the delegate held Go's text
// and the package was refused; a struct's embedded method was cast from a group that holds no such overload (CS0123).
// Behavioral MethodExprInPlaceType runs the shapes against Go.
func TestAMethodExpressionDeclaresItsInPlaceType(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertErasedFixture(t, "methodexprinplace", `package main

import "time"

type num int

func (n num) twice() int { return int(n) * 2 }
func (n *num) add(d int) { *n += num(d) }

func get[T any](x interface{ Get() T }) T { return interface{ Get() T }.Get(x) }

func main() {
	f := interface{ twice() int }.twice
	g := struct{ num }.twice
	h := (*struct{ num }).add
	d := struct{ time.Duration }.String
	_, _, _, _ = f, g, h, d
}
`)

	for _, want := range []string{
		"((Func<get_x<T>, T>)((p0) => builtin.wrapperRecv(p0).Get()))(x)",                          // an interface over a type parameter
		"var f = ((Func<main_type, nint>)((p0) => builtin.wrapperRecv(p0).twice()));\n",            // an interface
		"var g = ((Func<main_typeᴛ1, nint>)((p0) => p0.twice()));\n",                               // an embed's method, off the struct
		"var h = ((Action<ж<main_typeᴛ1>, nint>)((p0, p1) => builtin.wrapperRecv(p0).add(p1)));\n", // and off its pointer
		"var d = ((Func<main_typeᴛ2, @string>)((p0) => p0.Duration.String()));\n",                  // another package's embed
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("a method expression of a type written in place lost its form: want %q in main.cs:\n%s", want, mainCs)
		}
	}
}
