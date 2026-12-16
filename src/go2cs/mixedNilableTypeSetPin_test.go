// mixedNilableTypeSetPin_test.go - Gbtc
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

// TestMixedNilableTypeSetNilCompareKnownIssuePinned pins the known issue
// docs/KnownIssues.md#a-nil-compare-on-a-type-parameter-of-mixed-nilable-kinds-does-not-compile: a type parameter whose
// type set mixes nilable kinds (`[T ~*int | ~[]int]`) has no core type, so `p == nil` takes none of the nil checks a
// pointer, slice, map or channel set takes and emits `p == default`, which C# does not bind on an unconstrained T
// (CS8761). When this test fails because the emission changed, re-measure the known issue and amend or retire it with
// the test.
func TestMixedNilableTypeSetNilCompareKnownIssuePinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/mixednil\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

func mixed[T ~*int | ~[]int](p T) bool { return p == nil }
func pointers[T ~*int | ~*string](p T) bool { return p == nil }

func main() {
	x := 1
	_ = mixed(&x) || mixed([]int{1}) || pointers(&x)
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

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "mixednil", "main.cs")), "\r\n", "\n")

	for _, want := range []string{
		"internal static bool mixed<T>(T p) { return p == default; }",                 // the known issue: CS8761
		"internal static bool pointers<T>(T p) { return GoReflect.IsNilGoValue(p); }", // control: an all-pointer set
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("the known issue's emission changed: want %q in main.cs; re-measure docs/KnownIssues.md#a-nil-compare-on-a-type-parameter-of-mixed-nilable-kinds-does-not-compile:\n%s", want, mainCs)
		}
	}
}
