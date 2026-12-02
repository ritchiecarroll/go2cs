// lineCommentSeparators_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"strings"
	"testing"
)

// TestLineCommentSeparatorsAreEscaped: C# ends a `//` comment at NEL (U+0085), LINE SEPARATOR (U+2028) and
// PARAGRAPH SEPARATOR (U+2029), which Go reads as ordinary text, so a Go line comment holding one raw would
// carry the rest of its line into C# as code. Under -comments every carried line comment holds them escaped
// (carriedComment); a block comment may hold a line break and keeps them. The behavioral rows are emitted
// without -comments, so this is the row for P3's NIT 2 (inbox/R/20261201T031603Z-P3.md).
func TestLineCommentSeparatorsAreEscaped(t *testing.T) {
	isolateConverterPathGlobals(t)

	nel, ls, ps := string(rune(0x85)), string(rune(0x2028)), string(rune(0x2029))

	source := "package main\n\n" +
		"import \"fmt\"\n\n" +
		"// Doc comment" + ls + "doc tail\n" +
		"func f() int {\n" +
		"\t// standalone" + ps + "standalone tail\n" +
		"\tx := 1 // trailing" + nel + "trailing tail\n" +
		"\t/* block" + ls + "block tail */\n" +
		"\treturn x\n" +
		"}\n\n" +
		"func main() {\n" +
		"\tfmt.Println(f()) // call" + ls + "call tail\n" +
		"}\n"

	lines := convertWithComments(t, source)
	text := strings.Join(lines, "\n")

	for _, want := range []string{
		`// Doc comment\u2028doc tail`,
		`// standalone\u2029standalone tail`,
		`// trailing\u0085trailing tail`,
		`// call\u2028call tail`,
		"/* block" + ls + "block tail */",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the emission does not carry %q:\n%s", want, text)
		}
	}

	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "/*") {
			continue
		}

		if strings.ContainsAny(line, nel+ls+ps) {
			t.Errorf("line %d holds a raw C# line break outside a block comment: %q", i+1, line)
		}
	}
}
