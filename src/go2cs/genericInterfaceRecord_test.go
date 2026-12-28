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
// target that is not open. An interface over parameters the target does not take (a function-local interface binds
// every parameter of its function) gives no interface positions but the target's: the interface argument each target
// parameter is, `Result[V]` as `Swap[K, V]` taking V from position 1.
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
		targets   []int
		ok        bool
	}{
		{"inOrder", "typeof(Value<>)", nil, nil, true},
		{"pointer", "typeof(Value<>)", nil, nil, true},
		{"second", "typeof(Value<>)", []int{1}, nil, true},
		{"swapped", "typeof(Swap<,>)", []int{1, 0}, nil, true},
		{"sliced", "", nil, nil, false},
		{"closed", "", nil, nil, false},
		{"wider", "typeof(Swap<,>)", nil, []int{1}, true},
		{"widerPointer", "typeof(Swap<,>)", nil, []int{0}, true},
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

		record, positions, targets, ok := genericInterfaceRecordName(results.At(0).Type(), results.At(1).Type(), ifaceName, nil, nil)

		if record != c.record || !reflect.DeepEqual(positions, c.positions) || !reflect.DeepEqual(targets, c.targets) || ok != c.ok {
			t.Errorf("%s: got (%q, %v, %v, %v), want (%q, %v, %v, %v)", c.function, record, positions, targets, ok, c.record, c.positions, c.targets, c.ok)
		}
	}
}

// One record serves every instantiation of a pair, so one choice of the type's parameters has it, the first that the type
// implements the interface at, in order if it can be: `pair[A, B]` as `Named[A]` in one file, and `swap[K, E]` as `Pair[K, E]`.
// `Named[B]` in another file, `Pair[K, K]`, and `Named[B]` where no place takes `Named[A]`, are converted at run time. The pair
// used to keep one list of positions, the last one's, which made the other site's adapter implement the wrong interface; then
// it recorded neither, and did not build (issue 147).
func TestGenericInterfaceRecordKeepsTheFirstChoice(t *testing.T) {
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

func main() {
	fmt.Println(AsA[int, string]("a").Name(), AsB[int, string]("b").Name(), KE(1, "x").Key(), KK(2, "y").Key(),
		OnlyB[int, string]("c").Name())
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

	info := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "twochoices", PackageInfoFileName))

	for _, want := range []string{
		"[assembly: GoImplement(typeof(pair<,>), typeof(Named<>), Pointer = true, InterfaceArguments = new[] { 0 })]",
		"[assembly: GoImplement(typeof(swap<,>), typeof(Pair<,>))]",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs is missing %s", want)
		}
	}

	if strings.Contains(info, "typeof(only<,>)") {
		t.Error("package_info.cs records only[A, B], which no place converts at its first choice")
	}

	source := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "twochoices", "main.cs")) +
		readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "twochoices", "other.cs"))

	for _, want := range []string{"new pairжNamed<A, B>(", "._<Named<B>>()", "._<Pair<K, K>>()"} {
		if !strings.Contains(source, want) {
			t.Errorf("the converted code is missing %s\n%s", want, source)
		}
	}
}
