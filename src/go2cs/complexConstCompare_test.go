// complexConstCompare_test.go - Gbtc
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

// TestComplexConstantComparisonFoldsToGosAnswer pins which comparisons of complex constants are written as Go's answer.
// A call of complex computes its arguments in double (`complex(0, tenth*3)` is 0.30000000000000004i), a named untyped
// complex constant beside a literal has two `==` candidates (CS9342), and beside an integer constant it compared as
// integers. Two named constants, and a typed constant beside a name or a literal, keep their operator. The behavioral
// program ComplexConstCompare runs each form.
func TestComplexConstantComparisonFoldsToGosAnswer(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/cplxcmp\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

const x = 0.01
const tenth = 0.1
const n = 2
const xi = 0.01i
const xc = complex(0, x)
const small = 5e-324i
const smaller = 4.9e-324i
const typed complex128 = 0.3i

func main() {
	fmt.Println(xi != complex(0, x), xi == 0.01i, xi == xc, n == xi)
	fmt.Println(typed == complex(0, tenth*3), complex128(tenth*3) == 0.3+0i, xi == typed, typed == complex128(xc))
	fmt.Println(complex64(0.1i) == 0.1i, small == smaller)
	v := typed
	fmt.Println(v == 0.3i)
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "cplxcmp", "main.cs"))

	for _, want := range []string{
		`/* xi != complex(0, x) */ false`,
		`/* xi == 0.01i */ true`,
		`, xi == xc,`,
		`/* n == xi */ false`,
		`/* typed == complex(0, tenth*3) */ true`,
		`/* complex128(tenth*3) == 0.3+0i */ true`,
		`(complex128)xi == typed`,
		`typed == (complex128)xc`,
		`(complex64)0.1F.i() == `,
		`/* small == smaller */ false`,
		`v == 0.3D.i()`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a comparison of complex constants: missing %q", want)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}
