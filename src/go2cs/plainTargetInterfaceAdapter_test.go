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
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The adapter-name parse reads a definition record as the closed one it stands for, so both fall into one collision
// group. The arguments that map the definitions onto each other are dropped. Any other line comes back as it was.
func TestDefinitionRecordReadsAsClosed(t *testing.T) {
	cases := [][2]string{
		{"[assembly: GoImplement(typeof(None), typeof(Option<>))]", "[assembly: GoImplement<None, Option<>>]"},
		{"[assembly: GoImplement(typeof(Count), typeof(go.m.lib_package.Option<>), Pointer = true)]", "[assembly: GoImplement<Count, go.m.lib_package.Option<>>(Pointer = true)]"},
		{"[assembly: GoImplement(typeof(gval<>), typeof(setter<,>), Pointer = true, TargetArguments = new[] { 1 })]", "[assembly: GoImplement<gval<>, setter<,>>(Pointer = true)]"},
		{"[assembly: GoImplement(typeof(Count), typeof(Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]", "[assembly: GoImplement<Count, Getter<,>>]"},
		{"[assembly: GoImplement(typeof(swap<,>), typeof(Pair<,>), InterfaceArguments = new[] { 1, 0 })]", "[assembly: GoImplement<swap<,>, Pair<,>>]"},
		{"[assembly: GoImplement(typeof(pair<,>), typeof(Namer), Pointer = true, StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]", "[assembly: GoImplement<pair<,>, Namer>(Pointer = true)]"},
		{"  [assembly: GoImplement<None, Namer>(Pointer = true)]", "[assembly: GoImplement<None, Namer>(Pointer = true)]"},
		{"[assembly: GoFieldAccess(typeof(Count))]", "[assembly: GoFieldAccess(typeof(Count))]"},
	}

	for _, c := range cases {
		if got := definitionRecordAsClosed(c[0]); got != c[1] {
			t.Errorf("%s\n got %s\nwant %s", c[0], got, c[1])
		}
	}
}

// The definition records of a generic struct join the collision groups, as go2cs-gen counts them: a box converted to its
// own package's Getter and to another's composes one adapter name twice, so the foreign one takes its package. They stay
// out of the pairs a converted test's cast is matched to.
func TestGenericDefinitionRecordsJoinTheNameGroups(t *testing.T) {
	savedPointer, savedGeneric, savedFaceted, savedValue := emittedPointerAdapterPairs, emittedGenericPointerAdapterPairs, productionFacetedAdapterPairs, emittedValueAdapterPairs

	defer func() {
		emittedPointerAdapterPairs, emittedGenericPointerAdapterPairs, productionFacetedAdapterPairs, emittedValueAdapterPairs = savedPointer, savedGeneric, savedFaceted, savedValue
	}()

	recordEmittedPointerAdapterPairs([]string{
		"[assembly: GoImplement(typeof(Box<>), typeof(Getter<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]",
		"[assembly: GoImplement(typeof(Box<>), typeof(go.m.lib_package.Getter<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]",
		"[assembly: GoImplement(typeof(Some<>), typeof(Getter<,>))]",
		"[assembly: GoImplement(typeof(Some<>), typeof(go.m.lib_package.Getter<,>))]",
	})

	if len(emittedPointerAdapterPairs) != 0 {
		t.Errorf("pointer pairs %v, want none", emittedPointerAdapterPairs)
	}

	file := filepath.Join(t.TempDir(), "main.cs")
	text := "new " + adapterNameMarker("Box", "go.m.lib_package.Getter") + "<K>; new " + adapterNameMarker("Box", "Getter") + "<K>; new " +
		valueAdapterNameMarker("SomeᴠGetter", "Some", "go.m.lib_package.Getter") + "<K>; new " + valueAdapterNameMarker("SomeᴠGetter", "Some", "Getter") + "<K>;"

	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}

	resolveAdapterNameMarkers([]string{file})
	resolved, err := os.ReadFile(file)

	if err != nil {
		t.Fatal(err)
	}

	if want := "new Boxжlib_Getter<K>; new BoxжGetter<K>; new Someᴠlib_Getter<K>; new SomeᴠGetter<K>;"; string(resolved) != want {
		t.Errorf("got  %s\nwant %s", resolved, want)
	}
}

// A type with no type parameters converted to a generic interface inside a generic function is recorded by the
// interface's definition, and the cast site instantiates the adapter at the function's parameters. Where the type's methods
// settle a parameter (`Get() int` behind `Getter[K, int]`), the record carries the interface's arguments and the adapter is
// generic over the others.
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
		"[assembly: GoImplement(typeof(Count), typeof(Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs is missing %s", want)
		}
	}

	for _, want := range []string{"new NoneᴠOption<T>(new None())", "new NoneᴠOption<slice<T>>(new None())", "new CountжOption<T>(c)", "new CountᴠGetter<K>(new Count())"} {
		if !strings.Contains(source, want) {
			t.Errorf("main.cs is missing %s", want)
		}
	}
}
