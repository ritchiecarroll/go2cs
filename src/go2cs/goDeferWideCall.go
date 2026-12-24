// goDeferWideCall.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"regexp"
	"strconv"
	"strings"
)

// golib's defer and goǃ take at most 16 values beside the function, since a C# Action has at most 16 parameters. A go or
// defer statement that has more to evaluate, the receiver included, hands them over as ONE tuple, and its thunk calls with
// the tuple's items: `defer(ᴛ1 => ᴛ1.Item1.Set(ᴛ1.Item2, …, ᴛ1.Item18), (t.dst, a, …, q), ref ᒐ)`. The tuple's items are
// evaluated in order at the statement, as Go evaluates the receiver and the arguments.
const goDeferMaxValues = 16

// goDeferIsWide reports whether a go or defer call has more arguments than golib's forms take, so that no method group can
// be handed over with them.
func goDeferIsWide(call *ast.CallExpr) bool {
	return len(call.Args) > goDeferMaxValues
}

// goDeferWideLiteral reports whether call is a wide call of a func literal. Its thunk takes the literal as the tuple's first
// item, so the literal's own body stays out of the thunk.
func goDeferWideLiteral(call *ast.CallExpr) bool {
	_, isLiteral := ast.Unparen(call.Fun).(*ast.FuncLit)

	return isLiteral && goDeferIsWide(call)
}

// thunkTempPattern matches a thunk parameter, `ᴛ0` or `ᴛ12`, and no temp that ends in one (`xᴛ1`).
var thunkTempPattern = regexp.MustCompile(`(^|[^\pL\pN_])` + TempVarMarker + `(\d+)`)

// goDeferTupleCall re-points a thunk's rendered call from its parameters to the items of the one tuple it takes. The
// receiver's or callee's snapshot, `ᴛ0`, is the tuple's first item.
func goDeferTupleCall(callExpr string, hasSnapshot bool) string {
	return thunkTempPattern.ReplaceAllStringFunc(callExpr, func(match string) string {
		marker := strings.Index(match, TempVarMarker)
		item, _ := strconv.Atoi(match[marker+len(TempVarMarker):])

		if hasSnapshot {
			item++
		}

		return fmt.Sprintf("%s%s1.Item%d", match[:marker], TempVarMarker, item)
	})
}
