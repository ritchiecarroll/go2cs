// deferConstantExpression_test.go - Gbtc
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

// TestDeferredMethodTakesAConstantExpression: a deferred or spawned method call hands the method over as a method group, and
// golib's defer infers the parameter's type from the argument alone. `5 << 1` was C#'s int beside Go's int, joined literals a
// C# string, and `scale * 2` golib's untyped wrapper: CS0123. A variable and an expression that has the type
// already keep their text. The row DeferNamedBool (basic.go) has the calls beside go run.
func TestDeferredMethodTakesAConstantExpression(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

const scale = 1.5

type stack struct{}

func (*stack) push(n int)      {}
func (*stack) note(s string)   {}
func (*stack) float(f float64) {}

func main() {
	s, n := &stack{}, 3
	defer s.push(5 << 1)
	defer s.note("a" + "b")
	defer s.float(scale * 2)
	go s.push(1 + 2)

	defer s.push(n + 1)
	defer s.float(1.5 * 2)
}
`)

	cs := readGenerated(t, filepath.Join(convertFieldAccessModule(t, root), "main.cs"))

	for _, want := range []string{
		"push, (nint)(5 << 1), ref", `note, (@string)("a" + "b"), ref`, "float, (float64)(scale * 2D), ref", "push, (nint)(1 + 2))",
		"push, n + 1, ref", "float, 1.5D * 2D, ref",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("the statement must read %q:\n%s", want, cs)
		}
	}
}
