// lineCommentFiles_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"testing"
)

// The forms of a //line comment as Go reads them (measured, go1.26.12; behavioral LineCommentFiles runs them).
func TestLineCommentNameReadsGosForms(t *testing.T) {
	for _, test := range []struct {
		text   string
		column int
		name   string
		keep   bool
		ok     bool
	}{
		{"//line gram.y:123", 1, "gram.y", false, true},
		{"//line gram.y:123:4", 1, "gram.y", false, true},
		{"//line gram.y:123", 2, "", false, false}, // not at the start of its line
		{"/*line gram.y:123*/", 9, "gram.y", false, true},
		{"//line ../x/../up.y:8", 1, "../x/../up.y", false, true},
		{"//line a b;c=d:70", 1, "a b;c=d", false, true},
		{"//line :50", 1, "??", false, true},
		{"//line :60:1", 1, "??", true, true},
		{"//line 12", 1, "", false, false},
		{"//line gram.y:0", 1, "", false, false},
		{"//line gram.y:x", 1, "", false, false},
		{"// line gram.y:1", 1, "", false, false},
		{"//linear gram.y:1", 1, "", false, false},
	} {
		name, keep, ok := lineCommentName(&ast.Comment{Text: test.text}, test.column)

		if name != test.name || keep != test.keep || ok != test.ok {
			t.Errorf("%q at column %d: %q, %v, %v, want %q, %v, %v", test.text, test.column, name, keep, ok, test.name, test.keep, test.ok)
		}
	}
}

// A run is written where the file changes, back to the converted file (0) included, and a file whose comments name none
// keeps the record it had.
func TestLineFilesAreWrittenAsRuns(t *testing.T) {
	entries := []positionEntry{{csLine: 3}, {csLine: 5, file: 1}, {csLine: 6, file: 1}, {csLine: 9, file: 2}, {csLine: 12}}

	if got, want := encodeLineFiles(entries, []string{"gram.y", "a;b%.y"}), "5=1,9=2,12=0;gram.y;a%3Bb%25.y"; got != want {
		t.Errorf("files %q, want %q", got, want)
	}

	if got := encodeLineFiles(entries[:1], nil); got != "" {
		t.Errorf("files %q for a file without a //line comment, want none", got)
	}
}
