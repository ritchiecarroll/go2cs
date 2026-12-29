// complexConstOperand_test.go - Gbtc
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

// TestConstantBesideAComplexOperandTakesItsType pins the cast on a constant beside a complex value. golib's
// UntypedComplex and a defined complex type each convert both to and from complex128, so without the cast the operator
// is ambiguous (CS9342). A real literal beside a complex128 takes it where the zero of its imaginary part counts, in a sum, in
// a product and on the left of a difference, and nowhere else. The behavioral program ComplexConstOperand runs each form.
func TestConstantBesideAComplexOperandTakesItsType(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/cplxconst\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

const magic = 1 + 2i
const other = complex(1, 2)

type C complex128

func equal(x complex128) bool     { return x == magic }
func literal(x complex128) bool   { return x == 2i }
func add(x complex128) complex128 { x += magic; return x }
func product(c C) C               { return c * 2i }
func scale(c C) C                 { c *= magic; return c }
func negated(c C) bool            { return -magic != c }
func line(x complex128) complex128 { return -2*x + 1 }
func less(x complex128) complex128 { x *= 3; return (4 - x) - 5 }

func label(x complex128) string {
	switch x {
	case magic:
		return "magic"
	}

	return ""
}

func constantTag() string {
	switch magic {
	case other:
		return "other"
	}

	return ""
}

func main() {
	fmt.Println(constantTag(), equal(magic), literal(2i), add(1), product(1), scale(1), negated(1), label(magic), line(1), less(1))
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "cplxconst", "main.cs"))

	for _, want := range []string{
		`x == (complex128)magic`,
		`x == 2D.i()`,
		`x += (complex128)magic`,
		`c * (C)2D.i()`,
		`c *= (C)magic`,
		`(C)(-magic) != c`,
		`(complex128)(-2D) * x + (complex128)1D`,
		`x *= (complex128)3D`,
		`((complex128)4D - x) - 5D`,
		`ᴛ == (complex128)magic`,
		`ᴛ == other`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("an untyped constant beside a complex operand: missing %q", want)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}
