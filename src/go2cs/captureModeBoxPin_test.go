// captureModeBoxPin_test.go - Gbtc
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
	"strconv"
	"strings"
	"testing"
)

// packageCaptureModeBoxIdents is one package-wide map, and the per-file escape-analysis workers run at once
// (performEscapeAnalysis). A worker that writes it directly is the F1 crash again (`fatal error: concurrent map
// writes`), and TestEscapeAnalysisWorkersConvertTheSameEveryTime sees that only for its four arms. So the map is
// written in exactly three places: markCaptureModeBoxIdent, which takes the worker's own set while the workers run;
// performEscapeAnalysis's merge after they finish; and resetPackageState. This pins those three (P3's NIT on F1).

var captureModeBoxWriters = []string{"markCaptureModeBoxIdent", "performEscapeAnalysis", "resetPackageState"}

// captureModeBoxWriteSites returns "<func> (<file>:<line>)" for each statement in sources (file name to text) that
// writes packageCaptureModeBoxIdents: an assignment to the map or one of its elements, or delete/clear of it.
func captureModeBoxWriteSites(t *testing.T, sources map[string]string) []string {
	t.Helper()

	const name = "packageCaptureModeBoxIdents"

	isMap := func(expr ast.Expr) bool {
		expr = ast.Unparen(expr)

		if index, ok := expr.(*ast.IndexExpr); ok {
			expr = ast.Unparen(index.X)
		}

		ident, ok := expr.(*ast.Ident)
		return ok && ident.Name == name
	}

	fset := token.NewFileSet()
	var sites []string

	for fileName, text := range sources {
		file, err := parser.ParseFile(fset, fileName, text, 0)

		if err != nil {
			t.Fatalf("parse %s: %v", fileName, err)
		}

		for _, decl := range file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)

			if !ok || funcDecl.Body == nil {
				continue
			}

			ast.Inspect(funcDecl.Body, func(node ast.Node) bool {
				var target ast.Node

				switch n := node.(type) {
				case *ast.AssignStmt:
					for _, lhs := range n.Lhs {
						if isMap(lhs) {
							target = n
						}
					}
				case *ast.CallExpr:
					if fun, ok := ast.Unparen(n.Fun).(*ast.Ident); ok && (fun.Name == "delete" || fun.Name == "clear") &&
						len(n.Args) > 0 && isMap(n.Args[0]) {
						target = n
					}
				}

				if target != nil {
					position := fset.Position(target.Pos())
					sites = append(sites, funcDecl.Name.Name+" ("+filepath.Base(position.Filename)+":"+strconv.Itoa(position.Line)+")")
				}

				return true
			})
		}
	}

	sort.Strings(sites)

	return sites
}

func TestPackageCaptureModeBoxIdentsIsWrittenOnlyByItsThreeWriters(t *testing.T) {
	entries, err := os.ReadDir(".")

	if err != nil {
		t.Fatal(err)
	}

	sources := map[string]string{}

	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go") {
			text, err := os.ReadFile(entry.Name())

			if err != nil {
				t.Fatal(err)
			}

			sources[entry.Name()] = string(text)
		}
	}

	allowed := map[string]bool{}

	for _, writer := range captureModeBoxWriters {
		allowed[writer] = true
	}

	writers := map[string]bool{}

	for _, site := range captureModeBoxWriteSites(t, sources) {
		writer := site[:strings.Index(site, " (")]
		writers[writer] = true

		if !allowed[writer] {
			t.Errorf("%s writes packageCaptureModeBoxIdents; a per-file escape worker must mark through "+
				"markCaptureModeBoxIdent (its own file's set), or the workers race on the one package map", site)
		}
	}

	// Each of the three still writes it: a writer renamed or folded away would leave this pin guarding a name.
	for _, writer := range captureModeBoxWriters {
		if !writers[writer] {
			t.Errorf("%s no longer writes packageCaptureModeBoxIdents; update captureModeBoxWriters", writer)
		}
	}
}

// The pin reads a planted direct write in a worker-path function, and the delete and clear forms.
func TestPackageCaptureModeBoxIdentsPinFiresOnAPlantedWrite(t *testing.T) {
	planted := map[string]string{"planted.go": `package main

func markCaptureModeBoxIdent(obj any)  { packageCaptureModeBoxIdents[obj] = true }
func performEscapeAnalysisForObject(obj any) { packageCaptureModeBoxIdents[obj] = true }
func dropOne(obj any)  { delete(packageCaptureModeBoxIdents, obj) }
func dropAll()         { clear((packageCaptureModeBoxIdents)) }
`}

	got := strings.Join(captureModeBoxWriteSites(t, planted), "; ")
	want := "dropAll (planted.go:6); dropOne (planted.go:5); markCaptureModeBoxIdent (planted.go:3); " +
		"performEscapeAnalysisForObject (planted.go:4)"

	if got != want {
		t.Fatalf("planted write sites:\n got %s\nwant %s", got, want)
	}
}
