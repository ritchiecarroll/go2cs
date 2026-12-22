// stringOfInteger.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/types"
)

// unsignedStringOperand renders the operand of `string(u)` for a uint, uint64 or uintptr. golib converts an integer to a
// string through int64, which C# does not reach from these types without a cast. The cast keeps Go's answer: a value past
// the largest int64 turns negative, and either way no rune holds it, so the string is U+FFFD. hopped says expr is already a
// cast of the whole operand.
func (v *Visitor) unsignedStringOperand(arg ast.Expr, expr string, hopped bool) string {
	argType := v.info.TypeOf(arg)

	if argType == nil {
		return expr
	}

	basic, ok := argType.Underlying().(*types.Basic)

	if !ok || basic.Kind() != types.Uint && basic.Kind() != types.Uint64 && basic.Kind() != types.Uintptr {
		return expr
	}

	if v.needsParentheses(arg) && !hopped {
		expr = "(" + expr + ")"
	}

	return "(int64)" + expr
}
