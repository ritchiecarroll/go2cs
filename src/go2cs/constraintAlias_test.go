// constraintAlias_test.go - Gbtc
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

// TestConstraintThroughAnAliasIsTheInterfaceItNames guards a constraint written through a name C# does not carry: an
// alias of comparable, of a type-set constraint or of an interface literal, a named or inline interface{ comparable },
// and a defined type over a constraint. The declaration emits a comment and no `global using` (`global using CmpAlias
// = go.comparable;` was CS0305), and the constraint is decided by the interface the name stands for: a comparable one
// takes no clause, a type set takes its operators, a method-set alias takes the method-set arm, and another package's
// alias of an interface literal names that package's lift. One line per mechanism. Behavioral ConstraintAliases runs
// the shapes against Go.
func TestConstraintThroughAnAliasIsTheInterfaceItNames(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/cmpalias\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type Key = comparable

type NumStr = interface {
	~int
	String() string
}

func Has[K Key](s []K, k K) bool {
	for _, v := range s {
		if v == k {
			return true
		}
	}
	return false
}
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/cmpalias/lib"
)

type CmpAlias = comparable

type Cmp interface{ comparable }

type Cmp2 Cmp

type Number interface{ ~int | ~float64 }

type NumAlias = Number

type Stringish = fmt.Stringer

type Celsius int

func (c Celsius) String() string { return fmt.Sprint(int(c)) }

func eqAlias[T CmpAlias](a, b T) bool { return a == b }

func eqNamed[T Cmp](a, b T) bool { return a == b }

func eqDefined[T Cmp2](a, b T) bool { return a == b }

func sum[T NumAlias](a, b T) T { return a + b }

func keep[T Stringish](v T) T { return v }

func twice[T lib.NumStr](v T) string { return (v * 2).String() }

func main() {
	_, _, _ = eqAlias(1, 1), eqNamed(2, 2), eqDefined(3, 3)
	_, _, _ = sum(1, 2), keep(Celsius(4)), twice(Celsius(5))
	_ = lib.Has([]int{1}, 1)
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

	outDir := filepath.Join(options.go2csPath, "src", "example.com", "cmpalias")
	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(outDir, "main.cs")), "\r\n", "\n")
	libCs := strings.ReplaceAll(readGenerated(t, filepath.Join(outDir, "lib", "lib.cs")), "\r\n", "\n")
	libInfo := strings.ReplaceAll(readGenerated(t, filepath.Join(outDir, "lib", "package_info.cs")), "\r\n", "\n")

	for _, want := range []struct{ file, text, line string }{
		{"main.cs", mainCs, "// type CmpAlias = comparable\n"},                                          // the alias declaration
		{"main.cs", mainCs, "// type Cmp2 Cmp\n"},                                                       // a defined type over a constraint
		{"lib.cs", libCs, "// type NumStr = interface { ~int; String() string }\n"},                     // a multi-line target on one line
		{"main.cs", mainCs, "internal static bool eqAlias<T>(T a, T b) { return AreEqual(a, b); }\n"},   // an alias of comparable
		{"main.cs", mainCs, "internal static bool eqNamed<T>(T a, T b) { return AreEqual(a, b); }\n"},   // a named interface{ comparable }
		{"main.cs", mainCs, "internal static bool eqDefined<T>(T a, T b) { return AreEqual(a, b); }\n"}, // a defined type over one
		{"main.cs", mainCs, "    where T : /* Number */ IAdditionOperators<T, T, T>,"},                  // an alias of a type set
		{"main.cs", mainCs, "internal static T keep<T>(T v) {\n"},                                       // a method-set alias's arm
		{"main.cs", mainCs, "    where T : example.com.cmpalias.lib_package.NumStrᴛ1<T>, new()\n"},      // an imported literal's lift
		{"lib.cs", libCs, "public static bool Has<K>(slice<K> s, K k) {\n"},                             // an alias across packages
	} {
		if !strings.Contains(want.text, want.line) {
			t.Errorf("a constraint through an alias lost its form: want %q in %s:\n%s", want.line, want.file, want.text)
		}
	}

	for _, unwanted := range []struct{ file, text, line string }{
		{"main.cs", mainCs, "global using CmpAlias"},
		{"main.cs", mainCs, "global using NumAlias"},
		{"lib.cs", libCs, "global using Key"},
		{"lib/package_info.cs", libInfo, `GoTypeAlias("Key"`},
	} {
		if strings.Contains(unwanted.text, unwanted.line) {
			t.Errorf("a name for a constraint-only interface was declared: %q in %s:\n%s", unwanted.line, unwanted.file, unwanted.text)
		}
	}
}
