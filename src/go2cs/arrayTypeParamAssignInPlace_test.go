// arrayTypeParamAssignInPlace_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the in-place copy of an assignment to a type parameter's array. In Go an array IS its storage: `a[1] = z`
// copies z's elements INTO a's row, so a pointer, a slice or an element address taken from that row beforehand still
// names it. A concrete array takes golib's in-place `a[1].Assign(z)` (valueAssignInPlace); a type parameter whose core
// type is an array took the swap `a[1] = z.ΔCopy();`, which REPLACED the row's storage and left everything taken from it
// on the old one -- a silent stale pointer. It now takes golib's in-place copy for a location known only as a type
// argument, `GoValueAssign.CopyInto(ref a[1], z)`, for a row, a whole array, a literal, a swap and a compound use alike.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAnAssignmentToATypeParameterArrayCopiesInPlace(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/tparrassign\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type outer struct{ v int }

func faRow[A ~[2]B, B ~[3]int](v int) int {
	var a A
	var z B
	p := &a[1][2]
	a[1] = z
	*p = v
	return a[1][2]
}

func faLit[A ~[2]B, B ~[3]int](v int) int {
	var a A
	p := &a[1][2]
	a[1] = B{}
	*p = v
	return a[1][2]
}

func faSwap[A ~[2]B, B ~[3]int](v int) int {
	var a A
	p := &a[1][2]
	a[1], a[0] = a[0], a[1]
	*p = v
	return a[1][2]
}

func faSlice[A ~[2]B, B ~[3]int](v int) int {
	var a A
	var z B
	s := a[1][:]
	a[1] = z
	s[2] = v
	return a[1][2]
}

func faAdd[A ~[2]B, B ~[3]int](v int) int {
	var a A
	var z B
	z[2] = 700
	p := &a[1][2]
	a[1] = z
	*p += v
	return a[1][2]
}

func faWhole[A ~[2]outer](v int) int {
	var a, z A
	p := &a[1].v
	a = z
	*p = v
	return a[1].v
}

func faConcrete(v int) int {
	var a [2][3]int
	var z [3]int
	p := &a[1][2]
	a[1] = z
	*p = v
	return a[1][2]
}

func main() {
	_, _, _ = faRow[[2][3]int](4), faLit[[2][3]int](5), faSwap[[2][3]int](6)
	_, _, _ = faSlice[[2][3]int](7), faAdd[[2][3]int](407), faWhole[[2]outer](4)
	_ = faConcrete(4)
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "tparrassign", "main.cs"))
	const copyInto = "global::go.golib.GoValueAssign.CopyInto("

	arms := []struct {
		function string
		want     []string
		refuse   []string
	}{
		{"faRow", []string{copyInto + "ref a[1], z);"}, []string{"a[1] = z"}},
		{"faLit", []string{copyInto + "ref a[1], new B{});"}, []string{"a[1] = new B{}"}},
		// The swap takes each location by ref first and copies each operand, as a concrete array's swap does: an
		// operand read as it stands would share the row the first copy overwrites.
		{"faSwap", []string{"ref var aᴛ1 = ref a[1];", "ref var aᴛ3 = ref a[0];", "(var aᴛ2, var aᴛ4) = (a[0].ΔCopy(), a[1].ΔCopy());",
			copyInto + "ref aᴛ1, aᴛ2);", copyInto + "ref aᴛ3, aᴛ4);"}, []string{"(a[1], a[0]) = (a[0], a[1]);"}},
		{"faSlice", []string{copyInto + "ref a[1], z);"}, []string{"a[1] = z"}},
		{"faAdd", []string{copyInto + "ref a[1], z);"}, []string{"a[1] = z"}},
		{"faWhole", []string{copyInto + "ref a, z);"}, []string{"a = z"}},
		// A concrete array keeps its own in-place Assign.
		{"faConcrete", []string{"a[1].Assign(z);"}, []string{"CopyInto"}},
	}

	for _, arm := range arms {
		body := unitFunction(t, mainCs, arm.function)

		for _, want := range arm.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s: want %q in\n%s", arm.function, want, body)
			}
		}

		for _, refuse := range arm.refuse {
			if strings.Contains(body, refuse) {
				t.Errorf("%s: want no %q in\n%s", arm.function, refuse, body)
			}
		}
	}
}
