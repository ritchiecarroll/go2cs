// definedComponentLiftPins_test.go - Gbtc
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

// docs/KnownIssues.md, "An anonymous struct or interface over a type parameter, or inside a func type in a defined
// map, is refused or does not build". Four shapes a defined container's lift (visitMapType,
// visitArrayType) or a conversion-only interface lift (convCallExpr) deliberately leaves raw, so the
// unresolved-dynamic-type gate refuses them by name. Each is its own module: the gate's record is per conversion.
var definedComponentRefusalFixtures = []struct {
	name, source, signature string
}{
	{"fnfield", `package main

import "fmt"

type FN map[string]func(int) struct{ Y int }

func main() {
	f := FN{"a": func(i int) struct{ Y int } { return struct{ Y int }{i} }}
	fmt.Println(f["a"](3).Y)
}
`, "struct{Y int}"},
	{"genericmap", `package main

import "fmt"

type G[T any] map[string]struct{ V T }

func main() {
	g := G[int]{"a": {V: 7}}
	fmt.Println(g["a"].V)
}
`, "struct{V T}"},
	{"genlocalmap", `package main

import "fmt"

func gen[T any](t T) int {
	type L map[string]struct{ V T }
	l := L{"a": {V: t}}
	return len(l)
}

func main() {
	fmt.Println(gen(1))
}
`, "struct{V T}"},
	{"geniface", `package main

import "fmt"

type box[T any] struct{ v T }

func (b box[T]) Get() T { return b.v }

func gv[T any](b box[T]) T { return interface{ Get() T }(b).Get() }

func main() {
	fmt.Println(gv(box[int]{4}))
}
`, "interface{Get() T}"},
}

func TestKnownIssueDefinedComponentLiftRefusalsPinned(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: converts a module")
	}

	for _, fixture := range definedComponentRefusalFixtures {
		unresolvedDynamicTypeError() // clear any record an earlier conversion left

		convertKnownIssueModule(t, fixture.name, map[string]string{"main.go": fixture.source})
		refusal := unresolvedDynamicTypeError()

		if refusal == nil {
			t.Errorf("%s: converted without the gate's refusal: build the emission and, if it builds and runs as Go "+
				"does, retire the shape's line in the Known issue and this pin", fixture.name)
			continue
		}

		for _, want := range []string{"unresolved dynamic type(s) were emitted as raw Go source", "main.cs", fixture.signature} {
			if !strings.Contains(refusal.Error(), want) {
				t.Errorf("%s: the refusal does not carry %q:\n%v", fixture.name, want, refusal)
			}
		}
	}
}

// The same Known issue's two older sites: a generic function's local defined ARRAY of an anonymous struct over its
// type parameter, and a local VARIABLE of an anonymous interface over it. Both convert, and neither builds: the array's
// own declaration is non-generic over the generic lift (CS0246 'T'), and the variable's lift is an interface the
// generic struct does not implement. The pins hold the emission; a cure moves them and retires the lines.
const definedComponentGenericOlderSites = `package main

import "fmt"

type box[T any] struct{ v T }

func (b box[T]) Get() T { return b.v }

func gen[T any](t T) int {
	type L [2]struct{ V T }
	var l L
	l[0].V = t
	return len(l)
}

func gv[T any](b box[T]) T {
	var d interface{ Get() T } = b
	return d.Get()
}

func main() {
	fmt.Println(gen(1), gv(box[int]{4}))
}
`

func TestKnownIssueGenericLocalComponentEmissionPinned(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: converts a module")
	}

	unresolvedDynamicTypeError()

	dir := convertKnownIssueModule(t, "genericolder", map[string]string{"main.go": definedComponentGenericOlderSites})

	if refusal := unresolvedDynamicTypeError(); refusal != nil {
		t.Fatalf("premise: the older sites convert without a refusal, and were refused: %v", refusal)
	}

	mainCs := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, pin := range []string{
		"internal partial struct gen_L<T> /*dyn*/ {",
		// Train 38: P1 pair A's generic lift moved the array's own declaration onto the lift's parameter. Whether the
		// array site now builds and runs as Go does is owed (the gv site below still does not build).
		"internal partial struct gen_Lᴛ1<T> /*[2]gen_L<T>*/;",
		"internal partial interface gv_d<T> /*dyn*/ {",
		"gv_d<T> d = b;",
	} {
		if !strings.Contains(mainCs, pin) {
			t.Errorf("main.cs: the pinned emission %q moved: build it and, if it builds and runs as Go does, retire the "+
				"Known issue's line and this pin:\n%s", pin, mainCs)
		}
	}
}
