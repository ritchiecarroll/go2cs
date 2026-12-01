// approxStringMethodConstraintPin_test.go - Gbtc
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

// TestApproxStringMethodConstraintEmissionPinned pins what the converter writes today for a constraint with a method
// and a type term (`interface{ ~string; String() string }`) instantiated at a defined type that has the method. That
// emission does not compile, and docs/KnownIssues.md discloses it: the constraint lifts to a generic interface that
// takes the type argument, while the GoImplement record names it without one. The pin exists so a change to this
// emission, the fix included, fails here and points at the entry, which must then be updated or retired.
func TestApproxStringMethodConstraintEmissionPinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/approxmethod\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Stringer interface {
	~string
	String() string
}

type Mode string

func (m Mode) String() string { return "mode " + string(m) }

func show[T Stringer](t T) string { return t.String() }

func main() {
	fmt.Println(show(Mode("a")))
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

	dir := filepath.Join(options.go2csPath, "src", "example.com", "approxmethod")
	info := readGenerated(t, filepath.Join(dir, "package_info.cs"))
	main := readGenerated(t, filepath.Join(dir, "main.cs"))

	const entry = "docs/KnownIssues.md#a-constraint-with-a-method-and-a-type-term-does-not-compile"

	for _, arm := range []struct {
		name, text, want string
	}{
		{"the constraint lifts to a generic interface", info, "partial interface Stringer<ΔT>"},
		{"the type parameter is constrained by it", main, "where T : Stringer<T>, new()"},
		{"the record names it without its type argument", info, "[assembly: GoImplement<Mode, Stringer>]"},
	} {
		if !strings.Contains(arm.text, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	if t.Failed() {
		t.Logf("this emission is disclosed at %s; if it changed, update or retire that entry with this test\npackage_info.cs:\n%s\nmain.cs:\n%s",
			entry, info, main)
	}
}
