// inlineArrayValueRead_test.go - Gbtc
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

// TestInlineArrayForeignValueReads holds which uses of another package's inline array read a value (`x.f.ΔCopy()`) and
// which keep the member. Before it, `d := x.f` was `x.f.Clone()` (CS1061), an argument and `d = x.f` handed the member
// to an array<T> (CS1503), and a func literal that sliced the field named a box of its snapshot (CS0103). The
// behavioral row InlineArrayFields runs the same shapes against Go.
func TestInlineArrayForeignValueReads(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/inlineread\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "win", "win.go"), `package win

import "unsafe"

type GUID struct {
	Data1 uint32
	Data4 [8]byte
}

func Bytes(g *GUID) []byte { return (*[12]byte)(unsafe.Pointer(g))[:] }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/inlineread/win"
)

type prop struct{ ID win.GUID }

func take(a [8]byte) int { return int(a[0]) }

func reads(p *prop) (r [8]byte) {
	d := p.ID.Data4
	if take(p.ID.Data4) == 1 && d == p.ID.Data4 {
		d[0] = 2
	}
	r = p.ID.Data4
	return p.ID.Data4
}

func members(p *prop) {
	fmt.Println(p.ID.Data4[1], len(p.ID.Data4), p.ID.Data4 == [8]byte{1}, p.ID.Data4 == p.ID.Data4)
	g := win.GUID{Data4: p.ID.Data4}
	for i := range p.ID.Data4 {
		g.Data4[i]++
	}
	copy(g.Data4[:], p.ID.Data4[2:])
}

func closure() []byte {
	var p prop
	f := func() []byte { return p.ID.Data4[:2] }
	return f()
}

func main() {
	p := &prop{}
	fmt.Println(reads(p), len(win.Bytes(&p.ID)), closure())
	members(p)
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "inlineread", "main.cs"))

	for _, arm := range []struct {
		function string
		wants    []string
		never    string
	}{
		{"reads", []string{"var d = p.ID.Data4.ΔCopy();", "take(p.ID.Data4.ΔCopy())", "d == p.ID.Data4.ΔCopy()", "r.Assign(p.ID.Data4.ΔCopy());"}, "Clone()"},
		{"members", []string{"p.ID.Data4[1]", "p.ID.Data4 == new array8<byte>(1)", "p.ID.Data4 == p.ID.Data4", "Data4: p.ID.Data4)"}, "ΔCopy()"},
		{"closure", []string{"Ꮡp.ᏑID.ᏑData4.ΔInlineSlice<byte>()"}, "Ꮡpʗ1"},
	} {
		body := emittedFunctionBody(t, mainCs, arm.function)

		for _, want := range arm.wants {
			if !strings.Contains(body, want) {
				t.Errorf("%s: expected %q, got:\n%s", arm.function, want, body)
			}
		}

		if strings.Contains(body, arm.never) {
			t.Errorf("%s: unexpected %q, got:\n%s", arm.function, arm.never, body)
		}
	}
}
