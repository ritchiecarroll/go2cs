// definedFuncTypeStore_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A defined func type is a delegate type of its own, so a func value of its unnamed signature converts at every store.
// One kind of value and four kinds of store were left out, each a program that built with 1.26.11.1, whose defined func
// types without methods were the structural delegate itself:
//
//   - `o.Format = fmt.Sprintf` with `type Sprinter func(string, ...any) string` (CS0029). fmt.Sprintf has an sstring
//     twin, so as a value it renders as the delegate FIELD fmt.Sprintfᶠ, and it was taken for a method group, which
//     converts by itself.
//   - `m["x"][1] = f`, a store into a map held in a map, written `m["x"].Set(1, f)` (CS1503).
//   - `func(w Width) {…}(f)`, the argument of a func literal called where it stands (CS1503).
//   - `w, n := f, 1` with w declared before, which assigns w (CS0029).
//   - `for _, w = range fs`, which assigns w (CS0029).
//
// The behavioral row is DefinedFuncTypeIdentity's stores.go.
func TestAFuncValueConvertsAtEveryStoreOfADefinedFuncType(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fstore\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"
	"unicode/utf8"
)

type Width func(string) int

type options struct{ Width Width }

var Pkg Width = utf8.RuneCountInString

func result() Width { return utf8.RuneCountInString }

func named() (w Width, n int) { w = utf8.RuneCountInString; return }

func size(s string) int { return len(s) }

func apply(w Width) int { return w("x") }

func each(yield func(func(string) int) bool) { yield(size) }

func main() {
	var l Width = utf8.RuneCountInString
	l = utf8.RuneCountInString
	o := options{Width: utf8.RuneCountInString}
	o.Width = (utf8.RuneCountInString)
	s := []Width{utf8.RuneCountInString}
	a := [...]Width{1: utf8.RuneCountInString}
	m := map[string]Width{"a": utf8.RuneCountInString}
	m["b"] = utf8.RuneCountInString
	c := make(chan Width, 1)
	c <- utf8.RuneCountInString
	n := map[string]map[int]Width{"x": {}}
	n["x"][1] = utf8.RuneCountInString
	l, k := utf8.RuneCountInString, 1
	func(w Width) { fmt.Println(w("x")) }(utf8.RuneCountInString)

	var un func(string) int = size
	n["x"][2] = un
	n["x"][3] = size
	func(w Width) { fmt.Println(w("x")) }(un)
	func(w Width) { fmt.Println(w("x")) }(size)
	l, j := un, 2
	l, i := size, 3

	for _, l = range []func(string) int{un} {
		fmt.Println(l("x"))
	}

	for l = range each {
		fmt.Println(l("x"))
	}

	var control func(string) int = utf8.RuneCountInString
	fmt.Println(l("x"), o, s, a, m, c, n, i, j, k, control("x"), apply(utf8.RuneCountInString))
}
`)

	// What marks RuneCountInString as a function with a twin: the record the library's own package publishes.
	published, err := os.ReadFile(filepath.Join("..", "core", "unicode", "utf8", "package_info.cs"))

	if err != nil {
		t.Fatal(err)
	}

	writeModuleFile(t, filepath.Join(root, "out", "core", "unicode", "utf8", "package_info.cs"), string(published))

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

	mainCS := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "fstore", "main.cs"))

	// Every use of the library function as a value constructs the defined type, but the control's, whose variable has
	// the function's own type.
	const twin = "utf8.RuneCountInStringᶠ"

	for _, line := range strings.Split(mainCS, "\n") {
		if !strings.Contains(line, twin) || strings.Contains(line, " control = ") {
			continue
		}

		if strings.Count(line, twin) != strings.Count(line, "new Width("+twin+")")+strings.Count(line, "new Width(("+twin+"))") {
			t.Errorf("a library function reaches a defined func type unconverted: %s", strings.TrimSpace(line))
		}
	}

	if got := strings.Count(mainCS, twin); got != 17 {
		t.Errorf("%d uses of %s, want 17: the program's stores are not all written as they were when this test was", got, twin)
	}

	for _, arm := range []struct {
		name, want string
	}{
		{"a map in a map converts a variable of the unnamed type", `n["x"].Set(2, (un is {} fn`},
		{"a literal called where it stands converts its argument", `})((un is {} fn`},
		{"a declaration that reuses the variable converts what it assigns", ` l = (un is {} fn`},
		{"a range that assigns the variable converts its elements", ` l = (vᴛ`},
		{"a range over a function that assigns the variable converts what it yields", `.ValueSlot = (pᴛ1 is {} fn`},
		{"control: a declared function converts by itself in a declaration that reuses the variable", ` l = size;`},
		{"control: a declared function converts by itself in a map in a map", `n["x"].Set(3, size)`},
		{"control: and as a called literal's argument", `})(size)`},
		{"control: a variable of the function's own type takes it as it is", ` control = ` + twin + `;`},
	} {
		if !strings.Contains(mainCS, arm.want) {
			t.Errorf("%s: no %s", arm.name, arm.want)
		}
	}

	if t.Failed() {
		t.Log(mainCS)
	}
}
