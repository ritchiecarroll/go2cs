// multiNameDeclaration_test.go - Gbtc
// Copyright (c) 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards parseMultiNameDeclaration, the line reader mergeMultiNameDeclarations relies on: which emitted declarations
// can take a second declarator, and where the spec's trailing comment is split off. The comment is located by the
// offset writeCommentString recorded, never by searching the text, because an initializer's string literal can hold
// `; //` too (`var a, b = "x; // y", "z"` once read `@string a = "x, b = "z"; // y";`).

package main

import (
	"strings"
	"testing"
)

func TestParseMultiNameDeclaration(t *testing.T) {
	const indent = "    "

	type want struct {
		head, init, comment string
		ok                  bool
	}

	cases := []struct {
		label     string
		segment   string
		name      string
		commentAt int // -1: no comment in the segment; otherwise the offset of " //" in segment
		want      want
	}{
		{"zero value", indent + "nint x = default;", "x", -1, want{"nint", " = default", "", true}},
		{"no initializer", indent + "internal static bool c;", "c", -1, want{"internal static bool", "", "", true}},
		{"literal holding a comment's text", indent + `@string a = "x; // y";`, "a", -1,
			want{"@string", ` = "x; // y"`, "", true}},
		{"literal and a real comment", indent + `@string a = "x; // y"; // real`, "a", len(indent + `@string a = "x; // y";`),
			want{"@string", ` = "x; // y"`, " // real", true}},
		{"a comment the spec did not write", indent + "nint x = 1; // other", "x", -1, want{}},
		{"a comment that is not a line comment", indent + "nint x = 1; /* block */", "x", len(indent + "nint x = 1;"), want{}},
		{"var", indent + "var x = 1;", "x", -1, want{}},
		{"ref var", indent + "ref var k = ref heap(new nint(), out var Ꮡk);", "k", -1, want{}},
		{"ref local", indent + "ref nint k = ref x;", "k", -1, want{}},
		{"two lines", indent + "nint x = 1;\r\n" + indent + "x++;", "x", -1, want{}},
		{"another indent", "nint x = 1;", "x", -1, want{}},
		{"another name", indent + "nint y = 1;", "x", -1, want{}},
		{"a comment offset inside the indent", indent + "nint x = 1;", "x", 2, want{}},
	}

	for _, c := range cases {
		got := parseMultiNameDeclaration(c.segment, indent, c.name, c.commentAt)

		if got.ok != c.want.ok || got.head != c.want.head || got.init != c.want.init || got.comment != c.want.comment {
			t.Errorf("%s: parseMultiNameDeclaration(%q, %q) = {head %q, init %q, comment %q, ok %v}, want {head %q, init %q, comment %q, ok %v}",
				c.label, strings.TrimPrefix(c.segment, indent), c.name, got.head, got.init, got.comment, got.ok,
				c.want.head, c.want.init, c.want.comment, c.want.ok)
		}
	}
}
