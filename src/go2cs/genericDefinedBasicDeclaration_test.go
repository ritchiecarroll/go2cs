// genericDefinedBasicDeclaration_test.go - Gbtc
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

// TestGenericDefinedBasicTypeDeclaresItsTypeParameters pins the declaration of a generic defined type over a basic type
// (`type ID[T any] int`, NOTE4). The use sites render `ID<T>` through their own type resolution, so a declaration
// without the type-parameter list is a non-generic struct that every use names with type arguments: CS0308. The array
// and map shells already carried the list (TestGenericDefinedMapAndChanShellsKeepTheirTypeParameters); the struct shell
// now carries it too, with the constraints. A non-generic defined type and the array shell keep their forms.
func TestGenericDefinedBasicTypeDeclaresItsTypeParameters(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/gendefined\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type ID[T any] int

func (id ID[T]) Next() ID[T] { return id + 1 }

type Key[K comparable, V any] string

type Small[T ~int | ~int8] uint8

func Grow[T ~int | ~int8](s Small[T], by T) Small[T] { return s + Small[T](by) }

type Plain int

type Arr[T any] [2]T
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "example.com/gendefined/lib"

type user struct{}

func main() {
	var a lib.Arr[int]
	println(lib.ID[user](1).Next(), lib.Key[int, string]("k"), lib.Grow[int8](3, 4), lib.Plain(2), a[0])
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

	libCS := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "gendefined", "lib", "lib.cs"))

	for _, want := range []string{
		"partial struct ID<T> /*num:nint*/;",
		"partial struct Key<K, V> /*@string*/",
		"partial struct Small<T> /*num:uint8*/",
		"partial struct Plain /*num:nint*/;",
		"partial struct Arr<T> /*[2]T*/;",
	} {
		if !strings.Contains(libCS, want) {
			t.Errorf("lib.cs is missing the declaration\n  %s\n%s", want, libCS)
		}
	}

	for _, refuse := range []string{
		"partial struct ID /*",
		"partial struct Key /*",
		"partial struct Small /*",
	} {
		if strings.Contains(libCS, refuse) {
			t.Errorf("lib.cs declares a generic defined type without its type parameters\n  %s\n%s", refuse, libCS)
		}
	}
}
