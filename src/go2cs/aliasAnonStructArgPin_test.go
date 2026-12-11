// aliasAnonStructArgPin_test.go - Gbtc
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

// docs/KnownIssues.md, "An alias of a generic type instantiated with an anonymous struct is refused"
// (P4-ALIAS-ANONSTRUCT-ARG): `type BS = Box[struct{ X int }]` writes the anonymous struct's Go text into the
// alias's `global using` target, and the unresolved-dynamic-type gate refuses the conversion by name. The control,
// the same alias over a named struct, converts clean. A cure turns the first half red and retires the entry.
const aliasAnonStructArgFixture = `package main

type Box[T any] struct{ v T }

type BS = Box[struct{ X int }]

func main() {
	var b BS
	b.v.X = 1
	println(b.v.X)
}
`

const aliasAnonStructArgControl = `package main

type Box[T any] struct{ v T }

type point struct{ X int }

type BP = Box[point]

func main() {
	var b BP
	b.v.X = 1
	println(b.v.X)
}
`

func TestKnownIssueAliasAnonStructTypeArgumentRefusedPinned(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: converts a module")
	}

	unresolvedDynamicTypeError() // clear any record an earlier test left

	dir := convertKnownIssueModule(t, "anonarg", map[string]string{"main.go": aliasAnonStructArgFixture})
	refusal := unresolvedDynamicTypeError()

	if refusal == nil {
		t.Fatalf("the anonymous struct type argument converted without the gate's refusal: re-measure the alias's build " +
			"and, if it builds, retire the Known issue and this pin")
	}

	t.Logf("refusal: %v", refusal)

	for _, want := range []string{"unresolved dynamic type(s) were emitted as raw Go source", "main.cs", "struct{X int}"} {
		if !strings.Contains(refusal.Error(), want) {
			t.Errorf("the refusal does not carry %q:\n%v", want, refusal)
		}
	}

	cs := readGenerated(t, filepath.Join(dir, "main.cs"))

	if !strings.Contains(cs, "struct{X int}") {
		t.Errorf("premise: the alias target no longer carries the anonymous struct's Go text:\n%s", cs)
	}

	convertKnownIssueModule(t, "anonargctl", map[string]string{"main.go": aliasAnonStructArgControl})

	if err := unresolvedDynamicTypeError(); err != nil {
		t.Errorf("control: an alias over a named struct was refused: %v", err)
	}
}
