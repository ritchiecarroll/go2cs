// definedTypeChain_test.go - Gbtc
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

// TestLiteralOfADefinedTypeChainNamesEachWrapper pins the constructors a literal passes through when a defined type is
// over a defined type over a defined type. Each wrapper takes the next one and C# applies one implicit conversion, so
// `new label(new point(…))` did not build with two wrappers between (CS1503). A shorter chain keeps its form. The
// behavioral program DefinedTypeChain runs each form.
func TestLiteralOfADefinedTypeChainNamesEachWrapper(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/typechain\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type point struct{ X, Y int }
type spot point
type mark spot
type label mark
type badge label

type grid [2]int
type board grid
type table board

func short() mark        { return mark{X: 1} }
func long() label        { return label{X: 1} }
func longer() badge      { return badge{2, 3} }
func elided() []label    { return []label{{X: 4}} }
func pointers() []*label { return []*label{{X: 5}} }
func array() table       { return table{6, 7} }
func zero() table        { return table{} }

func main() {
	fmt.Println(short(), long(), longer(), elided(), *pointers()[0], array(), zero())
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "typechain", "main.cs"))

	for _, want := range []string{
		`return new mark(new point(X: 1));`,
		`return new label(new mark(new point(X: 1)));`,
		`return new badge(new label(new mark(new point(2, 3))));`,
		`[new(new mark(new point(X: 4)))]`,
		`Ꮡ(new label(new mark(new point(X: 5))))`,
		`return new table(new board(new nint[]{6, 7}.array()));`,
		`return new table(new board(new nint[2].array()));`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a literal of a chain of defined types: missing %q", want)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}
