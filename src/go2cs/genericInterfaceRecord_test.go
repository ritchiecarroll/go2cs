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
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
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
`

// The interface side of an open record, and the positions of the target's parameters it takes: none when they are the
// target's in order, the position of each otherwise; no record for an argument that is not a bare parameter, or for a
// target that is not open.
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
	}

	for _, c := range cases {
		results := pkg.Scope().Lookup(c.function).Type().(*types.Signature).Results()
		ifaceName := "Value<T>"

		if c.function == "swapped" {
			ifaceName = "Swap<V, T>"
		}

		record, positions, ok := genericInterfaceRecordName(results.At(0).Type(), results.At(1).Type(), ifaceName)

		if record != c.record || !reflect.DeepEqual(positions, c.positions) || ok != c.ok {
			t.Errorf("%s: got (%q, %v, %v), want (%q, %v, %v)", c.function, record, positions, ok, c.record, c.positions, c.ok)
		}
	}
}
