// hiddenSystemNames_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"

	"golang.org/x/tools/go/packages"
)

// checkedPackage type-checks source as package path, resolving its imports from imports.
func checkedPackage(t *testing.T, path, source string, imports map[string]*packages.Package) *packages.Package {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path+".go", source, 0)

	if err != nil {
		t.Fatal(err)
	}

	info := &types.Info{Defs: map[*ast.Ident]types.Object{}}
	config := types.Config{Importer: packageMapImporter(imports)}
	pkg, err := config.Check(path, fset, []*ast.File{file}, info)

	if err != nil {
		t.Fatal(err)
	}

	return &packages.Package{PkgPath: path, Types: pkg, Syntax: []*ast.File{file}, TypesInfo: info, Imports: imports}
}

type packageMapImporter map[string]*packages.Package

func (m packageMapImporter) Import(path string) (*types.Package, error) { return m[path].Types, nil }

// TestHiddenSystemNames pins which framework names a package hides, at which type-parameter counts, and what
// a delegate or a caught exception is written as there. The first case is the control: a package with none of
// the names, and one whose Func has no type parameter (runtime.Func), keep the short names everywhere.
func TestHiddenSystemNames(t *testing.T) {
	names := checkedPackage(t, "names", "package names\ntype Action struct{}\ntype exception struct{}\ntype Func[T any] struct{ V T }\nvar V int\n", nil)
	exception := checkedPackage(t, "named/Exception", "package Exception\nvar V int\n", nil)

	for _, test := range []struct {
		name, source                          string
		hidden                                map[string][]int
		action, action1, func1, func2, caught string
	}{
		{"nothing hidden", "type Func struct{}\ntype Handler func()\nfunc local() { type Action struct{} }\nvar Exception int",
			map[string][]int{"Func": {0}}, "Action", "Action<nint>", "Func<nint>", "Func<nint, nint>", "Exception"},
		{"defined types", "type Action struct{}\ntype Exception struct{}",
			map[string][]int{"Action": {0}, "Exception": {0}}, "System.Action", "Action<nint>", "Func<nint>", "Func<nint, nint>", "System.Exception"},
		{"generic types", "type Action[T any] struct{ V T }\ntype Func[T any] struct{ V T }",
			map[string][]int{"Action": {1}, "Func": {1}}, "Action", "System.Action<nint>", "System.Func<nint>", "Func<nint, nint>", "Exception"},
		{"aliases", "type Action = int\ntype Exception = error",
			map[string][]int{"Action": {0}, "Exception": {0}}, "System.Action", "Action<nint>", "Func<nint>", "Func<nint, nint>", "System.Exception"},
		{"the alias of the delegate itself", "type Action = func()",
			map[string][]int{}, "Action", "Action<nint>", "Func<nint>", "Func<nint, nint>", "Exception"},
		{"a type parameter", "func f[Action any](a Action, g func()) {}",
			map[string][]int{"Action": {0}}, "System.Action", "Action<nint>", "Func<nint>", "Func<nint, nint>", "Exception"},
		{"the namespace", "type System struct{}\ntype Action struct{}",
			map[string][]int{"System": {0}, "Action": {0}}, "global::System.Action", "Action<nint>", "Func<nint>", "Func<nint, nint>", "Exception"},
		{"a dot import", "import . \"names\"\nvar a Action",
			map[string][]int{"Action": {0}, "Func": {1}}, "System.Action", "Action<nint>", "System.Func<nint>", "Func<nint, nint>", "Exception"},
		{"an import of a package that has the name", "import \"names\"\nvar a names.Action",
			map[string][]int{}, "Action", "Action<nint>", "Func<nint>", "Func<nint, nint>", "Exception"},
		{"an import's name", "import Action \"names\"\nvar a Action.Action",
			map[string][]int{"Action": {0}}, "System.Action", "Action<nint>", "Func<nint>", "Func<nint, nint>", "Exception"},
		{"the namespace as an import's name", "import System \"names\"\nimport Exception \"names\"\nvar a, b = System.V, Exception.V",
			map[string][]int{"System": {0}, "Exception": {0}}, "Action", "Action<nint>", "Func<nint>", "Func<nint, nint>", "global::System.Exception"},
		{"an imported package's own name", "import \"named/Exception\"\nvar a = Exception.V",
			map[string][]int{"Exception": {0}}, "Action", "Action<nint>", "Func<nint>", "Func<nint, nint>", "System.Exception"},
	} {
		t.Run(test.name, func(t *testing.T) {
			saved := packageHiddenSystemNames
			t.Cleanup(func() { packageHiddenSystemNames = saved })

			packageHiddenSystemNames = hiddenSystemNames(checkedPackage(t, "p", "package p\n"+test.source, map[string]*packages.Package{"names": names, "named/Exception": exception}))

			if len(packageHiddenSystemNames) != len(test.hidden) {
				t.Errorf("hidden %v, want %v", packageHiddenSystemNames, test.hidden)
			}

			for name, arities := range test.hidden {
				if got := packageHiddenSystemNames[name]; !slices.Equal(got, arities) {
					t.Errorf("%s hidden at %v, want %v", name, got, arities)
				}
			}

			for goType, want := range map[string]string{"func()": test.action, "func(int)": test.action1, "func() int": test.func1, "func(int) int": test.func2} {
				if got := convertToCSTypeName(goType); got != want {
					t.Errorf("%s is written %s, want %s", goType, got, want)
				}
			}

			if got := systemTypeName("Exception", 0); got != test.caught {
				t.Errorf("a frame catches %s, want %s", got, test.caught)
			}
		})
	}
}

