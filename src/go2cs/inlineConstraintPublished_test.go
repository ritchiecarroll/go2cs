// inlineConstraintPublished_test.go - Gbtc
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

// An inline constraint naming its own parameter, declared in ANOTHER package: `lib.Ord[T interface{ Less(T) bool }]`
// and `lib.Min[T interface{ Less(T) bool }]`, instantiated from main. lib lifts each to a generic interface (`Ord_T<T>`,
// `Min_T<T>`), but an importer could not name the lift, so it kept the anonymous form: every value instantiation was
// CS0315 and every pointer one CS0311. lib now publishes each lift BY DECLARATION (GoInlineConstraintLift: owner, type
// parameter index, lift), and main reads it, finding the declaration by the type parameter itself: the value records
// its implementation of the lift and the pointer takes the lift's generic proxy (foreignConstraintProxy).
//
// Ord holds its parameter behind a func, which keeps it on the proxy; Held holds it in a field, and Min is exported, so
// both take a shape witness, which names the published lift too.
//
// lib.Show's inline constraint captures no parameter; it is published the same way, for an importer's constraint proxy.

func TestForeignInlineConstraintTakesThePublishedLift(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fic\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type Ord[T interface{ Less(T) bool }] struct{ New func() T }

func (o Ord[T]) Below(t T) bool { return o.New().Less(t) }

type Held[T interface{ Less(T) bool }] struct{ V T }

func (h Held[T]) Below(t T) bool { return h.V.Less(t) }

func Min[T interface{ Less(T) bool }](a, b T) T {
	if b.Less(a) {
		return b
	}

	return a
}

func Show[T interface{ Name() string }](t T) string { return t.Name() }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/fic/lib"
)

type age int

func (a age) Less(b age) bool { return a < b }

type node struct{ k int }

func (n *node) Less(o *node) bool { return n.k < o.k }

func main() {
	three := func() age { return 3 }
	one := func() *node { return &node{1} }
	fmt.Println(lib.Ord[age]{New: three}.Below(5), lib.Ord[*node]{New: one}.Below(&node{0}), lib.Min(age(2), age(1)))
	fmt.Println(lib.Held[age]{V: 3}.Below(5), lib.Held[*node]{V: &node{1}}.Below(&node{0}))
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

	dir := filepath.Join(options.go2csPath, "src", "example.com", "fic")
	libInfo := readGenerated(t, filepath.Join(dir, "lib", "package_info.cs"))
	mainCS := readGenerated(t, filepath.Join(dir, "main.cs"))
	mainInfo := readGenerated(t, filepath.Join(dir, "package_info.cs"))

	for _, arm := range []struct {
		name, text, want string
	}{
		{"lib publishes the type's lift", libInfo, `[assembly: GoInlineConstraintLift("Ord", 0, "Ord_T")]`},
		{"lib publishes the function's lift, the type's of an equal constraint", libInfo, `[assembly: GoInlineConstraintLift("Min", 0, "Ord_T")]`},
		{"a value records its implementation of the lift", mainInfo, "[assembly: GoImplement<age, go.example.com.fic.lib_package.Ord_T<age>>]"},
		{"an exported function's value argument takes lib's dynamic witness", mainCS, "lib.Min<age, lib.Ord_TΔshapeDyn<age, age>>("},
		{"a pointer takes the lift's generic proxy", mainCS, "new lib.Ord<lib.жOrd_T<node>>("},
		{"a type that holds its parameter keeps the box", mainCS, "new lib.Held<ж<node>, lib.Ord_TΔshapeDyn<ж<node>, ж<node>>>("},
		{"and binds it", mainInfo, "[assembly: GoImplement<node, go.example.com.fic.lib_package.Ord_T<node>>(ConstraintProxy = true)]"},
	} {
		if !strings.Contains(arm.text, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	// One that captures no parameter is published too: an importer's constraint proxy names it (`lib.Show_T`).
	if !strings.Contains(libInfo, `GoInlineConstraintLift("Show", 0, "Show_T")`) {
		t.Errorf("a lift that captures no parameter is not published by declaration")
	}

	if t.Failed() {
		t.Logf("main.cs:\n%s", mainCS)
	}
}
