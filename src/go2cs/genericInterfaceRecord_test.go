// genericInterfaceRecord_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// Each function returns a generic type at its own type parameters beside the interface it converts to, the shapes of
// k8s.io/kube-openapi's pkg/cached.
const genericInterfaceRecordSource = `package m

type Value[T any] interface{ Get() T }

type Swap[A, B any] interface{ Get(A) B }

type Result[T any] struct{ v T }

type listMerger[T, V any] struct{}

func inOrder[T any]() (Result[T], Value[T]) { panic(0) }

func pointer[T any]() (*Result[T], Value[T]) { panic(0) }

func second[T, V any]() (*listMerger[T, V], Value[V]) { panic(0) }

func swapped[T, V any]() (listMerger[T, V], Swap[V, T]) { panic(0) }

func sliced[T any]() (Result[T], Value[[]T]) { panic(0) }

func closed[T any]() (Result[int], Value[int]) { panic(0) }

func wider[K, V any]() (Result[V], Swap[K, V]) { panic(0) }

func widerPointer[K, V any]() (*Result[V], Swap[V, K]) { panic(0) }
`

// The interface side of an open record, and the positions of the target's parameters it takes: none when they are the
// target's in order, the position of each otherwise; no record for an argument that is not a bare parameter, or for a
// target that is not open. An interface over parameters the target does not take, `Result[V]` as `Swap[K, V]`, has no record
// here: its adapter is generic over more than the target's parameters (parameterizedInterfaceAdapter).
func TestGenericInterfaceRecordNamePositions(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "m.go", genericInterfaceRecordSource, 0)

	if err != nil {
		t.Fatal(err)
	}

	pkg, err := (&types.Config{}).Check("m", fset, []*ast.File{file}, nil)

	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		function  string
		record    string
		positions []int
		ok        bool
	}{
		{"inOrder", "typeof(Value<>)", nil, true},
		{"pointer", "typeof(Value<>)", nil, true},
		{"second", "typeof(Value<>)", []int{1}, true},
		{"swapped", "typeof(Swap<,>)", []int{1, 0}, true},
		{"sliced", "", nil, false},
		{"closed", "", nil, false},
		{"wider", "", nil, false},
		{"widerPointer", "", nil, false},
	}

	for _, c := range cases {
		results := pkg.Scope().Lookup(c.function).Type().(*types.Signature).Results()
		ifaceName := "Value<T>"

		switch c.function {
		case "swapped":
			ifaceName = "Swap<V, T>"
		case "wider":
			ifaceName = "Swap<K, V>"
		case "widerPointer":
			ifaceName = "Swap<V, K>"
		}

		record, positions, ok := genericInterfaceRecordName(results.At(0).Type(), results.At(1).Type(), ifaceName, nil, nil)

		if record != c.record || !reflect.DeepEqual(positions, c.positions) || ok != c.ok {
			t.Errorf("%s: got (%q, %v, %v), want (%q, %v, %v)", c.function, record, positions, ok, c.record, c.positions, c.ok)
		}
	}
}

// One record serves every conversion of a pair, also where the interface's argument is a parameter that no method of the type
// settles: `pair[A, B]` as `Named[A]` in one file and as `Named[B]` in another, and `swap[K, E]` as `Pair[K, E]` and as
// `Pair[K, K]`. The adapter is generic over that parameter too, and each site names its own argument. Such a pair had no record,
// and its two sites did not build. A constraint asks the type itself for the interface, so `swap[K, E]` under `Pair[K, E]` has a
// record of its own beside the one of the adapter.
func TestGenericInterfaceRecordServesTwoChoices(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/twochoices\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Named[T any] interface{ Name() string }

type Pair[K, E any] interface{ Key() K }

type pair[A, B any] struct{ s string }

func (p *pair[A, B]) Name() string { return p.s }

type swap[K, E any] struct{ k K; e E }

func (s swap[K, E]) Key() K { return s.k }

type only[A, B any] struct{ s string }

func (o *only[A, B]) Name() string { return o.s }

func AsA[A, B any](s string) Named[A] { return &pair[A, B]{s} }

func KE[K, E any](k K, e E) Pair[K, E] { return swap[K, E]{k, e} }

func OnlyB[A, B any](s string) Named[B] { return &only[A, B]{s} }

func keyOf[K, E any, P Pair[K, E]](p P) K { return p.Key() }

func ByConstraint[K, E any](k K, e E) K { return keyOf[K, E](swap[K, E]{k, e}) }

func main() {
	fmt.Println(AsA[int, string]("a").Name(), AsB[int, string]("b").Name(), KE(1, "x").Key(), KK(2, "y").Key(),
		OnlyB[int, string]("c").Name(), ByConstraint(3, "z"))
}
`)
	writeModuleFile(t, filepath.Join(appDir, "other.go"), `package main

func AsB[A, B any](s string) Named[B] { return &pair[A, B]{s} }

func KK[K, E any](k K, e E) Pair[K, K] { return swap[K, E]{k, e} }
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

	output := filepath.Join(options.go2csPath, "src", "example.com", "twochoices")
	info := readGenerated(t, filepath.Join(output, PackageInfoFileName))

	for _, want := range []string{
		"[assembly: GoImplement(typeof(pair<,>), typeof(Named<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2) })]",
		"[assembly: GoImplement(typeof(swap<,>), typeof(Pair<,>))]",
		"[assembly: GoImplement(typeof(swap<,>), typeof(Pair<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(go.golib.GoTypeParameter2) })]",
		"[assembly: GoImplement(typeof(only<,>), typeof(Named<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2) })]",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs is missing %s", want)
		}
	}

	source := readGenerated(t, filepath.Join(output, "main.cs")) + readGenerated(t, filepath.Join(output, "other.cs"))

	for _, want := range []string{"new pairжNamed<A, B, A>(", "new pairжNamed<A, B, B>(", "new swapᴠPair<K, E, E>(", "new swapᴠPair<K, E, K>(", "new onlyжNamed<A, B, B>("} {
		if !strings.Contains(source, want) {
			t.Errorf("the converted sources are missing %s", want)
		}
	}
}
