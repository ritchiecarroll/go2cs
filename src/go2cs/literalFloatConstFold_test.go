// literalFloatConstFold_test.go - Gbtc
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

// A literal-only float constant expression is folded only when C#'s step-by-step evaluation of the
// operator form would differ from Go's exact value rounded once (internal/trace/traceviewer's
// `1 - .999`, 0.0010000000000000009 in C# against Go's 0.001). Everything that already evaluates to
// Go's value keeps its operator form.

const literalFloatConstFixture = `package main

import "fmt"

func main() {
	q := []float64{0, 1 - .999, 1 - .99, 1 - .95}
	x := 0.1 + 0.2
	y := 1.5 * 2.0
	z := 7/2 + .5
	var f float32 = 0.1 + 0.2
	w := (1 - .999) * 1000
	fmt.Println(q, x, y, z, f, w)
}
`

func convertLiteralFloatConstFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/litfloat\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), literalFloatConstFixture)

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

	return readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "litfloat", "main.cs"))
}

func TestInexactLiteralFloatConstFoldsToGosValue(t *testing.T) {
	isolateConverterPathGlobals(t)
	mainCs := convertLiteralFloatConstFixture(t)

	for _, want := range []string{
		"/* 1 - .999 */ 0.001D",
		"/* 1 - .99 */ 0.01D",
		"/* 1 - .95 */ 0.05D",
		"var x = /* 0.1 + 0.2 */ 0.3D;",
		"var w = /* (1 - .999) * 1000 */ 1D;", // the whole literal expression folds, once
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %q in:\n%s", want, mainCs)
		}
	}
}

func TestExactLiteralFloatConstKeepsItsOperatorForm(t *testing.T) {
	isolateConverterPathGlobals(t)
	mainCs := convertLiteralFloatConstFixture(t)

	for _, want := range []string{
		"var y = 1.5D * 2.0D;",     // exact in double: the must-not-fold control
		"var z = 7 / 2 + .5D;",     // integer pair stays integer arithmetic, 3.5 exactly
		"float32 f = 0.1F + 0.2F;", // float32 steps land on Go's float32(0.3)
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %q in:\n%s", want, mainCs)
		}
	}
}

// An integer operation other than + - * / inside a float constant expression (a shift, a remainder, a bit operation) is
// exact in C# as in Go, so only the float steps around it round. The expression folds where those steps land off Go's
// value and keeps its operator form where they do not.
func TestLiteralFloatConstWithIntegerOperationFolds(t *testing.T) {
	dir := convertKnownIssueFixture(t, "example.com/litfloatint", map[string]string{"main.go": `package main

import "fmt"

func main() {
	var s1 float32 = 0.1 * (1 << 3) * 0.3
	s2 := float32(1 + 1.0/(1<<24) + 1.0/(1<<60))
	var r float32 = 0.1 * (17 % 9) * 0.3
	var a float32 = 0.1 * (12 &^ 4) * 0.3
	d := 0.1 * (6 >> 1)
	k := 1.5 * (1 << 3)
	var c float32 = 1.0 / (1 << 24)
	fmt.Println(s1, s2, r, a, d, k, c)
}
`})

	mainCs := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, want := range []string{
		"float32 s1 = /* 0.1 * (1 << 3) * 0.3 */ 0.24F;",
		"/* 1 + 1.0/(1<<24) + 1.0/(1<<60) */ 1.0000001F",
		"float32 r = /* 0.1 * (17 % 9) * 0.3 */ 0.24F;",
		"float32 a = /* 0.1 * (12 &^ 4) * 0.3 */ 0.24F;",
		"var d = /* 0.1 * (6 >> 1) */ 0.3D;",
		// Controls: every step gives Go's value, so the form Go wrote stays.
		"var k = 1.5D * (1 << 3);",
		"float32 c = 1.0F / (1 << 24);",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %q in:\n%s", want, mainCs)
		}
	}
}

// Go rounds a constant to its type and has no negative zero. C# signs the zero of a product, a quotient or a conversion,
// so a typed constant that is zero is written out where one operand is negative or the type rounds a negative constant.
func TestTypedFloatConstThatIsZeroHasNoMinusSign(t *testing.T) {
	dir := convertKnownIssueFixture(t, "example.com/zerosign", map[string]string{"main.go": `package main

import "fmt"

const tiny = -1e-60

type degrees float32

func main() {
	a := float32(0) * -1.5
	b := float64(0) / -2
	c := float32(tiny)
	var d float32 = tiny
	e := degrees(0) * -2
	fmt.Println(a, b, c, d, e)

	zero := float32(0)
	f := zero * -1.5
	g := float32(2) * -1.5
	h := float32(0) * 1.5
	fmt.Println(f, g, h)
}
`})

	mainCs := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, want := range []string{
		"var a = /* float32(0) * -1.5 */ 0F;",
		"var b = /* float64(0) / -2 */ 0D;",
		"float32 c = /* float32(tiny) */ 0F;",
		"float32 d = /* tiny */ 0F;",
		"/* degrees(0) * -2 */ 0F",
		// Controls: a variable, a value that is not zero, and a zero with no negative operand.
		"var f = zero * -1.5F;",
		"var g = (float32)2F * -1.5F;",
		"var h = (float32)0F * 1.5F;",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %q in:\n%s", want, mainCs)
		}
	}
}

// A float32 holds no odd whole number past 2^24, so an integer constant expression in a float32 is not C#'s float
// arithmetic on its literals: 16777217F - 7F is 16777209, where Go has 16777210.
func TestWholeConstantInFloat32IsGosValue(t *testing.T) {
	dir := convertKnownIssueFixture(t, "example.com/wholeconst", map[string]string{"main.go": `package main

import "fmt"

func main() {
	var a float32 = 16777217 - 7
	v := float32(3)
	v /= -7 + 16777217
	var b complex64 = complex(16777217-7, 5-16777217)
	fmt.Println(a, v, b)

	var c float32 = 1024 - 1
	var d float64 = 16777217 - 7
	v += 7/2 - 1
	fmt.Println(c, d, v)
}
`})

	mainCs := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, want := range []string{
		"float32 a = /* 16777217 - 7 */ 1.677721e+07F;",
		"v /= /* -7 + 16777217 */ 1.677721e+07F;",
		"complex(/* 16777217 - 7 */ 1.677721e+07F, /* 5 - 16777217 */ -1.6777212e+07F)",
		// Controls: exact steps, a float64, and an integer quotient, which C# does on integers.
		"float32 c = 1024F - 1F;",
		"float64 d = 16777217D - 7D;",
		"v += 7 / 2 - 1F;",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %q in:\n%s", want, mainCs)
		}
	}
}
