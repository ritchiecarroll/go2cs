// complexTypeParamConst_test.go - Gbtc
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

// TestConstantMeetingAComplexTypeParameter pins the emission where an untyped constant meets a type parameter whose set
// admits a complex type (samber/lo's `func Sum[T Float | Integer | Complex]`, `var sum T = 0`): Go types the constant as
// T, and golib's ConvertToType<T> builds it. The behavioral program ComplexTypeParamConst runs each form.
func TestConstantMeetingAComplexTypeParameter(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/tpcomplex\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type cplx interface{ ~complex64 | ~complex128 }

type numeric interface{ ~int | ~float32 | cplx }

const (
	unit    = 1i
	flat    = 3 + 0i
	tie     = 1 + 1.0/(1<<24) + 1.0/(1<<60)
	typed   complex64 = 2 - 3i
)

func declared[T numeric]() T         { var sum T = 0; return sum }
func assigned[T numeric](v T) T      { v = 3; return v }
func compared[T numeric](v T) bool   { return v == 4 }
func added[T numeric](v T) T         { return v + 5 }
func converted[T cplx]() T           { return T(6) }
func convertedShort[T cplx]() T      { c := T(7); return c }
func convertedImag[T cplx]() T       { return T(8i) }
func convertedTyped[T cplx]() T      { return T(typed) }
func imaginary[T cplx]() T           { return 9i }
func negative[T cplx]() T            { return -10i }
func both[T cplx]() T                { return 11 - 2i }
func product[T cplx]() T             { return (1 + 2i) * (3 - 4i) }
func namedImag[T cplx]() T           { return unit }
func namedFlat[T cplx]() T           { return flat }
func realForm[T numeric](v T) T      { return v + (12 - 0i) }
func onceReal[T cplx]() T            { return tie }
func onceImag[T cplx]() T            { return 1 + tie*1i }
func label[T cplx](v T) bool         { switch v { case 13, 14i: return true }; return false }

func main() {
	fmt.Println(declared[int](), assigned(1i), compared(1), added(1.5+1i), converted[complex64](), convertedShort[complex64]())
	fmt.Println(convertedImag[complex64](), convertedTyped[complex128](), imaginary[complex64](), negative[complex64](), both[complex64]())
	fmt.Println(product[complex64](), namedImag[complex64](), namedFlat[complex64](), realForm(1), onceReal[complex64](), onceImag[complex64](), label(1i))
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "tpcomplex", "main.cs"))

	for _, want := range []string{
		"T sum = builtin.ConvertToType<T>(0);",
		"v = builtin.ConvertToType<T>(3);",
		"return AreEqual(v, builtin.ConvertToType<T>(4));",
		"return v + builtin.ConvertToType<T>(5);",
		// Go records the operand of T(6) as an int, which as a VALUE converts to no complex type.
		"return builtin.ConvertToType<T>(6);",
		"var c = builtin.ConvertToType<T>(7);",
		"return builtin.ConvertToType<T>(8D.i());",
		"return builtin.ConvertToType<T>(2D + -3D.i());",
		"return builtin.ConvertToType<T>(9D.i());",
		"return builtin.ConvertToType<T>((-10D).i());",
		"return builtin.ConvertToType<T>(11D + -2D.i());",
		"return builtin.ConvertToType<T>(11D + 2D.i());",
		// A named complex constant is an UntypedComplex, which would bind the long overload: it goes in folded.
		"return builtin.ConvertToType<T>(/* unit */ 1D.i());",
		// A zero imaginary part leaves the real number.
		"return builtin.ConvertToType<T>(/* flat */ 3);",
		"return v + builtin.ConvertToType<T>(12);",
		// A complex64 instance takes each part of the exact constant rounded once, not its double rounded again.
		"return builtin.ConvertToType<T>(/* tie */ 1.0000000596046448D, 1.0000001F);",
		"return builtin.ConvertToType<T>(/* 1 + tie*1i */ 1D + 1.0000000596046448D.i(), 1F + 1.0000001F.i());",
		"case var ᴛ when AreEqual(ᴛ, builtin.ConvertToType<T>(13)) || AreEqual(ᴛ, builtin.ConvertToType<T>(14D.i())): {",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("expected %q in the emission:\n%s", want, mainCs)
		}
	}
}
