// loadScopedCacheGuard_test.go - Gbtc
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
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// unemptiedCacheAllowlist names the package-level caches this guard admits without a statement that empties them,
// each with its reason. A sync.Map is listed here when its key is not an object of a load: the guard cannot read a
// sync.Map's key type from its declaration, so it asks for every one.
var unemptiedCacheAllowlist = map[string]string{
	"markedSources":               "keyed by an output file name; its states are small structs with no load object",
	"unspecifiedLicenseWarned":    "keyed by a module path; a set of warnings already printed",
	"runtimeHostMarkerLostWarned": "keyed by a package path; a set of warnings already printed",
	"stackAppendHarvestWarned":    "keyed by a warning message; a set of warnings already printed, kept across a multi-target run so a package's is named once",
}

// TestEveryLoadObjectCacheIsEmptied is the structural half of TestLoadScopedCachesEmptyAtEachRoot. That test holds the
// caches it lists; this one finds a NEW cache nobody listed. Every package-level map whose key or value type names a
// go/types or go/packages object, and every package-level sync.Map, must be emptied by some statement of the
// converter (assigned again, clear(x), or x.Clear()), or be on unemptiedCacheAllowlist with its reason. A cache
// that is only ever added to keeps every load's type graph alive for the whole process: the converter's own go test
// reached 11 GB through five such caches (cured 2026-11-26), then 5.3 GB through two added after that cure,
// packageClassMethodTypes and declaredInterfacesByPackage (cured 2026-12-11). Its first catch at a merge was
// structTwinFieldsCache, which master brought in at train 33: that one is emptied per load, not per root
// (TestStructTwinFieldsResetFollowsEachLoad).
func TestEveryLoadObjectCacheIsEmptied(t *testing.T) {
	sources, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}

	fset := token.NewFileSet()
	var files []*ast.File

	for _, source := range sources {
		if strings.HasSuffix(source, "_test.go") {
			continue
		}

		text, readErr := os.ReadFile(source)
		if readErr != nil {
			t.Fatal(readErr)
		}

		file, parseErr := parser.ParseFile(fset, source, text, parser.SkipObjectResolution)
		if parseErr != nil {
			t.Fatal(parseErr)
		}

		files = append(files, file)
	}

	caches := map[string]string{} // name -> file:line
	for _, file := range files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}

			for _, spec := range gen.Specs {
				value := spec.(*ast.ValueSpec)
				typeExpr := value.Type

				if typeExpr == nil && len(value.Values) == 1 {
					typeExpr = initializerType(value.Values[0])
				}

				if !isLoadObjectCacheType(typeExpr) {
					continue
				}

				for _, name := range value.Names {
					if name.Name != "_" {
						caches[name.Name] = fset.Position(name.Pos()).String()
					}
				}
			}
		}
	}

	if len(caches) < 20 {
		t.Fatalf("found %d package-level caches; the scan no longer reads the declarations it guards", len(caches))
	}

	// "Emptied" is read loosely: any plain assignment, clear(x) or x.Clear() anywhere in the package, matched by bare
	// name, counts. So a local spelled like a cache, or a reassignment to a non-empty value away from a root boundary,
	// would satisfy this guard. TestLoadScopedCachesEmptyAtEachRoot is the half that checks the reset happens at each
	// root, for the caches it lists; this guard only makes sure no cache is left with no emptying statement at all.
	emptied := map[string]bool{}
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.AssignStmt:
				if n.Tok == token.ASSIGN {
					for _, lhs := range n.Lhs {
						if ident, isIdent := lhs.(*ast.Ident); isIdent {
							emptied[ident.Name] = true
						}
					}
				}
			case *ast.CallExpr:
				if fun, isIdent := n.Fun.(*ast.Ident); isIdent && fun.Name == "clear" && len(n.Args) == 1 {
					if arg, argIsIdent := n.Args[0].(*ast.Ident); argIsIdent {
						emptied[arg.Name] = true
					}
				}

				if sel, isSel := n.Fun.(*ast.SelectorExpr); isSel && sel.Sel.Name == "Clear" {
					if recv, recvIsIdent := sel.X.(*ast.Ident); recvIsIdent {
						emptied[recv.Name] = true
					}
				}
			}

			return true
		})
	}

	var offenders []string
	for name, position := range caches {
		_, allowed := unemptiedCacheAllowlist[name]

		if !emptied[name] && !allowed {
			offenders = append(offenders, name+" ("+position+")")
		}
	}

	for name := range unemptiedCacheAllowlist {
		if _, present := caches[name]; !present {
			t.Errorf("unemptiedCacheAllowlist names %s, which is no longer a package-level cache: remove the entry", name)
		}
	}

	sort.Strings(offenders)
	for _, offender := range offenders {
		t.Errorf("%s is a package-level cache of load objects that nothing empties: every conversion's entries "+
			"stay reachable for the life of the process. Empty it in resetLoadScopedCaches (a pure function of its "+
			"key) or where its root's state is reset, or list it in unemptiedCacheAllowlist with the reason", offender)
	}
}

