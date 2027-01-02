// constStepOutOfReach_test.go - Gbtc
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

// TestConstantStepOutOfReach pins a constant expression with a step that C# computes in too few bits, or not at all: it is
// written as Go's value in its slot's type, and one whose steps C# computes keeps its operators. The behavioral programs
// ConstSubexprOverflow and ComplexConstOperand run the forms.
func TestConstantStepOutOfReach(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/conststeps\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type address uintptr

type ratio float64

type wave complex128

const (
	far         = 1 << 40
	two         = 2
	page        = 4e3
	third int8  = 3
	count uint8 = 9
)

func main() {
	f, r, a := 1.5, ratio(2), address(100)
	w := wave(1)
	f += far << 40
	f -= max(two, 100) << 64
	f *= two + 1<<64
	f /= two + 1
	r = ratio(^(1<<64 - 1))
	a += page
	a -= page * 2
	var z complex64 = 1<<64 - 1
	var n int8 = third * two
	small := []int8{third + two}
	var own any = wave(count) * 2i
	w *= complex(2, 1)
	fmt.Println(f, r, a, z, n, small, own, w, max(two, 1<<32), complex128(count), two*3)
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "conststeps", "main.cs"))

	for _, want := range []string{
		`f += /* far << 40 */ 1.2089258196146292e+24D;`,
		`f -= /* max(two, 100) << 64 */ 1.8446744073709552e+21D;`,
		`f *= /* two + 1<<64 */ 1.8446744073709552e+19D;`,
		`f /= /* two + 1 */ 3D;`,
		`r = (ratio)/* ^(1<<64 - 1) */ (-1.8446744073709552e+19D);`,
		`a += (nuint)page;`,
		`a -= (nuint)(/* page * 2 */ 8000UL);`,
		`complex64 z = (complex64)(/* 1<<64 - 1 */ 1.8446744e+19F);`,
		`int8 n = (int8)(third * (int8)two);`,
		`slice<int8>([(int8)(third + (int8)two)]);`,
		`any own = (wave)(18D.i());`,
		`w *= (wave)complex(2D, 1D);`,
		`max((nint)(two), (nint)4294967296L)`,
		`(complex128)(/* complex128(count) */ 9D)`,
		`(nint)(two * 3)`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a constant step out of C#'s reach: missing %q", want)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}
