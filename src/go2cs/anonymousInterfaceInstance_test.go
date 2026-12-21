// anonymousInterfaceInstance_test.go - Gbtc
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
	"testing"
)

const inPlaceInterfaceSource = `package p

type held[T any] struct{ s interface{ Get() T } }

type pair[K, V comparable] struct {
	c interface {
		Look(m map[K][]V) (V, func(*K) bool)
	}
}

type plain struct{ s interface{ Get() int } }

var (
	first  held[string]
	second pair[int, string]
	third  plain
)
`

// TestInPlaceInterfaceReadsItsArguments: a slot's interface at an instantiation names the declaration's lift with the
// instantiation's arguments, and one written over no type parameter is answered unchanged.
func TestInPlaceInterfaceReadsItsArguments(t *testing.T) {
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "p.go", inPlaceInterfaceSource, 0)

	if err != nil {
		t.Fatal(err)
	}

	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	pkg, err := (&types.Config{}).Check("p", fileSet, []*ast.File{file}, info)

	if err != nil {
		t.Fatal(err)
	}

	resetInlineConstraintState()
	t.Cleanup(resetInlineConstraintState)

	v := &Visitor{info: info, pkg: pkg, liftedTypeMap: map[types.Type]string{}}

	for _, expected := range []struct {
		variable string
		args     []string
	}{{"first", []string{"string"}}, {"second", []string{"int", "string"}}, {"third", nil}} {
		slot := pkg.Scope().Lookup(expected.variable).Type().Underlying().(*types.Struct).Field(0).Type()
		named, isNamed := v.anonymousInterfaceNamed(slot).(*types.Named)

		if isNamed != (expected.args != nil) {
			t.Fatalf("%s: named view = %v, want %v", expected.variable, isNamed, expected.args != nil)
		}

		if !isNamed {
			continue
		}

		if named.TypeArgs().Len() != len(expected.args) {
			t.Fatalf("%s: %d type arguments, want %d", expected.variable, named.TypeArgs().Len(), len(expected.args))
		}

		for i, want := range expected.args {
			if got := named.TypeArgs().At(i).String(); got != want {
				t.Errorf("%s: argument %d = %s, want %s", expected.variable, i, got, want)
			}
		}

		if !types.Identical(named.Underlying(), slot) {
			t.Errorf("%s: the view's method set is %s, want the slot's %s", expected.variable, named.Underlying(), slot)
		}
	}
}
