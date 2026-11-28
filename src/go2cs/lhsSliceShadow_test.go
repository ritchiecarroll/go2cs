// lhsSliceShadow_test.go - Gbtc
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

// An assignment target whose chain passes through a SLICE expression, `s[:4][3].n = 7`, must give its root the
// shadow rename. The variable analysis descends a regular assignment's target chain to visit every index and the
// root (variableAnalysisOperations.go, the `=` arm of AssignStmt), and that descent had no slice arm: it stopped at
// `s[:4]`, so a shadow-renamed `s` kept its raw name and bound the ENCLOSING variable, a silent wrong bind where the
// outer name type-checks and CS0103 where it is out of scope. Found by the cgo p3 program's union of door B and door
// 1 (slicecolscap's `cols[:4][3].ptr = ...` after earlier arms had declared `cols`). The control is the same target
// with no slice in the chain. `s[:k][0].n = 1` with a shadowed `k` pins the bound, the one thing the arm renames
// beyond the root.
func TestAssignmentTargetThroughASliceTakesTheShadowRename(t *testing.T) {
	isolateConverterPathGlobals(t)

	lines := convertWithoutComments(t, `package main

import "fmt"

type rec struct{ n int }

func main() {
	s := make([]rec, 1)
	k := 0
	{
		s := make([]rec, 3, 4)
		k := 2
		s[:4][3].n = 7
		s[:k][0].n = 1
		s[1].n = 5
		s[1:][0].n++
		fmt.Println(s[:4][3].n, s[1].n, k)
	}
	fmt.Println(len(s), k)
}
`)

	body := strings.Join(lines, "\n")
	t.Logf("%s", body)

	for _, want := range []string{
		"sΔ1[..4][3].n = 7;",          // a slice in the target chain: the root takes the rename
		"sΔ1[1..][0].n++;",            // ++ through a slice in the chain
		"sΔ1[1].n = 5;",               // the control: no slice in the chain
		"sΔ1.slice(0, kΔ1)[0].n = 1;", // a shadowed BOUND: the arm renames the slice's bounds as well as its root
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the emission does not hold %q", want)
		}
	}

	for _, unwanted := range []string{"\ts[..4][3].n = 7;", " s[..4][3].n = 7;", " s[1..][0].n++;", "slice(0, k)[0].n = 1;"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("the emission holds %q: the target binds the enclosing s", strings.TrimSpace(unwanted))
		}
	}
}
