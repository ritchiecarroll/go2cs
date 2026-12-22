// genericNamedBasicBase_test.go - Gbtc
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

// TestDefinedTypeOverGenericNamedBasicFlattens pins the declaration of a defined type written over an INSTANTIATED
// generic named basic type: `type UID[T any] ID[T]` with `type ID[T any] int`, a two-parameter `UKey[K, V]` over
// `Key[K, V]`, the non-generic `type IntID ID[int]`, and both shapes over another package's base. Each takes the form
// `type P Plain` already takes, a wrapper of the basic underlying (`/*num:nint*/`, `/*@string*/`), and none of the
// base's methods, as Go has it. Wrapping the instantiation (`/*ID<T>*/`) gave a type that converted neither to nor from
// the number, so int(u) and ID[T](u) were CS0030. A defined type over a generic STRUCT keeps its wrapper of the
// instantiation, which forwards the fields.
func TestDefinedTypeOverGenericNamedBasicFlattens(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/genericbase\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type ID[T any] int

func (id ID[T]) Next() ID[T] { return id + 1 }

type Key[K comparable, V any] string

type UID[T any] ID[T]

func (u UID[T]) Int() int { return int(u) }

type UKey[K comparable, V any] Key[K, V]

type IntID ID[int]

type Pair[T any] struct{ A T }

type PairOf[T any] Pair[T]
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "example.com/genericbase/lib"

type user struct{}

type MID[T any] lib.ID[T]

type MIntID lib.ID[int]

func main() {
	u := lib.UID[user](4)
	m := MID[user](lib.ID[user](u))
	println(u.Int(), int(m), int(lib.IntID(2)), int(MIntID(3)), len(lib.UKey[int, string]("k")), lib.PairOf[int]{A: 1}.A)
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

	libCS := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "genericbase", "lib", "lib.cs"))
	mainCS := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "genericbase", "main.cs"))

	for _, want := range []string{
		"partial struct UID<T> /*num:nint*/;",
		"partial struct UKey<K, V> /*@string*/",
		"partial struct IntID /*num:nint*/;",
		"partial struct PairOf<T> /*Pair<T>*/;",
	} {
		if !strings.Contains(libCS, want) {
			t.Errorf("lib.cs is missing the declaration\n  %s\n%s", want, libCS)
		}
	}

	for _, want := range []string{
		"partial struct MID<T> /*num:nint*/;",
		"partial struct MIntID /*num:nint*/;",
	} {
		if !strings.Contains(mainCS, want) {
			t.Errorf("main.cs is missing the declaration\n  %s\n%s", want, mainCS)
		}
	}

	for _, refuse := range []string{"/*ID<", "/*Key<"} {
		if strings.Contains(libCS, refuse) {
			t.Errorf("lib.cs wraps a generic named basic type instead of its basic underlying\n  %s\n%s", refuse, libCS)
		}
	}

	if strings.Contains(mainCS, "gdlib_package.ID<") || strings.Contains(mainCS, "lib_package.ID<") {
		t.Errorf("main.cs wraps a foreign generic named basic type instead of its basic underlying\n%s", mainCS)
	}
}
