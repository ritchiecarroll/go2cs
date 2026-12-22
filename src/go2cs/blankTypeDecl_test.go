// blankTypeDecl_test.go - Gbtc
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

// TestBlankTypeDeclarationIsAComment pins that a type named `_` emits no C# type. Go checks it when the package compiles
// and no code can name it, but two of them were one C# type declared twice, and the generated constructor `_(…)` does
// not parse (CS1520). The behavioral program BlankTypeDecl runs each form.
func TestBlankTypeDeclarationIsAComment(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/blanktype\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"
	"unsafe"
)

type point struct{ x, y int64 }

type _ [16 - unsafe.Sizeof(point{})]byte
type _ [unsafe.Sizeof(point{}) - 16]byte
type _ struct {
	point
	n int
}
type _ = point
type _[T any] struct{ item T }

func local() {
	type _ int
}

func main() {
	local()
	fmt.Println(point{1, 2})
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "blanktype", "main.cs"))

	for _, want := range []string{
		`// type _ [16 - unsafe.Sizeof(point{})]byte`,
		`// type _ [unsafe.Sizeof(point{}) - 16]byte`,
		`// type _ struct { point; n int }`,
		`// type _ = point`,
		`// type _[T any] struct{ item T }`,
		`    // type _ int`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a type declaration named _: missing %q", want)
		}
	}

	for _, unwanted := range []string{
		`struct _`,
		`using _`,
		`main__`,
	} {
		if strings.Contains(cs, unwanted) {
			t.Errorf("a type declaration named _: found %q", unwanted)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}
