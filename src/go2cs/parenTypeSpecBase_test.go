// parenTypeSpecBase_test.go - Gbtc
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

// TestParenthesizedDefinedTypeBaseDeclares pins a defined type whose right-hand side is parenthesized, `type PX
// (lib.ID[int])`, `type PC (lib.Plain)`, `type PL (int)`, a generic `type PG[T any] (lib.ID[T])`, a struct base and a
// slice. Go reads the parentheses as no more than grouping, so each is declared as its unparenthesized twin is:
// `partial struct PX /*num:nint*/;`. The declaration used to be the base's type text alone, `(lib.ID<nint>)`, an
// orphan expression at class scope (CS8124), and no wrapper was declared at all.
func TestParenthesizedDefinedTypeBaseDeclares(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/parenbase\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type ID[T any] int

type Plain int

type Name string

type Pair struct{ A int }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "example.com/parenbase/lib"

type PX (lib.ID[int])

type PC (lib.Plain)

type PN ((lib.Name))

type PL (int)

type PP (lib.Pair)

type PG[T any] (lib.ID[T])

type PS ([]int)

func main() {
	type PF (float64)
	println(int(PX(3)), int(PC(4)), len(PN("ab")), int(PL(5)), PP{A: 6}.A, int(PG[string](7)), len(PS{1, 2}), float64(PF(1.5)))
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

	mainCS := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "parenbase", "main.cs"))

	for _, want := range []string{
		"partial struct PX /*num:nint*/;",
		"partial struct PC /*num:nint*/;",
		"partial struct PN /*@string*/",
		"partial struct PL /*num:nint*/;",
		"partial struct PP /*",
		"partial struct PG<T> /*num:nint*/;",
		"partial struct PS /*[]nint*/;",
		"/*num:float64*/",
	} {
		if !strings.Contains(mainCS, want) {
			t.Errorf("main.cs is missing the declaration\n  %s\n%s", want, mainCS)
		}
	}

	for _, refuse := range []string{"(lib.ID<nint>)(lib.Plain)", "\n(lib.ID<nint>)", "\n(@int)", "(float64)\n"} {
		if strings.Contains(mainCS, refuse) {
			t.Errorf("main.cs writes a parenthesized base's type text as the declaration\n  %q\n%s", refuse, mainCS)
		}
	}
}
