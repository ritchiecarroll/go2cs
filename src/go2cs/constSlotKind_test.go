// constSlotKind_test.go - Gbtc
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

// TestConstantOfAnotherKindInItsSlot pins a constant whose kind is not its slot's: a complex constant with no imaginary
// part in a real slot takes its real value, and a named float constant in a complex slot takes a cast, or a literal
// where the double of its wrapper is not Go's value. The behavioral program ComplexSlotConstants runs the forms.
func TestConstantOfAnotherKindInItsSlot(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/constslot\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"
	"math"
)

type level uint8

type wave complex128

const (
	frac  = 0.25
	plain = 3 + 0i
	low   = -7 + 0i
	exact = 1<<53 + 1 + 0i
	tie   = 1 + 1.0/(1<<24) + 1.0/(1<<60)
	zero  = 0.0
)

func echo(c complex128) complex128 { return c }

func main() {
	var a complex128 = math.Pi
	var b complex64 = -frac
	var once complex64 = tie
	var neg complex128 = -zero
	var w wave = frac
	var t uint8 = 3 + 0i
	var n int = 1i * 1i
	var o float32 = 2.5 + 0i
	var r level = plain
	var i64 int64 = exact
	var call int = complex(4, 0)
	var part float64 = real(2 + 3i)
	var least complex128 = min(frac, 1)
	var shifted uint8 = 1 << (2 + 0i)
	fmt.Println(a, b, once, neg, w, t, n, o, r, i64, call, part, least, shifted)
	fmt.Println(echo(frac), complex128(frac), int(low), n+low, a == frac)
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "constslot", "main.cs"))

	for _, want := range []string{
		`complex128 a = (complex128)math.Pi;`,
		`complex64 b = (complex64)(-frac);`,
		`complex64 once = /* tie */ 1.0000001F;`,
		`complex128 neg = /* -zero */ 0D;`,
		`wave w = frac;`,
		`uint8 t = 3;`,
		`nint n = -1;`,
		`float32 o = 2.5F;`,
		`level r = /* plain */ 3;`,
		`int64 i64 = unchecked((int64)(/* exact */ 9007199254740993L));`,
		`nint call = 4;`,
		`float64 part = real(2D + 3D.i());`,
		`complex128 least = /* min(frac, 1) */ 0.25D;`,
		`(1 << (int)(2))`,
		`echo((complex128)frac), (complex128)frac, (nint)/* low */ (-7), n + (nint)/* low */ (-7), a == (complex128)frac)`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a constant of another kind in its slot: missing %q", want)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}

// TestConstantMinMaxBeyondItsOperandsType pins a constant min or max call with an operand its type does not hold: the
// call is written as its value, where the operand's cast to the call's type cut it, and a call whose operands all fit
// keeps its form. The behavioral program MinMaxBuiltin runs the forms.
func TestConstantMinMaxBeyondItsOperandsType(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/minmaxconst\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type delta int8

const (
	bigRune = 'z' << 32
	big     = 1 << 40
	small   = 'a'
)

func main() {
	var u uint8 = min(big, 200)
	var d delta = max(-big, -5)
	fmt.Println(u, d, min(bigRune, 3), min(1<<41, big), min(small, 3))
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "minmaxconst", "main.cs"))

	for _, want := range []string{
		`uint8 u = (uint8)(/* min(big, 200) */ 200);`,
		`delta d = (delta)(/* max(-big, -5) */ (-5));`,
		`(rune)(/* min(bigRune, 3) */ 3)`,
		`min((rune)(small), (rune)3)`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a constant min or max beyond its operand's type: missing %q", want)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}
