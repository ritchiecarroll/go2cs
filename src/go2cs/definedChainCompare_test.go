// definedChainCompare_test.go - Gbtc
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

// TestDefinedArrayChainComparedWithAnArray pins when the plain array takes the cast. The wrapper of a chain declared in
// one package converts to and from the array, so the bare comparison is ambiguous (CS9342) and the array is cast. A type
// over ANOTHER package's named array has no such conversion (CS0030), and the bare comparison binds golib's IArray
// operator. The behavioral program DefinedChainCompare runs the first kind.
func TestDefinedArrayChainComparedWithAnArray(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/chaincmp\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "dep", "dep.go"), "package dep\n\ntype Grid [2]int\ntype Board Grid\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/chaincmp/dep"
)

type grid [2]int
type board grid
type local dep.Grid

func chain(b board, a [2]int) bool        { return b == a }
func foreign(b dep.Board, a [2]int) bool  { return b == a }
func direct(g dep.Grid, a [2]int) bool    { return g == a }
func crossing(l local, a [2]int) bool     { return l == a }

func main() {
	fmt.Println(chain(board{}, [2]int{}), foreign(dep.Board{}, [2]int{}), direct(dep.Grid{}, [2]int{}), crossing(local{}, [2]int{}))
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "chaincmp", "main.cs"))

	for _, want := range []string{
		`return b == ((board)(a));`,
		`return b == ((dep.Board)(a));`,
		`return g == ((dep.Grid)(a));`,
		`return l == a;`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a type over a named array compared with an array: missing %q", want)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}
