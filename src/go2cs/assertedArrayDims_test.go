// assertedArrayDims_test.go - Gbtc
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

// A Go array's length is part of its type and C# spells every [N]E as array<E>, so an assertion states the asserted
// type's lengths: outermost first along its element chain, a map key's as keyDims, a func signature's as GoSigDims'
// text, and a type parameter's through its companion. A type with none keeps the form it had.
func TestAssertedArrayDims(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/asserteddims\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type quad [4]int

type rows [][3]int

type box interface{}

func as[T any](typed any) (T, bool) {
	t, ok := typed.(T)
	return t, ok
}

func plain[T any](generic any) T { return generic.(T) }

func single(a any, b box) {
	fmt.Println(a.([4]int), a.([2][3]string), a.([][16]byte), a.(*[5]int), a.(chan [6]int))
	fmt.Println(a.(map[string][7]int), a.(map[[8]int]bool), a.(map[[9]int][10]int), a.([][]map[[11]int]*[12]int))
	fmt.Println(b.([13]int), a.(func([14]int)), a.([15]quad))
	fmt.Println(a.(quad), a.([]quad), a.(rows), a.([]int), a.(map[string]int), a.(struct{ a [3]int }))
}

func switched(s any) int {
	switch v := s.(type) {
	case [2]int:
		return v[0]
	case [2][3]int:
		return v[0][0]
	case [][2]int:
		return len(v)
	case [][3]int:
		return len(v)
	case func([2]int):
		return 1
	case func([3]int):
		return 2
	case rows:
		return len(v)
	}
	return 0
}

func main() {
	single(nil, nil)
	fmt.Println(switched(nil))
	fmt.Println(as[[3]int](nil))
	fmt.Println(as[int](nil))
	fmt.Println(plain[int](1))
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "asserteddims", "main.cs"))

	for _, want := range []struct{ line, why string }{
		{"a._<array<nint>>(4)", "a plain array"},
		{"a._<array<array<@string>>>(2, 3)", "a nested array, outermost first"},
		{"a._<slice<array<byte>>>(16)", "a slice element"},
		{"a._<ж<array<nint>>>(5)", "a pointee"},
		{"a._ᶜʰ<channel<array<nint>>>([GoChanDir.Both], dims: [6])", "a channel element, whose direction is stated with it"},
		{"a._<map<@string, array<nint>>>(7)", "a map value"},
		{"a._<map<array<nint>, bool>>(keyDims: [8])", "a map key"},
		{"a._<map<array<nint>, array<nint>>>(keyDims: [9], 10)", "a map key and its value"},
		{"(keyDims: [11], 12)", "a chain that reaches a map"},
		{"b._<box, array<nint>>(13)", "a source that can be named"},
		{"a._ᶠ<Action<array<nint>>>(\"func([14])\")", "a func signature"},
		{"a._<array<quad>>(15)", "the chain ends at a named type"},
		{"a._<quad>()", "a named array is its own C# type"},
		{"a._<slice<quad>>()", "as is one behind a slice"},
		{"a._<rows>()", "a named type that holds an array"},
		{"a._<slice<nint>>()", "no array"},
		{"a._<map<@string, nint>>()", "no array in either side"},
		{"case array<nint> v when v.Length == 2:", "a plain array label keeps its type pattern"},
		{"case {} Δv when Δv._<array<array<nint>>>(out var v, 2, 3):", "a nested array label"},
		{"case {} Δv when Δv._<slice<array<nint>>>(out var v, 2):", "a slice label"},
		{"case {} Δv when Δv._<slice<array<nint>>>(out var v, 3):", "its sibling of another length"},
		{"(out var v, \"func([2])\"):", "a func label"},
		{"(out var v, \"func([3])\"):", "its sibling of another length"},
		{"case rows v:", "a named label"},
		{"typed._<T>(ᐧ, Tᴀ.Dims)", "a type parameter given an array carries its lengths"},
		{"generic._<T>([])", "one given none says that its argument decides"},
	} {
		if !strings.Contains(mainCs, want.line) {
			t.Errorf("missing %q (%s) in:\n%s", want.line, want.why, mainCs)
		}
	}
}
