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
