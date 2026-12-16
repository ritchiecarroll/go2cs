// csharpLiteralScan_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"testing"
)

// The paren scanners read the C# text the converter has already rendered, so they must skip each
// literal by its own C# rule. A one-line Go raw string renders as a verbatim string, where a backslash
// escapes nothing (`@"\"` is one backslash), and a multi-line one as a raw string of three or more
// quotes, where nothing is escaped. Read by the regular-string rule, `@"\"` ran past its end and the
// parens after it balanced the wrong way: `f && (s+`\`) != ("a\"b"+t)` on a named bool read as one
// parenthesized group, took no parentheses, and the cast bound to its left side (CS0030).
func TestParenScannersReadEachCSharpLiteralByItsOwnRule(t *testing.T) {
	multiLine := "(s + \"\"\"\nx\n\"y\n\"\"\"u8.Raw()) != (\"g\\\"h\"u8 + t)"

	for _, tc := range []struct {
		expr string
		want bool
	}{
		// A verbatim string ends at a quote that is not doubled.
		{`(s + @"\"u8) != ("a\"b"u8 + t)`, false},
		{`(s + @"\"u8)`, true},
		{`(s + @"x\"u8) == ("c\"d"u8 + t)`, false},
		{`(@"a""b" + x) + (y)`, false},
		{`(@"a\""b")`, true},
		{`($@"{x}\") + ("\"")`, false},
		{`(@$"{x}\") + ("\"")`, false},
		// A doubled quote inside a verbatim string is text, and one beginning with a quote opens with three.
		{`(s + @"a""\"u8) != ("x\"y"u8 + t)`, false},
		{`(s + @"""q"u8) != (@"""r"u8 + "z\""u8 + t)`, false},
		{`(s == @"""q"u8)`, true},
		// A raw string ends at the next run of as many quotes as opened it.
		{multiLine, false},
		{"(\"\"\"\nx\n\"y\n\"\"\"u8.Raw())", true},
		{"(\"\"\"\"\nq\"\"\"r\n\"\"\"\")", true},
		{"(\"\"\"\"\nq\"\"\"r\n\"\"\"\") + (\"\\\"\")", false},
		// Regular strings and characters keep the backslash escape.
		{`("a\")b")`, true},
		{`('\'') + (x)`, false},
		{`((rune)'(')`, true},
		{`("")`, true},
	} {
		if got := isFullyParenthesized(tc.expr); got != tc.want {
			t.Errorf("isFullyParenthesized(%q) = %v, want %v", tc.expr, got, tc.want)
		}
	}

	// wholeExprIsCastOfType balances the same way: a cast of the left operand alone is not a cast of the whole.
	for _, tc := range []struct {
		expr string
		want bool
	}{
		{`(uint8)(len(s + @"\"u8) + 1) | (uint8)(len("a\"b"u8 + t))`, false},
		{`(uint8)(len(s + @"\"u8) + 1)`, true},
		{`unchecked((uint8)(len(s + @"\"u8) + 1)) | (uint8)(len("a\"b"u8 + t))`, false},
	} {
		if got := wholeExprIsCastOfType(tc.expr, "uint8"); got != tc.want {
			t.Errorf("wholeExprIsCastOfType(%q, uint8) = %v, want %v", tc.expr, got, tc.want)
		}
	}

	// The element-box scan (skipCSharpLiteral) reads the same forms; a verbatim key keeps the box an element box.
	for _, tc := range []struct {
		expr string
		want bool
	}{
		{`Ꮡ(mss[@"\"], 1)`, true},
		{`Ꮡ(mss[@$"{k}\"], 1)`, true},
		{"Ꮡ(mss[\"\"\"\"\nq\"\"\"r\n\"\"\"\"], 1)", true},
		// A rune before the literal: the scan reads runes, csharpLiteralEnd bytes.
		{`Ꮡ(psʗ1["a)b"], 0)`, true},
		{`Ꮡ(psΔ1[@"c\"], 0)`, true},
	} {
		if got := isElementAliasBox(tc.expr); got != tc.want {
			t.Errorf("isElementAliasBox(%q) = %v, want %v", tc.expr, got, tc.want)
		}
	}
}
