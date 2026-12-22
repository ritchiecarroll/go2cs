// fractionalIntConst_test.go - Gbtc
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

// TestFractionalConstantAtAnIntegerTypeFolds pins that an integer constant written with fractions emits Go's exact value.
// The operators run in double: `int(0.29 * 100)` truncated 28.999999999999996 to 28, and without a conversion the
// expression did not compile. A constant whose every step is a whole number keeps its operators. The behavioral program
// FractionalIntConst runs each form.
func TestFractionalConstantAtAnIntegerTypeFolds(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fracint\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

const rate = 0.29

func converted() (int, int64) { return int(0.29 * 100), int64(rate * 100) }
func assigned() int64         { return 0.5 * 4 }
func quotient() int           { return 7.0 / 2 * 2 }
func negated() int            { return int(-(0.29 * 100)) }
func count(x int) int         { return x << (0.29 * 100) }
func compound(x int) int      { x <<= 0.57 * 100; return x }
func whole() int              { return 1e3 * 60 }
func real(x float64) float64  { return x + 0.29*100 }

func main() {
	a, b := converted()
	fmt.Println(a, b, assigned(), quotient(), negated(), count(1), compound(1), whole(), real(1))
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "fracint", "main.cs"))

	for _, want := range []string{
		`(nint)(/* 0.29 * 100 */ 29L)`,
		`/* rate * 100 */ 29L`,
		`return /* 0.5 * 4 */ 2L;`,
		`/* 7.0 / 2 * 2 */ 7L`,
		`/* -(0.29 * 100) */ -29L`,
		`x << (int)((nuint)(/* 0.29 * 100 */ 29UL))`,
		`x <<= (int)((nuint)(/* 0.57 * 100 */ 57UL))`,
		`return 1000 * 60;`,
		`return x + /* 0.29 * 100 */ 29D`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a constant with a fractional step at an integer type: missing %q", want)
		}
	}

	for _, unwanted := range []string{
		`(nint)(0.29D`,
		`(int64)(rate *`,
	} {
		if strings.Contains(cs, unwanted) {
			t.Errorf("a constant with a fractional step at an integer type: found %q", unwanted)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}
