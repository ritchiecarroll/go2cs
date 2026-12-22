// definedPlainCompare_test.go - Gbtc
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

// TestDefinedTypeComparedWithItsPlainTypeCasts pins the cast of the plain operand when a value of a defined array,
// channel or pointer type is compared with one of the plain type below it, in `==` and in a switch. Each of the two C#
// types converts to the other and has an `==` of its own, so the bare comparison was ambiguous (CS9342). The behavioral
// program DefinedPlainCompare runs each form.
func TestDefinedTypeComparedWithItsPlainTypeCasts(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/plaincompare\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type grid [2]int
type queue chan int
type ref *int

func array(g grid, a [2]int) bool         { return g == a }
func channel(q queue, c chan int) bool    { return c != q }
func receive(q queue, r <-chan int) bool  { return q == r }
func pointer(p ref, q *int) bool          { return p == q }
func same(p, q ref, c, d chan int) bool   { return p == q && c == d }

func choose(p ref, q *int, c chan int, w queue) int {
	switch p {
	case q:
		return 1
	}

	switch c {
	case w:
		return 2
	}

	return 0
}

func main() {
	fmt.Println(array(grid{}, [2]int{}), channel(nil, nil), receive(nil, nil), pointer(nil, nil), same(nil, nil, nil, nil), choose(nil, nil, nil, nil))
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "plaincompare", "main.cs"))

	for _, want := range []string{
		`g == ((grid)(a))`,
		`((queue)(c)) != q`,
		`q == ((queue)(r))`,
		`p == ((@ref)(q))`,
		`p == q && c == d`,
		`== (@ref)q`,
		`(queue)ᴛ == w:`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a comparison between a defined type and its plain type: missing %q", want)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}
