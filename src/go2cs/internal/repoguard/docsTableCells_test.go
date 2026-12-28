// docsTableCells_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// GitHub drops the cells of a table row that its header has no column for, and says nothing. A pipe splits a cell
// unless a backslash stands before it, inside a code span too, so a row that holds `a || b` ends at the first pipe: on the
// release page of 1.26.12.1 a sentence stopped after "The right side of `&&` and `", while the Pages site showed all of it.
// A header whose cells do not match the delimiter row makes no table at all: GitHub prints the pipes as text.
//
// The cure for a pipe in code is <code>&#124;</code>, as docsTableCodePipe_test.go says: that guard refuses the escaped pipe
// inside a code span, and this one finds the pipe with no escape.
//
// SCOPE: that of the guard for escaped pipes, the living pages less docs/phase3/.
//
// POSITIVE CONTROL, verified when this guard landed: the row of commit 4cdb66dc25 in docs/news/release-1-26-12-1.md, with its
// pipes written as they are in Go, is named by TestDocsTableRowsFitTheirHeader.

// tableDelimiterRow matches the row under a table's header.
var tableDelimiterRow = regexp.MustCompile(`^ {0,3}\|?[ \t]*:?-+:?[ \t]*(\|[ \t]*:?-+:?[ \t]*)*\|?[ \t]*$`)

// blockquotePrefix is what stands before a table inside a block quote.
var blockquotePrefix = regexp.MustCompile(`^ {0,3}(> ?)+`)

// tableCellCount counts a row's cells as GitHub does: split at every pipe with no backslash before it, code or not, with
// the outer pipes left out.
func tableCellCount(row string) int {
	row = strings.TrimSpace(row)
	row = strings.TrimPrefix(row, "|")

	if strings.HasSuffix(row, "|") && !strings.HasSuffix(row, `\|`) {
		row = strings.TrimSuffix(row, "|")
	}

	cells := 1

	for i := 0; i < len(row); i++ {
		if row[i] == '|' && (i == 0 || row[i-1] != '\\') {
			cells++
		}
	}

	return cells
}

// tableRowFault is a table row GitHub does not show as it is written.
type tableRowFault struct {
	line        int
	cells, want int
	header      bool
}

// tableRowFaults returns the rows of text's tables with more cells than their header, and the headers whose cells do not
// match their delimiter row. A row with fewer cells is filled up with empty ones, and is not named.
func tableRowFaults(text string) []tableRowFault {
	lines, _, skip := blockLines(text)
	var faults []tableRowFault

	row := func(i int) string { return blockquotePrefix.ReplaceAllString(lines[i], "") }

	for i := 0; i+1 < len(lines); i++ {
		header, delimiter := row(i), row(i+1)

		if skip[i] || skip[i+1] || !strings.Contains(header, "|") || !strings.Contains(delimiter, "|") || !tableDelimiterRow.MatchString(delimiter) {
			continue
		}

		want := tableCellCount(delimiter)

		if cells := tableCellCount(header); cells != want {
			faults = append(faults, tableRowFault{line: i + 1, cells: cells, want: want, header: true})
			i++
			continue
		}

		for i += 2; i < len(lines) && !skip[i] && strings.Contains(row(i), "|"); i++ {
			if cells := tableCellCount(row(i)); cells > want {
				faults = append(faults, tableRowFault{line: i + 1, cells: cells, want: want})
			}
		}

		i--
	}

	return faults
}

// TestTableRowFaultsMatchGitHub pins the rule, one shape per case.
func TestTableRowFaultsMatchGitHub(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []int
	}{
		{"two pipes in a code span split the cell", "| a | b |\n|---|---|\n| x | `p || q` ends |\n", []int{3}},
		{"the cure", "| a | b |\n|---|---|\n| x | <code>p &#124;&#124; q</code> ends |\n", nil},
		{"an escaped pipe splits nothing", "| a | b |\n|---|---|\n| x | p \\| q |\n", nil},
		{"an escaped pipe at the end of a row", "| a | b |\n|---|---|\n| x | p \\|\n", nil},
		{"no outer pipes", "a | b\n---|---\nx | y\nx | y | z\n", []int{4}},
		{"fewer cells are filled up", "| a | b |\n|---|---|\n| x |\n", nil},
		{"a header that does not fit its delimiter row", "| a | b | c |\n|---|---|\n| x | y |\n", []int{1}},
		{"two tables, the fault in the second", "| a |\n|---|\n| x |\n\n| a | b |\n|:--|--:|\n| x | y | z |\n", []int{7}},
		{"text after a table is no row", "| a | b |\n|---|---|\n| x | y |\n\nif a | b | c | d\n", nil},
		{"inside a block quote", "> | a |\n> |---|\n> | x | y |\n", []int{3}},
		{"fenced code is not read", "```\n| a |\n|---|\n| x | y |\n```\n", nil},
		{"an HTML comment is not read", "<!--\n| a |\n|---|\n| x | y |\n-->\n", nil},
		{"a rule under a line of text is no table", "a | b\n---\nx | y | z\n", nil},
	}

	for _, c := range cases {
		var got []int

		for _, fault := range tableRowFaults(c.text) {
			got = append(got, fault.line)
		}

		if fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// TestDocsTableRowsFitTheirHeader is the guard over the living pages.
func TestDocsTableRowsFitTheirHeader(t *testing.T) {
	var problems []string

	for rel, text := range livingMarkdownPages(t) {
		if strings.HasPrefix(rel, "docs/phase3/") {
			continue
		}

		for _, fault := range tableRowFaults(text) {
			effect := "GitHub drops the rest of the row"

			if fault.header {
				effect = "GitHub shows no table, only the text with its pipes"
			}

			problems = append(problems, fmt.Sprintf("%s:%d: %d cells where the table has %d: %s. A pipe inside code splits too: write it as <code>&#124;</code>",
				rel, fault.line, fault.cells, fault.want, effect))
		}
	}

	sort.Strings(problems)

	if len(problems) > 0 {
		t.Fatalf("%d table row(s) do not fit their header:\n  %s", len(problems), strings.Join(problems, "\n  "))
	}
}