// TestDelegateTypeName pins the two roots of a delegate name and the ends of System's families.
func TestDelegateTypeName(t *testing.T) {
	saved := packageHiddenSystemNames
	t.Cleanup(func() { packageHiddenSystemNames = saved })
	packageHiddenSystemNames = map[string][]int{"Action": {0, 17}}

	for _, test := range []struct {
		rootNested   bool
		name, family string
		arity        int
		want         string
	}{
		{false, "Action", "", 0, "System.Action"},
		{false, "Action", "", 1, "Action"},
		{true, "Action", "", 1, "System.Action"},
		{false, "Action", EllipsisOperator, 1, "Actionꓸꓸꓸ"},
		{true, "Func", EllipsisOperator, 2, "go.Funcꓸꓸꓸ"},
		{true, "Action", "", 16, "System.Action"},
		{true, "Action", "", 17, "go.Action"},
		{false, "Action", "", 17, "Action"},
		{true, "Func", "", 17, "System.Func"},
		{true, "Func", "", 18, "go.Func"},
	} {
		if got := delegateTypeName(test.rootNested, test.name, test.family, test.arity); got != test.want {
			t.Errorf("delegateTypeName(%t, %s, %q, %d) = %s, want %s", test.rootNested, test.name, test.family, test.arity, got, test.want)
		}
	}
}

// TestGetMethodName pins which methods take the Δ marker for a C# delegate member's name: those a func type
// declares, by value or by pointer, and no other declaration of the same name.
func TestGetMethodName(t *testing.T) {
	pkg := checkedPackage(t, "p", `package p

type F func()

func (F) Invoke() {}
func (*F) Clone() {}
func (F) Call()   {}

type G[T any] func(T)

func (G[T]) Target() {}

type S struct{ F }

func (S) Clone() {}

type I interface{ Invoke() }

func Invoke() {}
`, nil)

	got := map[string]string{}

	for ident, object := range pkg.TypesInfo.Defs {
		if fn, isFunc := object.(*types.Func); isFunc {
			got[fn.FullName()] = getMethodName(fn, ident.Name)
		}
	}

	for name, want := range map[string]string{
		"(p.F).Invoke": "ΔInvoke", "(*p.F).Clone": "ΔClone", "(p.F).Call": "Call", "(p.G[T]).Target": "ΔTarget",
		"(p.S).Clone": "Clone", "(p.I).Invoke": "Invoke", "p.Invoke": "Invoke",
	} {
		if got[name] != want {
			t.Errorf("%s is emitted as %q, want %q", name, got[name], want)
		}
	}
}