// initializerType answers the type an initializer spells: `map[K]V{}` or `make(map[K]V, …)`.
func initializerType(value ast.Expr) ast.Expr {
	switch v := value.(type) {
	case *ast.CompositeLit:
		return v.Type
	case *ast.CallExpr:
		if fun, ok := v.Fun.(*ast.Ident); ok && fun.Name == "make" && len(v.Args) > 0 {
			return v.Args[0]
		}
	}

	return nil
}

// loadFreeTypesNames are the go/types names whose values belong to no load: enumerations, as in a constant table
// keyed by types.BasicKind.
var loadFreeTypesNames = map[string]bool{"BasicKind": true, "BasicInfo": true, "ChanDir": true}

// isLoadObjectCacheType reports a sync.Map, or a map whose key or value type names a go/types or go/packages type that
// a load makes.
func isLoadObjectCacheType(typeExpr ast.Expr) bool {
	if sel, ok := typeExpr.(*ast.SelectorExpr); ok {
		pkg, isIdent := sel.X.(*ast.Ident)
		return isIdent && pkg.Name == "sync" && sel.Sel.Name == "Map"
	}

	mapType, ok := typeExpr.(*ast.MapType)
	if !ok {
		return false
	}

	names := false
	ast.Inspect(mapType, func(node ast.Node) bool {
		if sel, isSel := node.(*ast.SelectorExpr); isSel {
			if pkg, isIdent := sel.X.(*ast.Ident); isIdent && (pkg.Name == "types" || pkg.Name == "packages") &&
				!loadFreeTypesNames[sel.Sel.Name] {
				names = true
			}
		}

		return !names
	})

	return names
}

// TestStructTwinFieldsResetFollowsEachLoad pins where structTwinFieldsCache is emptied. It is the one load-object cache
// emptied per load rather than per root (resetStructTwinFields), so neither guard above holds it:
// TestEveryLoadObjectCacheIsEmptied counts the Clear inside resetStructTwinFields even when nothing calls it, and
// TestLoadScopedCachesEmptyAtEachRoot reads resetLoadScopedCaches. Each function that loads the packages a conversion
// reads must call resetStructTwinFields after its last packages.Load.
func TestStructTwinFieldsResetFollowsEachLoad(t *testing.T) {
	loaders := map[string]string{"processConversion": "conversionDriver.go", "processTestConversion": "testConversion.go"}

	for function, source := range loaders {
		file, err := parser.ParseFile(token.NewFileSet(), source, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}

		var body *ast.BlockStmt

		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == function {
				body = fn.Body
			}
		}

		if body == nil {
			t.Fatalf("%s: no function %s", source, function)
		}

		var lastLoad, lastReset token.Pos

		ast.Inspect(body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}

			switch callee := call.Fun.(type) {
			case *ast.SelectorExpr:
				if pkg, isIdent := callee.X.(*ast.Ident); isIdent && pkg.Name == "packages" && callee.Sel.Name == "Load" {
					lastLoad = max(lastLoad, call.Pos())
				}
			case *ast.Ident:
				switch callee.Name {
				case "loadPackages", "loadPackagesOf": // packages.Load with the run's portable packages in it
					lastLoad = max(lastLoad, call.Pos())
				case "resetStructTwinFields":
					lastReset = max(lastReset, call.Pos())
				}
			}

			return true
		})

		if lastLoad == token.NoPos {
			t.Errorf("%s: %s calls no packages.Load or loadPackages; move this check to the function that loads", source, function)
		} else if lastReset < lastLoad {
			t.Errorf("%s: %s does not call resetStructTwinFields after its last packages.Load, so structTwinFieldsCache "+
				"keeps an earlier load's packages", source, function)
		}
	}
}
