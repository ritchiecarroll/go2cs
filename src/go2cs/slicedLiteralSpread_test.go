// slicedLiteralSpread_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/parser"
	"testing"
)

// A sliced literal passes to append as the byte span it renders as; every @string rendering keeps its spread marker.
func TestSlicedU8StringLiteral(t *testing.T) {
	for _, c := range []struct {
		source, rendered string
		want             bool
	}{
		{`"abc"[1:]`, `"abc"u8[1..]`, true},
		{`"abc"[:n()]`, `"abc"u8.slice(0, n())`, true},
		{`("abc")[1:]`, `("abc"u8)[1..]`, true},
		{`("ab" + "cd")[:n()]`, `("ab"u8 + "cd"u8).slice(0, n())`, true},
		{`(("ab" + "cd") + "e")[1:]`, `(("ab"u8 + "cd"u8) + "e"u8)[1..]`, true},
		{`"abc"[1:][:n()]`, `"abc"u8[1..].slice(0, n())`, true},
		{`"a\"u8["[1:]`, `"a\"u8["u8[1..]`, true},
		{"`a\"b`[1:]", `"""a"b"""u8[1..]`, true},
		{`("ab" + s)[1:]`, `("ab"u8 + s)[1..]`, false},
		{`("ab" + "\xff")[1:]`, `("ab"u8 + ((@string)(new byte[]{0xff})))[1..]`, false},
		{`"\xff"[1:]`, `((@string)(new byte[]{0xff}))[1..]`, false},
		{"`a\nb`[1:]", "\"\"\"\na\nb\n\"\"\"u8.Raw()[1..]", false},
		{`"abc"[1:]`, `((@string)"abc")[1..]`, false},
		{`word[1:]`, `word[1..]`, false},
		{`"abc"`, `"abc"u8`, false},
	} {
		expr, err := parser.ParseExpr(c.source)

		if err != nil {
			t.Fatal(err)
		}

		if got := isSlicedU8StringLiteral(expr, c.rendered); got != c.want {
			t.Errorf("isSlicedU8StringLiteral(%s, %s) = %v, want %v", c.source, c.rendered, got, c.want)
		}
	}
}
