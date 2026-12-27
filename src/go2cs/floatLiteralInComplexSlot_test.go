// floatLiteralInComplexSlot_test.go - Gbtc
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

// TestFloatLiteralInAComplexSlot pins a float literal C# has no syntax for, `0x1p-2` or `2.`, where Go wants a complex
// value. go/types folds it to a complex constant, and reading that as a float stopped the conversion of the file
// (GO2CS2008). The literal is written as its real part, at the width of the slot. The behavioral program
// HexFloatComplex runs the forms.
func TestFloatLiteralInAComplexSlot(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/floatcomplex\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type wave complex128

type sample struct{ s complex64 }

func classify(c complex128) bool {
	switch c {
	case -0x1p-2:
		return true
	}
	return c == 0x1p-3
}

func main() {
	var a complex128 = 0x1p-2
	var b complex64 = 0x1p-2
	var w wave = 3.
	sum := 0x1p-2 + 1i
	v := sample{s: 5.}
	fmt.Println(a, b, w, sum, v, complex(0x1p-4, 6.), classify(a))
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "floatcomplex", "main.cs"))

	for _, want := range []string{
		`complex128 a = 0.25D;`,
		`complex64 b = 0.25F;`,
		`wave w = 3D;`,
		`var sum = 0.25D + 1D.i();`,
		`new sample(s: 5F)`,
		`complex(0.0625D, 6D)`,
		`== -0.25D`,
		`return c == 0.125D;`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a float literal in a complex slot: missing %q", want)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}

// A constant expression written as a part of complex(re, im) has Go's value: it folds where C#'s steps miss it, and an
// integer that float32 does not hold is cast, so that C# does not take the complex64 form. Where the form Go wrote is
// right, it stays. The behavioral program ComplexConstantParts runs the shapes.
func TestConstantExpressionInComplexIsGosValue(t *testing.T) {
	dir := convertKnownIssueFixture(t, "example.com/complexarg", map[string]string{"main.go": `package main

const tenth = 0.1
const point = 0.1 + 0.2i

type wide complex128

func parts(x float64) {
	var a complex128 = complex(0.1+0.2, 1-.999)
	var b complex64 = complex(0.1*8*0.3, 0)
	var c complex128 = complex(0.1*(6&^2), 0.0*-8)
	var d complex128 = complex((1<<24+1)<<0, (1<<24+1)<<0)
	var e complex128 = complex(tenth*3, tenth+x)
	var f wide = complex(0.1+0.2, 7)
	var k complex128 = complex(1.5*2, 1<<3)
	var l complex128 = complex(real(point), tenth)
	var m complex64 = complex((1<<24+1)<<0, 1<<3)
	_, _, _, _, _, _, _, _, _ = a, b, c, d, e, f, k, l, m
}

func main() { parts(1) }
`})

	mainCs := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, want := range []string{
		"complex128 a = complex(/* 0.1 + 0.2 */ 0.3D, /* 1 - .999 */ 0.001D);",
		"complex64 b = complex(/* 0.1 * 8 * 0.3 */ 0.24F, 0F);",
		"complex128 c = complex(/* 0.1 * (6 &^ 2) */ 0.4D, /* 0.0 * -8 */ 0D);",
		"complex128 d = complex((float64)(((1 << 24) + 1) << 0), (float64)(((1 << 24) + 1) << 0));",
		"complex128 e = complex(/* tenth * 3 */ 0.3D, ",
		"wide f = complex(/* 0.1 + 0.2 */ 0.3D, 7D);",
		// Controls: C# has Go's value in the form Go wrote.
		"complex128 k = complex(1.5D * 2D, 1 << 3);",
		"complex128 l = complex((float64)(real((complex128)point)), (float64)(tenth));",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %q in:\n%s", want, mainCs)
		}
	}
}
