// initOrderChangedVars_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// TestInitializerReadingAChangedVarKeepsItsOrder pins which copies of a package var have a place in Go's order: only
// those of a var the package's code changes.
func TestInitializerReadingAChangedVarKeepsItsOrder(t *testing.T) {
	const source = `package p

var assigned = 1
var addressed = 2
var stepped = 3
var element = [2]int{4, 5}
var fixed = 6

var fromAssigned = assigned
var fromAddressed = addressed + 1
var fromStepped = []int{stepped}
var fromElement = element
var fromFixed = fixed
var throughFixed = fromFixed * 2
var pointer = &fixedToo
var fixedToo = 7

func change() *int { assigned = 0; stepped++; element[1] = 0; return &addressed }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", source, 0)

	if err != nil {
		t.Fatal(err)
	}

	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}}
	config := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := config.Check("p", fset, []*ast.File{file}, info)

	if err != nil {
		t.Fatal(err)
	}

	saved := packageChangedVars
	defer func() { packageChangedVars = saved }()

	collectChangedPackageVars(fset, pkg, info, []*ast.File{file})

	want := map[string]bool{
		"fromAssigned": true, "fromAddressed": true, "fromStepped": true, "fromElement": true,
		"fromFixed": false, "throughFixed": false, "assigned": false,
	}

	seen := 0

	for _, initializer := range info.InitOrder {
		name := initializer.Lhs[0].Name()

		if ordered, listed := want[name]; listed {
			seen++

			if got := initializerIsOrdered(info, pkg.Scope(), initializer.Rhs); got != ordered {
				t.Errorf("initializerIsOrdered(%s) = %v, want %v", name, got, ordered)
			}
		}
	}

	if seen != len(want) {
		t.Fatalf("checked %d initializers, want %d", seen, len(want))
	}
}
