// sliceToNamedArray_test.go - Gbtc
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

// Go 1.20's slice-to-array VALUE conversion, T(s), and Go 1.17's slice-to-array-POINTER conversion, (*T)(s), where T
// is a DEFINED array type: golang.org/x/net quic's `statelessResetToken(p.statelessResetToken)` over a [16]byte, which
// was a plain `(statelessResetToken)s` cast, CS0030. The defined type's [GoType("[N]E")] wrapper converts only from
// array<E>, and without a copy, so the value form wraps golib's copy constructor and the pointer form wraps its
// aliasing window: the pointer still shares the slice's storage in both directions. The behavioral row
// SliceToNamedArray proves the semantics; this test pins the emission at each site, with the unnamed and alias targets
// as controls that must not move.

func convertSliceToNamedArrayFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/slicenamedarray\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type token [4]byte

type elem int32

type pair [2]elem

type bytesT []byte

type plain = [4]byte

type params struct{ resetToken []byte }

func (t token) sum() int { return int(t[0]) }

func value(s []byte) token { return token(s) }

func field(p params) token { return token(p.resetToken) }

func receiver(s []byte) int { return token(s).sum() }

func namedSource(b bytesT) token { return token(b) }

func namedElem(s []elem) pair { return pair(s) }

func pointer(s []byte) *token { return (*token)(s) }

func pointerNamedSource(b bytesT) *token { return (*token)(b) }

func unnamedValue(s []byte) [4]byte { return [4]byte(s) }

func aliasValue(s []byte) plain { return plain(s) }

func unnamedPointer(s []byte) *[4]byte { return (*[4]byte)(s) }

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

	return readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "slicenamedarray", "main.cs"))
}

func TestSliceToNamedArrayConversion(t *testing.T) {
	isolateConverterPathGlobals(t)
	mainCs := convertSliceToNamedArrayFixture(t)

	cases := []struct {
		function string
		want     string
		reason   string
	}{
		{"value", "(token)new array<byte>(s, 4)", "the value form copies through golib's checked constructor, then wraps"},
		{"field", "(token)new array<byte>(p.resetToken, 4)", "the quic shape: a []byte struct field"},
		{"receiver", "((token)new array<byte>(s, 4)).sum()", "the wrap stays parenthesized under a member access"},
		{"namedSource", "(token)new array<byte>(b, 4)", "a defined slice type converts to slice<E> implicitly"},
		{"namedElem", "(pair)new array<elem>(s, 2)", "a defined element type is the array's element"},
		{"pointer", "Ꮡ((token)array<byte>.Alias(s, 4))", "the pointer form wraps the ALIASING window, never a copy"},
		{"pointerNamedSource", "Ꮡ((token)array<byte>.Alias(b, 4))", "a defined slice source reaches the slice arm, not the uintptr one"},
		{"unnamedValue", "return new array<byte>(s, 4);", "control: an unnamed target is unchanged"},
		{"aliasValue", "return new array<byte>(s, 4);", "control: an alias of an unnamed target is unchanged"},
		{"unnamedPointer", "return Ꮡ(array<byte>.Alias(s, 4));", "control: an unnamed pointer target is unchanged"},
	}

	for _, c := range cases {
		body := emittedDeclarationLine(t, mainCs, c.function)

		if !strings.Contains(body, c.want) {
			t.Errorf("%s: want %q (%s); emitted:\n%s", c.function, c.want, c.reason, body)
		}
	}
}

// emittedDeclarationLine returns the one emitted line declaring the named function: each fixture function is a one-line
// body, so its declaration line is the whole site, read at ITS OWN function rather than anywhere in the file.
func emittedDeclarationLine(t *testing.T, mainCs string, name string) string {
	t.Helper()

	for _, line := range strings.Split(strings.ReplaceAll(mainCs, "\r\n", "\n"), "\n") {
		if strings.Contains(line, "internal static ") && strings.Contains(line, " "+name+"(") {
			return line
		}
	}

	t.Fatalf("no emitted declaration of %q; emission:\n%s", name, mainCs)

	return ""
}
