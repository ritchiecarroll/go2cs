// approxPointerConstraintPin_test.go - Gbtc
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

// TestApproxPointerConstraintKnownIssuePinned pins the known issue
// docs/KnownIssues.md#an-approximate-pointer-constraint-does-not-compile: a generic function whose type parameter has an
// approximate pointer constraint (`[P ~*int]`) is not erased the way `[P *int]` is, so P is a C# type parameter with no
// constraint and its dereference reads a member P does not have. The element type does not matter: an int, a struct and
// a func each take the same form, and the func's call is lost with it. When this test fails because the emission
// changed, re-measure the known issue and amend or retire it with the test.
func TestApproxPointerConstraintKnownIssuePinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/approxptr\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type pair struct{ A int }

func viaInt[P ~*int](p P) int           { return *p + 1 }
func viaStruct[P ~*pair](p P) int       { return (*p).A }
func viaFunc[P ~*func() int](p P) int   { return (*p)() }
func viaExact[P *int](p P) int          { return *p + 1 }

func main() {
	n := 2
	f := func() int { return 2 }
	_ = viaInt(&n) + viaStruct(&pair{A: 5}) + viaFunc(&f) + viaExact(&n)
}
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

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "approxptr", "main.cs")), "\r\n", "\n")

	for _, want := range []string{
		"internal static nint viaInt<P>(P p) { return p.Value + 1; }",    // the known issue: unconstrained P, no Value member
		"internal static nint viaStruct<P>(P p) { return (p.Value).A; }", // the same for a struct element
		// partial: a module function that calls through a function value takes the NoInlining partial, so a
		// runtime.Caller in the callee counts its frame (callerInliningAnalysis.go, THE DYNAMIC-CALL FORWARDER).
		"internal static partial nint viaFunc<P>(P p) { return p.ValueSlot(); }", // and for a func element, whose call is lost
		"internal static nint viaExact(ж<nint> Ꮡp)",                              // control: the exact pointer constraint is erased
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("the known issue's emission changed: want %q in main.cs; re-measure docs/KnownIssues.md#an-approximate-pointer-constraint-does-not-compile:\n%s", want, mainCs)
		}
	}
}
