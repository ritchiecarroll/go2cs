// systemCollidingTypeRefs_test.go - Gbtc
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
)

// TestQualifySystemCollidingLocalTypeRefs pins the rooting of a bare System-colliding name in a record:
// rooted only when the package declares a defined type of that name, with as many type parameters as the
// reference has type arguments. The package declares Int32, a struct Action, a generic Vector, and Func as an
// alias, so a delegate (`Action<@string>`), a bare generic (`Vector`) and the alias (`Func`) stay bare. System and
// Microsoft are rooted too: the framework's namespaces have those names.
func TestQualifySystemCollidingLocalTypeRefs(t *testing.T) {
	const source = `package p

type Int32 int32

type Action struct{ n int }

type Vector[T any] struct{ v T }

type Func = func() int

type System interface{ Close() error }

type Microsoft[T any] struct{ v T }

type Windows struct{}
`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", source, 0)

	if err != nil {
		t.Fatal(err)
	}

	pkg, err := new(types.Config).Check("p", fset, []*ast.File{file}, nil)

	if err != nil {
		t.Fatal(err)
	}

	saved := packageSystemCollidingTypeNames
	t.Cleanup(func() { packageSystemCollidingTypeNames = saved })

	packageSystemCollidingTypeNames = declaredSystemCollidingTypeNames(pkg)

	for name, arities := range map[string][]int{"Int32": {0}, "Action": {0}, "Vector": {1}, "System": {0}, "Microsoft": {1}, "Windows": nil} {
		if got := packageSystemCollidingTypeNames[name]; !slices.Equal(got, arities) {
			t.Errorf("declared %s with type-parameter counts %v, want %v", name, got, arities)
		}
	}

	if _, found := packageSystemCollidingTypeNames["Func"]; found {
		t.Errorf("the alias Func is in the set; its global using already names its target")
	}

	for _, test := range []struct{ name, want string }{
		{"Box<Int32>", "Box<P.Int32>"},
		{"Box<Action>", "Box<P.Action>"},
		{"Box<Action<@string>>", "Box<Action<@string>>"},
		{"Box<Action<Int32, Int32>>", "Box<Action<P.Int32, P.Int32>>"},
		{"Box<Vector<nint>>", "Box<P.Vector<nint>>"},
		{"Vector<>", "P.Vector<>"}, // the definition an open-generic record names
		{"Vector", "Vector"},
		{"Box<Func<nint>>", "Box<Func<nint>>"},
		{"Box<Func>", "Box<Func>"},
		{"Box<(Int32, Action)>", "Box<(P.Int32, P.Action)>"},
		{"Box<Dictionary<Int32, Action<Int32>>>", "Box<Dictionary<P.Int32, Action<P.Int32>>>"},
		{"System", "P.System"},
		{"Box<System>", "Box<P.System>"},
		{"Box<System.Action>", "Box<System.Action>"},
		{"Box<global::System.Func<System>>", "Box<global::System.Func<P.System>>"},
		{"Microsoft<nint>", "P.Microsoft<nint>"},
		{"Box<Windows>", "Box<Windows>"},
		{"go.main_package.Int32", "go.main_package.Int32"},
		{"lib_package.Action", "lib_package.Action"},
	} {
		if got := qualifySystemCollidingLocalTypeRefs(test.name, "P"); got != test.want {
			t.Errorf("qualifySystemCollidingLocalTypeRefs(%q) = %q, want %q", test.name, got, test.want)
		}
	}

	packageSystemCollidingTypeNames = nil

	if got := qualifySystemCollidingLocalTypeRefs("Box<Int32>", "P"); got != "Box<Int32>" {
		t.Errorf("with no declared name, Box<Int32> became %q", got)
	}
}
