// initOrderReach_test.go - Gbtc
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

	"golang.org/x/tools/go/packages"
)

// initOrderCycleFixture: W reaches V, a var of another file, only through the cycle q -> p -> r. An earlier
// initializer, E, calls p, so a memoized walk that starts at p sees q while p is still open.
var initOrderCycleFixture = map[string]string{
	"a.go": `package cyc

var E = p(0)

func p(n int) int {
	if n == 0 {
		return r()
	}
	return q(n - 1)
}

func q(n int) int { return p(n) }

func r() int { return V }

var W = q
`,
	"v.go": `package cyc

var V = 7
`,
}

// TestInitOrderRelocationIgnoresVisitOrder runs collectMovedInitVars over every rotation of the fixture's InitOrder,
// several times each (map order varies per run), and asserts one answer: W reads V of another file through its
// callee, so W is relocated. Before the component walk, the rotations that put E's initializer first left W a field
// initializer, because walking p cached q's partial answer (empty) and W's question read the cache.
func TestInitOrderRelocationIgnoresVisitOrder(t *testing.T) {
	// resetPackageState below names the fixture's package; leave the converter's globals as they were found.
	isolateConverterPathGlobals(t)
	t.Cleanup(func() { resetPackageState(&packages.Package{}) })

	fset := token.NewFileSet()
	var files []*ast.File

	for _, name := range []string{"a.go", "v.go"} {
		file, err := parser.ParseFile(fset, name, initOrderCycleFixture[name], 0)

		if err != nil {
			t.Fatal(err)
		}

		files = append(files, file)
	}

	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Instances:  map[*ast.Ident]types.Instance{},
		Scopes:     map[ast.Node]*types.Scope{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}

	pkg, err := (&types.Config{Importer: importer.Default()}).Check("cyc", fset, files, info)

	if err != nil {
		t.Fatal(err)
	}

	original := append([]*types.Initializer(nil), info.InitOrder...)

	if len(original) != 3 {
		t.Fatalf("fixture must have three initializers, has %d", len(original))
	}

	scope := pkg.Scope()
	wantMoved := map[string]bool{"V": false, "E": true, "W": true}

	for rotation := range original {
		info.InitOrder = append(append([]*types.Initializer(nil), original[rotation:]...), original[:rotation]...)

		for run := 0; run < 20; run++ {
			resetPackageState(&packages.Package{PkgPath: "cyc", Types: pkg, TypesInfo: info, Syntax: files, Fset: fset})
			collectMovedInitVars(fset, pkg, info, files)

			for name, want := range wantMoved {
				_, moved := packageMovedInitVars[scope.Lookup(name)]

				if moved != want {
					t.Fatalf("rotation %d, run %d: %s relocated = %v, want %v", rotation, run, name, moved, want)
				}
			}
		}
	}
}

// TestFuncReachGivesEveryCycleMemberTheComponentAnswer pins all four answers on a graph with a cycle: p <-> q, p -> r,
// s -> q, and t alone. r is the only function with direct facts, so p, q, r and s all reach them, t reaches none, and
// a function outside the graph falls back to its own direct facts.
func TestFuncReachGivesEveryCycleMemberTheComponentAnswer(t *testing.T) {
	pkg := types.NewPackage("g", "g")
	sig := types.NewSignatureType(nil, nil, nil, nil, nil, false)
	fn := func(name string) *types.Func { return types.NewFunc(token.NoPos, pkg, name, sig) }
	p, q, r, s, u, outside := fn("p"), fn("q"), fn("r"), fn("s"), fn("t"), fn("outside")
	v := types.NewVar(token.NoPos, pkg, "V", types.Typ[types.Int])
	c := types.NewConst(token.NoPos, pkg, "C", types.Typ[types.String], nil)

	calls := map[*types.Func]map[*types.Func]bool{
		p: {q: true, r: true},
		q: {p: true},
		r: {},
		s: {q: true},
		u: {},
	}

	vars := map[*types.Func]map[*types.Var]bool{r: {v: true}}
	consts := map[*types.Func]map[*types.Const]bool{r: {c: true}}
	starts := map[*types.Func]bool{r: true, outside: true}
	hoisted := func(f *types.Func) bool { return f == r || f == outside }

	for run := 0; run < 50; run++ {
		reach := computeFuncReach(calls, vars, consts, starts, hoisted)

		for _, f := range []*types.Func{p, q, r, s} {
			if !reach.varsOf(f)[v] || !reach.constsOf(f)[c] || !reach.readsHoistedOf(f) || !reach.startsGoroutineOf(f) {
				t.Fatalf("run %d: %s must reach V, C, the hoisted read and the goroutine start", run, f.Name())
			}
		}

		if len(reach.varsOf(u)) != 0 || len(reach.constsOf(u)) != 0 || reach.readsHoistedOf(u) || reach.startsGoroutineOf(u) {
			t.Fatalf("run %d: t reaches nothing", run)
		}

		if reach.varsOf(outside) != nil || !reach.readsHoistedOf(outside) || !reach.startsGoroutineOf(outside) {
			t.Fatalf("run %d: a function outside the graph answers its own direct facts", run)
		}
	}
}
