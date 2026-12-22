// signedBigConst_test.go - Gbtc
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

// TestSignedAndBigNamedConstants pins three forms of a named constant that built and gave another value, or did not
// build: a variable declared from a rune constant expression has type rune, not golib's wrapper; a constant past 64
// bits goes in as a literal where .NET's truncating conversion differs from Go's rounding; and a sign before such a
// constant folds, since a negated BigInteger converts to no numeric type implicitly. The behavioral program
// SignedBigConstants runs them, with golib's unary plus.
func TestSignedAndBigNamedConstants(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/signedbig\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type deg float64

const (
	first = 'a'
	huge  = 1 << 70
	odd   = 1<<70 + 1<<18 - 1
)

func main() {
	next := first + 1
	flip := ^first
	conv := rune(first) + 1
	var a float64 = odd
	var b float64 = huge
	var c float64 = -huge
	var d float32 = +(huge)
	var e deg = -huge
	var f complex128 = -huge
	var g complex128 = odd
	var h float64 = +huge
	x := 1.5
	fmt.Println(next, flip, conv, a, b, c, d, e, f, g, h, x-odd, x < huge)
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "signedbig", "main.cs"))

	for _, want := range []string{
		`rune next = first + 1;`,
		`rune flip = ~first;`,
		`var conv = (rune)first + 1;`,
		`float64 a = /* odd */ 1.1805916207174116e+21D;`,
		`float64 b = (float64)huge;`,
		`float64 c = /* -huge */ -1.1805916207174113e+21D;`,
		`float32 d = /* +(huge) */ 1.1805916e+21F;`,
		`deg e = /* -huge */ -1.1805916207174113e+21D;`,
		`complex128 f = /* -huge */ -1.1805916207174113e+21D;`,
		`float64 h = /* +huge */ 1.1805916207174113e+21D;`,
		`complex128 g = /* odd */ 1.1805916207174116e+21D;`,
		`x - (float64)/* odd */ 1.1805916207174116e+21D, x < (float64)huge)`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a signed or big named constant: missing %q", want)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}
