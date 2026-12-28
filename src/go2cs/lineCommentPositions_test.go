// lineCommentPositions_test.go - Gbtc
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
	"testing"
)

func lineCommentVisitor(t *testing.T, source string) *Visitor {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", source, parser.ParseComments)

	if err != nil {
		t.Fatal(err)
	}

	return &Visitor{fset: fset, astFile: file, sourceFilePath: "p.go"}
}

// A file whose comments name no file and never go back keeps the lines Go reports in its map, as every file without line
// comments does. Any other has a line of its own for each place.
func TestLineCommentsAreRecordedWhereLinesAreAmbiguous(t *testing.T) {
	for _, test := range []struct {
		name   string
		source string
		record string
		lines  []int // the map's lines of a, b, c
	}{
		{"none", "package p\n\nvar a, b, c = 1, 2, 3\n", "", []int{3, 3, 3}},
		{"forward in the file", "package p\n\nvar a = 1\n/*line :50:1*/ var b = 1\n\nvar c = 1\n", "", []int{3, 50, 52}},
		{"no line comment", "package p\n\n//line up the columns\nvar a = 1\n //line x.go:3\nvar b, c = 1, 2\n", "", []int{4, 6, 6}},
		{"back in the file", "package p\n\nvar a = 1\n/*line :3:1*/ var b = 1\n\nvar c = 1\n", "1=0:1,5=0:3", []int{3, 5, 7}},
		{"another file", "package p\n\nvar a = 1\n//line x.y:3\nvar b = 1\n\nvar c = 1\n", "1=0:1,6=1:3\nx.y", []int{3, 6, 8}},
		{"the file by its name", "package p\n\nvar a = 1\n//line p.go:30\nvar b, c = 1, 2\n", "1=0:1,6=1:30\np.go", []int{3, 6, 6}},
		{"two files on one line", "package p\n\nvar a, /*line x.y:3*/ b, /*line d/../y.y:3:9*/ c = 1, 2, 3\n", "1=0:1,4=1:3,5=2:3\nx.y\nd/../y.y", []int{3, 4, 5}},
		{"a file twice", "package p\n\n//line x.y:3\nvar a = 1\n//line y.y:3\nvar b = 1\n//line x.y:9\nvar c = 1\n", "1=0:1,5=1:3,8=2:3,11=1:9\nx.y\ny.y", []int{5, 8, 11}},
		{"no name", "package p\n\nvar a = 1\n//line :9\nvar b, c = 1, 2\n", "1=0:1,6=1:9\n", []int{3, 6, 6}},
	} {
		t.Run(test.name, func(t *testing.T) {
			visitor := lineCommentVisitor(t, test.source)

			if got := visitor.encodeLineComments(); got != test.record {
				t.Errorf("record %q, want %q", got, test.record)
			}

			var lines []int

			ast.Inspect(visitor.astFile, func(node ast.Node) bool {
				if spec, ok := node.(*ast.ValueSpec); ok {
					for _, name := range spec.Names {
						lines = append(lines, visitor.positionMapLine(name.Pos()))
					}
				}

				return true
			})

			for i, want := range test.lines {
				if lines[i] != want {
					t.Errorf("%c is on line %d of the map, want %d", 'a'+i, lines[i], want)
				}
			}
		})
	}
}

// The comments that cmd/cgo writes to put its pieces back into the source are no reason for lines of the map's own, and are
// taken off the tree before it converts; one that the source itself has still counts.
func TestLineCommentsOfCgoFileNameItsSource(t *testing.T) {
	const generated = "//line p.go:1:1\npackage p\n\nvar a = /*line :3:9*/1 /*line :3:11*/\nvar b, c = 1, 2\n"

	for _, test := range []struct{ source, record string }{
		{generated, ""},
		{generated + "//line x.y:2\nvar d = 1\n", "1=0:1,3=0:1,6=0:3,7=0:3,11=1:2\nx.y"},
	} {
		visitor := lineCommentVisitor(t, test.source)
		cgoRouteLineComments = map[*ast.File][]*ast.Comment{visitor.astFile: cgoDropDirectiveComments(visitor.astFile)}

		if got := visitor.encodeLineComments(); got != test.record {
			t.Errorf("record %q, want %q", got, test.record)
		}
	}

	cgoRouteLineComments = nil
}
