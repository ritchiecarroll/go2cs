// boolTypeParamNotPin_test.go - Gbtc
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

// TestBoolTypeParamNotEmissionPinned pins what the converter writes today for `!` and `&&` on values of a type
// parameter whose type set is bool (`[T ~bool]`). That emission does not compile (C# has no logical operator on a type
// parameter, and no .NET interface states one), and docs/KnownIssues.md discloses it with the other bool forms. The
// pin exists so a change to this emission, the fix included, fails here and points at the entry, which must then be
// updated or retired. The equality beside it (`a == b`, through AreEqual) is the part that already converts and runs.
func TestBoolTypeParamNotEmissionPinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/boolnot\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Flag bool

func not[T ~bool](a T) T { return !a }

func and[T ~bool](a, b T) T { return a && b }

func same[T ~bool](a, b T) bool { return a == b }

func main() {
	fmt.Println(not(Flag(true)), and(Flag(true), Flag(false)), same(Flag(true), Flag(true)))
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

	dir := filepath.Join(options.go2csPath, "src", "example.com", "boolnot")
	main := readGenerated(t, filepath.Join(dir, "main.cs"))

	const entry = "docs/KnownIssues.md#bool-operations-on-a-bool-type-parameter-do-not-compile"

	for _, arm := range []struct {
		name, want string
	}{
		{"the not is written as is", "{ return !a; }"},
		{"the and is written as is", "{ return a && b; }"},
		{"the bool set lifts no operator constraint", "where T : /* ~bool */ new()"},
		{"the equality beside it routes through AreEqual", "{ return AreEqual(a, b); }"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	if t.Failed() {
		t.Logf("this emission is disclosed at %s; if it changed, update or retire that entry with this test\nmain.cs:\n%s",
			entry, main)
	}
}
