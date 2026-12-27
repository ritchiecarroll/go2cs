// assertedUnnamedPins_test.go - Gbtc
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

// docs/KnownIssues.md, "An unnamed struct or interface over a type parameter is refused where the package asserts to one of
// its members". A generic function's unnamed struct is a C# struct of that function's own, so an assertion in other code
// would answer false where Go answers true. liftFunctionAnonLiteral and liftUnplacedAnonTypes leave these to the
// unresolved-dynamic-type gate, which names the type and the line. The behavioral row UnnamedTypesInTypes has the same
// types in packages that do not assert to them, and they convert.
var assertedUnnamedFixtures = map[string]struct{ source, signature string }{
	"assertion": {`package main

import "fmt"

func is[T any](v any) bool { _, ok := v.([]struct{ V T }); return ok }

func main() { fmt.Println(is[int]([]struct{ V int }{{1}})) }
`, "struct{V T}"},
	"function": {`package main

import "fmt"

func mk[T comparable](v T) any { return map[struct{ A T }]struct{ B T }{{v}: {v}} }

func main() { _, ok := mk(1).(map[struct{ A int }]struct{ B int }); fmt.Println(ok) }
`, "struct{A T}"},
	"declaration": {`package main

import "fmt"

type G[T any] map[string]struct{ V T }

func main() {
	var v any = map[string]struct{ V int }(G[int]{})
	_, ok := v.(map[string]struct{ V int })
	fmt.Println(ok)
}
`, "struct{V T}"},
}

func TestKnownIssueAssertedUnnamedTypesAreRefusedPinned(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: converts a module")
	}

	for name, fixture := range assertedUnnamedFixtures {
		unresolvedDynamicTypeError() // clear any record an earlier conversion left

		convertKnownIssueModule(t, name, map[string]string{"main.go": fixture.source})
		refusal := unresolvedDynamicTypeError()

		if refusal == nil {
			t.Errorf("%s: converted. Build it and, if it prints what Go prints, retire its line in the Known issue and this pin", name)
			continue
		}

		for _, want := range []string{"unresolved dynamic type(s) were emitted as raw Go source", "main.cs", "): " + fixture.signature} {
			if !strings.Contains(refusal.Error(), want) {
				t.Errorf("%s: the refusal does not carry %q:\n%v", name, want, refusal)
			}
		}
	}
}
