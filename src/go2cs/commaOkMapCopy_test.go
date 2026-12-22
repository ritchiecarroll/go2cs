// commaOkMapCopy_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards which comma-ok map reads take a copy of the value (commaOkValueCopy). `v, ok := m[k]` over an array, or a struct
// holding one, handed out the map's own array, so a write to v changed the map. A read of any other value keeps its line.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestACommaOkMapReadCopiesAnArrayValue(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/commaok\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type holder struct{ a [2]int }

type plain struct{ s string }

func ckArray(m map[int][2]int) int { v, ok := m[1]; v[0] = 9; _ = ok; return v[0] }

func ckVar(m map[int][2]int) int { var v, ok = m[1]; v[0] = 9; _ = ok; return v[0] }

func ckStruct(m map[int]holder) int { v, ok := m[1]; v.a[0] = 9; _ = ok; return v.a[0] }

func ckAssign(m map[int][2]int) (n int) { var v [2]int; var ok bool; v, ok = m[1]; _ = ok; v[0] = 9; return v[0] }

func ckBlank(m map[int][2]int) bool { _, ok := m[1]; return ok }

func ckInt(m map[int]int) int { v, ok := m[1]; _ = ok; return v }

func ckPlain(m map[int]plain) string { v, ok := m[1]; _ = ok; return v.s }

func ckSlice(m map[int][]int) int { v, ok := m[1]; _ = ok; v[0] = 9; return v[0] }

func ckPointer(m map[int]*[2]int) int { v, ok := m[1]; _ = ok; v[0] = 9; return v[0] }

func ckGeneric[V any](m map[int]V) (V, bool) { v, ok := m[1]; return v, ok }

func ckCore[M ~map[int]V, V any](m M) V { v, ok := m[1]; _ = ok; return v }

func ckNamed[V any](m map[int]V) (v V, ok bool) { v, ok = m[1]; return }

func ckRead[V comparable](m map[int]V, w V) bool { v, ok := m[1]; return ok && v == w }

func ckInts[V ~int | ~string](m map[int]V) V { v, ok := m[1]; _ = ok; return v }

func main() {
	m := map[int][2]int{1: {1, 2}}
	_, _, _, _ = ckArray(m), ckVar(m), ckAssign(m), ckBlank(m)
	_ = ckStruct(map[int]holder{1: {}})
	_, _, _ = ckInt(map[int]int{}), ckPlain(map[int]plain{}), ckSlice(map[int][]int{1: {1}})
	_ = ckPointer(map[int]*[2]int{1: {1, 2}})
	_, _ = ckGeneric(m)
	_ = ckCore(m)
	_, _ = ckNamed(m)
	_ = ckRead(m, [2]int{1, 2})
	_ = ckInts(map[int]int{})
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "commaok", "main.cs"))
	read := ", " + OverloadDiscriminator + "]"
	copied := read + "." + ValueCopyMethod + "();"

	arms := []struct {
		function string
		copies   bool
	}{
		{"ckArray", true},
		{"ckVar", true},
		{"ckStruct", true},
		// The statement copies into v's own storage, and nothing receives a blank's value.
		{"ckAssign", false},
		{"ckBlank", false},
		// No array: the line is Go's.
		{"ckInt", false},
		{"ckPlain", false},
		{"ckSlice", false},
		{"ckPointer", false},
		// A type parameter may be an array. The read takes the one copy, so the return hands v on as it is.
		{"ckGeneric", true},
		{"ckCore", true},
		{"ckNamed", true},
		// Only read, and nothing can write the map meanwhile, or a constraint that admits no array.
		{"ckRead", false},
		{"ckInts", false},
	}

	for _, arm := range arms {
		body := unitFunction(t, mainCs, arm.function)

		if !strings.Contains(body, read) {
			t.Errorf("%s: no comma-ok read in\n%s", arm.function, body)
		}

		if got := strings.Contains(body, copied); got != arm.copies {
			t.Errorf("%s: copies = %v, want %v in\n%s", arm.function, got, arm.copies, body)
		}

		if arm.copies && strings.Count(body, "."+ValueCopyMethod+"()") != 1 {
			t.Errorf("%s: want one copy in\n%s", arm.function, body)
		}
	}
}
