// genericNumericConversionRecord_test.go - Gbtc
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

// TestGenericNumericConversionRecordDeclined pins the conversions between generic defined basic types of different
// packages where neither is the other's written base: `lib.ID[user](mu)` over `type MU[T any] lib.UID[T]`,
// `MID[user](lib.UID[user](11))`, `lib.ID[string](t)` over `type Top[T any] mid.MidID[T]`, a local `type MD[T any] int`,
// the non-generic `MP` to and from an instantiation, and `lib.ID[T](m)` inside a generic function. Each site hops
// through the basic underlying, `(lib.ID<user>)(nint)mu`, and records no GoImplicitConv: no operator over a generic
// operand compiles (a closed host is CS0264 and CS0556, an open record names an unbound T, CS0246, and a type argument
// less accessible than the operator is CS0056/CS0057), and the generator's errors failed the package. A non-generic
// pair keeps its record, the control.
func TestGenericNumericConversionRecordDeclined(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/genericconv\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type ID[T any] int

func (id ID[T]) Next() ID[T] { return id + 1 }

type UID[T any] ID[T]

type Plain int
`)
	writeModuleFile(t, filepath.Join(appDir, "mid", "mid.go"), `package mid

import "example.com/genericconv/lib"

type MidID[T any] lib.ID[T]
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"example.com/genericconv/lib"
	"example.com/genericconv/mid"
)

type user struct{}

type MID[T any] lib.ID[T]

type MU[T any] lib.UID[T]

type MD[T any] int

type Top[T any] mid.MidID[T]

type MP int

type MQ int

func toID[T any](m MU[T]) lib.ID[T] { return lib.ID[T](m) }

func main() {
	mu := MU[user](3)
	md := MD[user](2)
	t := Top[string](5)
	mp := MP(4)
	println(int(lib.ID[user](mu)), int(MID[user](lib.UID[user](11))), int(lib.ID[user](md)), int(MD[user](lib.ID[user](8))))
	println(int(lib.ID[string](t)), int(Top[string](lib.ID[string](6))), int(lib.ID[user](mp)), int(MP(lib.ID[user](9))))
	println(int(toID(MU[int](7))), int(lib.Plain(MQ(1))))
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

	mainDir := filepath.Join(options.go2csPath, "src", "example.com", "genericconv")
	mainCS := readGenerated(t, filepath.Join(mainDir, "main.cs"))
	infoCS := readGenerated(t, filepath.Join(mainDir, "package_info.cs"))

	var records []string

	for _, line := range strings.Split(infoCS, "\n") {
		if strings.Contains(line, "[assembly: GoImplicitConv<") {
			records = append(records, strings.TrimSpace(line))
		}
	}

	// The control: a non-generic pair across the package boundary keeps its record.
	if len(records) != 1 || !strings.Contains(records[0], "MQ") || !strings.Contains(records[0], "lib.Plain") {
		t.Errorf("package_info.cs must record exactly the non-generic MQ <-> lib.Plain conversion, got %d:\n  %s",
			len(records), strings.Join(records, "\n  "))
	}

	for _, want := range []string{
		"(lib.ID<user>)(nint)mu",
		"(MID<user>)(nint)((lib.UID<user>)11)",
		"(lib.ID<user>)(nint)md",
		"(lib.ID<@string>)(nint)t",
		"(lib.ID<user>)(nint)mp",
		"(lib.ID<T>)(nint)m",
	} {
		if !strings.Contains(mainCS, want) {
			t.Errorf("main.cs is missing the conversion through the underlying\n  %s\n%s", want, mainCS)
		}
	}
}
