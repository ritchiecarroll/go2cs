// plainTargetInterfaceAdapter_test.go - Gbtc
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

// The adapter-name parse reads the definition record of a type with no type parameters as the closed one it stands for,
// so both fall into one collision group. A generic type's definition record, and any other line, comes back as it was.
func TestDefinitionRecordReadsAsClosed(t *testing.T) {
	cases := [][2]string{
		{"[assembly: GoImplement(typeof(None), typeof(Option<>))]", "[assembly: GoImplement<None, Option<>>]"},
		{"[assembly: GoImplement(typeof(Count), typeof(go.m.lib_package.Option<>), Pointer = true)]", "[assembly: GoImplement<Count, go.m.lib_package.Option<>>(Pointer = true)]"},
		{"[assembly: GoImplement(typeof(gval<>), typeof(setter<,>), Pointer = true, TargetArguments = new[] { 1 })]", "[assembly: GoImplement(typeof(gval<>), typeof(setter<,>), Pointer = true, TargetArguments = new[] { 1 })]"},
		{"[assembly: GoImplement(typeof(swap<,>), typeof(Pair<,>), InterfaceArguments = new[] { 1, 0 })]", "[assembly: GoImplement(typeof(swap<,>), typeof(Pair<,>), InterfaceArguments = new[] { 1, 0 })]"},
		{"  [assembly: GoImplement<None, Namer>(Pointer = true)]", "[assembly: GoImplement<None, Namer>(Pointer = true)]"},
		{"[assembly: GoFieldAccess(typeof(Count))]", "[assembly: GoFieldAccess(typeof(Count))]"},
	}

	for _, c := range cases {
		if got := definitionRecordAsClosed(c[0]); got != c[1] {
			t.Errorf("%s\n got %s\nwant %s", c[0], got, c[1])
		}
	}
}

// A type with no type parameters converted to a generic interface inside a generic function is recorded by the
// interface's definition, and the cast site instantiates the adapter at the function's parameters. A type that
// implements only some instantiations (`Get() int` behind `Pair[K, int]`) has no such adapter and no such record; that
// shape is in docs/KnownIssues.md.
func TestPlainTypeBehindGenericInterfaceIsRecordedByDefinition(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/plaintarget\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Option[T any] interface{ Name() string }

type Getter[K, V any] interface{ Get() V }

type None struct{}

func (None) Name() string { return "none" }

type Count struct{ n int }

func (c *Count) Name() string { c.n++; return fmt.Sprint(c.n) }

func (Count) Get() int { return 1 }

func find[T any]() Option[T] { return None{} }

func lists[T any]() Option[[]T] { return None{} }

func pointer[T any](c *Count) Option[T] { return c }

func some[K any]() Getter[K, int] { return Count{} }

func main() {
	fmt.Println(find[int]().Name(), lists[int]().Name(), pointer[int](&Count{}).Name(), some[string]().Get())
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

	output := filepath.Join(options.go2csPath, "src", "example.com", "plaintarget")
	info := readGenerated(t, filepath.Join(output, PackageInfoFileName))
	source := readGenerated(t, filepath.Join(output, "main.cs"))

	for _, want := range []string{
		"[assembly: GoImplement(typeof(None), typeof(Option<>))]",
		"[assembly: GoImplement(typeof(Count), typeof(Option<>), Pointer = true)]",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs is missing %s", want)
		}
	}

	if unwanted := "typeof(Getter<,>)"; strings.Contains(info, unwanted) {
		t.Errorf("package_info.cs records %s, whose adapter would need Count to implement Getter[K, V] for every V", unwanted)
	}

	for _, want := range []string{"new NoneᴠOption<T>(new None())", "new NoneᴠOption<slice<T>>(new None())", "new CountжOption<T>(c)"} {
		if !strings.Contains(source, want) {
			t.Errorf("main.cs is missing %s", want)
		}
	}
}
