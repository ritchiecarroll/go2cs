// nestedTypeSwitchTemps_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A binding-less type switch (`switch x.(type)`, no `v :=`) names each interface, type-parameter, func or array
// label's pattern temp ᴛ<n>. A C# pattern variable is in scope for its whole switch section, so a binding-less type
// switch NESTED in an enclosing clause's body must not re-declare that clause's temp: numbering restarted at ᴛ0 in
// every clause, and google.golang.org/protobuf's internal/filedesc desc_list.go path walk failed CS0136. A nested
// clause's temps continue past every label of the clauses enclosing it; an un-nested switch keeps ᴛ0.. unchanged.
// The behavioral row NestedTypeSwitchTemps proves the dispatch; this test pins the names per function.

func convertNestedTypeSwitchTempsFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/nestedtypeswitchtemps\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type A interface{ a() }

type B interface{ b() }

func flat(x any) string {
	switch x.(type) {
	case A:
		return "A"
	case B:
		return "B"
	}
	return "?"
}

func nested(x, y any) string {
	switch x.(type) {
	case A:
		switch y.(type) {
		case A:
			return "AA"
		case B:
			return "AB"
		}
	}
	return "?"
}

func deep(x, y, z any) string {
	switch x.(type) {
	case A:
		switch y.(type) {
		case B:
			switch z.(type) {
			case A:
				return "ABA"
			}
		}
	}
	return "?"
}

func multi(x, y any) string {
	switch x.(type) {
	case A, B:
		switch y.(type) {
		case A, B:
			return "m/m"
		}
	}
	return "?"
}

func arrays(x, y any) string {
	switch x.(type) {
	case [2]int:
		switch y.(type) {
		case [3]int:
			return "2/3"
		}
	}
	return "?"
}

func closure(x, y any) string {
	switch x.(type) {
	case A:
		f := func() string {
			switch y.(type) {
			case B:
				return "cB"
			}
			return "c?"
		}
		return f()
	}
	return "?"
}

func defaultArm(x, y any) string {
	switch x.(type) {
	case A:
		return "A"
	default:
		switch y.(type) {
		case B:
			return "dB"
		}
	}
	return "?"
}

func tagged(x any, k int) string {
	switch k {
	case len(fmt.Sprint(k)):
		switch x.(type) {
		case A:
			return "kA"
		}
	}
	return "?"
}

func main() {}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	return readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "nestedtypeswitchtemps", "main.cs"))
}

func TestNestedTypeSwitchTempNames(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertNestedTypeSwitchTempsFixture(t)

	cases := []struct {
		function string
		wants    []string // the function's temp-declaring labels, in emission order
		reason   string
	}{
		{"flat", []string{"case {} ᴛ0 when ᴛ0._<A>(out var _)", "case {} ᴛ0 when ᴛ0._<B>(out var _)"}, "control: an un-nested switch keeps ᴛ0 in every clause"},
		{"nested", []string{"case {} ᴛ0 when ᴛ0._<A>(out var _)", "case {} ᴛ1 when ᴛ1._<A>(out var _)", "case {} ᴛ1 when ᴛ1._<B>(out var _)"}, "the desc_list shape: the inner clauses continue past the outer clause's one label"},
		{"deep", []string{"case {} ᴛ0 when ᴛ0._<A>(out var _)", "case {} ᴛ1 when ᴛ1._<B>(out var _)", "case {} ᴛ2 when ᴛ2._<A>(out var _)"}, "each level continues past every enclosing clause"},
		{"multi", []string{"case {} ᴛ0 when ᴛ0._<A>(out var _)", "case {} ᴛ1 when ᴛ1._<B>(out var _)", "case {} ᴛ2 when ᴛ2._<A>(out var _)", "case {} ᴛ3 when ᴛ3._<B>(out var _)"}, "a multi-type clause declares one temp per label, and the nest continues past all of them"},
		{"arrays", []string{"case array<nint> ᴛ0 when ᴛ0.Length == 2", "case array<nint> ᴛ1 when ᴛ1.Length == 3"}, "an array label's length temp numbers the same way"},
		{"closure", []string{"case {} ᴛ0 when ᴛ0._<A>(out var _)", "case {} ᴛ1 when ᴛ1._<B>(out var _)"}, "a closure in the clause is still inside the section's scope"},
		{"defaultArm", []string{"case {} ᴛ0 when ᴛ0._<A>(out var _)", "case {} ᴛ0 when ᴛ0._<B>(out var _)"}, "control: a default arm declares no temp, so a switch nested there starts at ᴛ0"},
		{"tagged", []string{"case {} ᴛ0 when ᴛ0._<A>(out var _)"}, "control: a tagged switch's own ᴛ leaves a nested type switch at ᴛ0"},
	}

	for _, c := range cases {
		// emittedFunctionBody: nativeFieldArrayView_test.go
		body := emittedFunctionBody(t, mainCs, c.function)
		got := tempDeclaringLabels(body)

		if strings.Join(got, "\n") != strings.Join(c.wants, "\n") {
			t.Errorf("%s (%s):\nwant %q\ngot  %q\nemitted:\n%s", c.function, c.reason, c.wants, got, body)
		}
	}
}

// tempDeclaringLabels lists, in order, every case label in body that declares a ᴛ<n> type-switch temp, trimmed to the
// label text before its colon.
func tempDeclaringLabels(body string) []string {
	var labels []string

	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)

		if !strings.HasPrefix(line, "case ") || !strings.Contains(line, TempVarMarker) || strings.HasPrefix(line, "case var "+TempVarMarker) {
			continue
		}

		labels = append(labels, strings.TrimSuffix(strings.TrimSuffix(line, ": {"), ":"))
	}

	return labels
}
