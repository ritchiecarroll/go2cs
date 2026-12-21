// approxPointerConstraintDeref_test.go - Gbtc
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

// TestApproxPointerConstraintDerefConverts guards the dereference of a type parameter with an approximate pointer
// constraint (`[P ~*int]`). Such a P is not erased the way `[P *int]` is, so it is constrained to golib's
// ICorePointer<P, E>, which declares Value and ValueSlot: `*p`, `(*p).A` and `(*p)()` read through them. The element
// type does not matter: an int, a struct and a func take the same form. This retired the known issue that pinned these
// bodies on an unconstrained P (docs/KnownIssues.md#an-approximate-pointer-constraint-does-not-compile, now under
// Issues in older versions); behavioral TypeParamPointerCoreConv runs the shape against Go.
func TestApproxPointerConstraintDerefConverts(t *testing.T) {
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
		"internal static nint viaInt<P>(P p)\n    where P : /* ~*int */ ICorePointer<P, nint>\n{ return p.Value + 1; }",
		"internal static nint viaStruct<P>(P p)\n    where P : /* ~*example.com/approxptr.pair */ ICorePointer<P, pair>\n{ return (p.Value).A; }",
		// partial: a module function that calls through a function value takes the NoInlining partial, so a
		// runtime.Caller in the callee counts its frame (callerInliningAnalysis.go, THE DYNAMIC-CALL FORWARDER).
		"internal static partial nint viaFunc<P>(P p)\n    where P : /* ~*func() int */ ICorePointer<P, Func<nint>>\n{ return p.ValueSlot(); }",
		"internal static nint viaExact(ж<nint> Ꮡp)", // control: the exact pointer constraint is erased
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("the approximate pointer constraint's emission changed: want %q in main.cs:\n%s", want, mainCs)
		}
	}
}
