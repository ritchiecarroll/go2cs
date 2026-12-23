// boolTypeParam_test.go - Gbtc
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

// TestBoolTypeParamConverts reads the emission of `[T ~bool]`: a bool that Go types as T goes through BoolToType<T>, a T that
// C# needs as a bool through TypeToBool, and a value that is a bool on both sides through neither. The constant is the
// silent one: AreEqual(v, true) built, and was false for every defined bool type.
func TestBoolTypeParamConverts(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/boolnot\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Flag bool

func not[T ~bool](a T) T { return !a }

func and[T ~bool](a, b T) T { return a && b }

func same[T ~bool](a, b T) bool { return a == b }

func isTrue[T ~bool](v T) bool { return v == true }

func pick[T ~bool](v T, on bool) (T, bool) {
	if v {
		return T(on), bool(v)
	}

	return on != false, !on
}

func own[T ~bool](v T) bool { _, ok := any(v).(T); return ok }

func main() {
	fmt.Println(own(Flag(true)))
	fmt.Println(not(Flag(true)), and(Flag(true), Flag(false)), same(Flag(true), Flag(true)), isTrue(Flag(true)))
	fmt.Println(pick(Flag(true), false))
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

	dir := filepath.Join(options.go2csPath, "src", "example.com", "boolnot")
	main := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, arm := range []struct {
		name, want string
	}{
		{"not", "{ return builtin.BoolToType<T>(!builtin.TypeToBool(a)); }"},
		{"and", "{ return builtin.BoolToType<T>(builtin.TypeToBool(a) && builtin.TypeToBool(b)); }"},
		{"two values", "{ return AreEqual(a, b); }"},
		{"a constant", "{ return AreEqual(v, builtin.BoolToType<T>(true)); }"},
		{"a condition", "if (builtin.TypeToBool(v)) {"},
		{"conversions", "return (builtin.BoolToType<T>(on), builtin.TypeToBool(v));"},
		{"a bool typed T, and one that is not", `return (builtin.BoolToType<T>(on != false), !on);`},
		{"a conversion to an interface keeps the type argument's own type", "= ((any)v)._<T>("},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	if t.Failed() {
		t.Logf("main.cs:\n%s", main)
	}
}
