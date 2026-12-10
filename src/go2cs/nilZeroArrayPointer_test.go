// nilZeroArrayPointer_test.go - Gbtc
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

// Go 1.17's slice-to-array-POINTER conversion of a NIL slice: "if the slice is nil, the result is a nil pointer".
// Only a zero-length target can reach it, since a nil slice has length 0 and any longer target panics first. The
// pointer form boxed golib's aliasing window, Ꮡ(array<T>.Alias(s, 0)), and Alias maps a nil slice to an empty
// array, so (*[0]T)(nilSlice) == nil read false where Go reads true, with no diagnostic. A zero-length pointer form
// now calls array<T>.AliasPointer(s, 0), which returns nil for a nil slice and evaluates s once; a defined target
// passes the defined type's conversion. The behavioral row NilZeroArrayPointer proves the semantics; this test pins
// the emission, with every non-zero length and both value forms as controls that must not move.

func convertNilZeroArrayPointerFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/nilzeroarrayptr\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type z0 [0]int

type t4 [4]byte

func get() []int { return nil }

func ptrUnnamed(s []int) *[0]int { return (*[0]int)(s) }

func ptrNamed(s []int) *z0 { return (*z0)(s) }

func ptrCall() *[0]int { return (*[0]int)(get()) }

func ptrUnnamed4(s []byte) *[4]byte { return (*[4]byte)(s) }

func ptrNamed4(s []byte) *t4 { return (*t4)(s) }

func valUnnamed(s []int) [0]int { return [0]int(s) }

func valNamed(s []int) z0 { return z0(s) }

func main() {}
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

	return readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "nilzeroarrayptr", "main.cs"))
}

func TestNilZeroArrayPointerConversion(t *testing.T) {
	isolateConverterPathGlobals(t)
	mainCs := convertNilZeroArrayPointerFixture(t)

	cases := []struct {
		function string
		want     string
		reason   string
	}{
		{"ptrUnnamed", "return array<nint>.AliasPointer(s, 0);", "a zero-length pointer form is nil for a nil slice"},
		{"ptrNamed", "return array<nint>.AliasPointer(s, 0, static ᴛ => (z0)ᴛ);", "a defined target passes its own conversion"},
		{"ptrCall", "return array<nint>.AliasPointer(get(), 0);", "the operand is evaluated once"},
		{"ptrUnnamed4", "return Ꮡ(array<byte>.Alias(s, 4));", "control: a non-zero length cannot see a nil slice"},
		{"ptrNamed4", "return Ꮡ((t4)array<byte>.Alias(s, 4));", "control: a non-zero defined target is unchanged"},
		{"valUnnamed", "return new array<nint>(s, 0);", "control: the value form is a zero-length array in Go too"},
		{"valNamed", "return (z0)new array<nint>(s, 0);", "control: the defined value form is unchanged"},
	}

	for _, c := range cases {
		body := emittedDeclarationLine(t, mainCs, c.function)

		if !strings.Contains(body, c.want) {
			t.Errorf("%s: want %q (%s); emitted:\n%s", c.function, c.want, c.reason, body)
		}
	}
}
