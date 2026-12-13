// tempNumbering.go - Gbtc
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
)

// The converter's numbered temps share one spelling, `ᴛ<n>`, and C# refuses a local that a scope declares twice
// (CS0128) or that an enclosing scope already declares (CS0136). Three families declare such locals in a function's
// statement scopes, and each takes its numbers from a range of its own, so no two can meet in either direction:
//
//   - a type switch's binding-less label temp, `case {} ᴛ<base+i> when …`, is below L, the count of type-switch case
//     labels in the function (visitTypeSwitchClauseBody numbers base+i from the labels of the enclosing clauses);
//   - an expression switch's tag temp, `case var ᴛ when …`, is the bare `ᴛ` for the outermost switch, and ᴛ<L+d> for
//     a switch nested at depth d > 1, at most L+D, where D is the function's deepest expression-switch nesting;
//   - a statement temp, the hoist of a multi-value spread, a converted tuple, a return spill or a ref-lowered value,
//     is numbered from the file's counter, and never at or below L+D (reserveStatementTemps).
//
// A function with no switch keeps the counter as it is. A lambda parameter (a defer or go thunk's `ᴛ1 => …`) may
// shadow any of these, and a generated method body (a linkname bridge) declares its temps in a body of its own.

// functionTempRanges caches L and D for the function being emitted.
type functionTempRanges struct {
	body        *ast.BlockStmt
	labels      int
	switchDepth int
}

// tempScopeBody is the body whose labels and switches bound the statement temps at the emission point: the enclosing
// function declaration's, or, in a package-level initializer, the outermost func literal's. A package-level literal
// is checked first, since currentFuncDecl still holds the file's previous declaration there.
func (v *Visitor) tempScopeBody() *ast.BlockStmt {
	if !v.inFunction {
		return nil
	}

	if v.packageLevelFuncLit != nil {
		return v.packageLevelFuncLit.Body
	}

	if v.currentFuncDecl == nil {
		return nil
	}

	return v.currentFuncDecl.Body
}

// tempRanges returns L, the type-switch case labels in the function being emitted, and D, its deepest expression-switch
// nesting, both counted through closures, whose bodies stay inside the enclosing sections. Outside a function body
// both are 0.
func (v *Visitor) tempRanges() (labels int, switchDepth int) {
	body := v.tempScopeBody()

	if body == nil {
		return 0, 0
	}

	if v.functionTemps.body == body {
		return v.functionTemps.labels, v.functionTemps.switchDepth
	}

	depth := 0
	var stack []ast.Node

	ast.Inspect(body, func(node ast.Node) bool {
		if node == nil {
			if _, isSwitch := stack[len(stack)-1].(*ast.SwitchStmt); isSwitch {
				depth--
			}

			stack = stack[:len(stack)-1]
			return true
		}

		stack = append(stack, node)

		switch stmt := node.(type) {
		case *ast.TypeSwitchStmt:
			for _, clause := range stmt.Body.List {
				if caseClause, isCase := clause.(*ast.CaseClause); isCase {
					labels += len(caseClause.List)
				}
			}
		case *ast.SwitchStmt:
			depth++
			switchDepth = max(switchDepth, depth)
		}

		return true
	})

	v.functionTemps = functionTempRanges{body: body, labels: labels, switchDepth: switchDepth}

	return labels, switchDepth
}

// statementTempFloor is the number a statement temp must exceed: L+D, or L alone when no expression switch nests, since
// a lone switch's tag temp is the bare `ᴛ`.
func (v *Visitor) statementTempFloor() int {
	labels, switchDepth := v.tempRanges()

	if switchDepth < 2 {
		return labels
	}

	return labels + switchDepth
}

// reserveStatementTemps reserves count statement temps and returns their names, numbered from the file's counter but
// past statementTempFloor, and advances the counter past them. The counter only grows, so when a floor makes it jump,
// the temps after the jump, in this function or a later one, continue from the jumped value: the file's numbers stay
// distinct and increasing, and the numbers skipped are never used.
func (v *Visitor) reserveStatementTemps(count int) []string {
	start := max(v.tupleTempIndex, v.statementTempFloor())
	names := make([]string, count)

	for i := range count {
		names[i] = fmt.Sprintf("%s%d", TempVarMarker, start+i+1)
	}

	v.tupleTempIndex = start + count

	return names
}

// switchTagTempName names the tag temp of an expression switch nested at depth: the bare `ᴛ` for the outermost, and
// ᴛ<L+depth> below it, past the function's type-switch label temps.
func (v *Visitor) switchTagTempName(depth int) string {
	if depth < 2 {
		return TempVarMarker
	}

	labels, _ := v.tempRanges()

	return fmt.Sprintf("%s%d", TempVarMarker, labels+depth)
}
