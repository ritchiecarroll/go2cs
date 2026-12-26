// namedResultReturn.go - Gbtc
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
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// lastingResultReturn is how an explicit return stores the named results that something still reads after it:
//
//	func open() (db *DB) { t.Cleanup(func() { db.Close() }); return connect() }
//
// `return connect()` assigns db in Go, and the literal closes what it returned. A function that defers assigns its
// results already (namedReturnDeferMode); one that does not returned the value past the variable.
type lastingResultReturn struct {
	stored []bool // per result: the return stores it

	// inline is `return (n = 0, err);`: nothing after the first store reads a variable it sets or runs code. Otherwise
	// the results are stored first, `(n, error errᴛ1) = f(); return (n, errᴛ1);`.
	inline  bool
	targets []string
	values  []string
	methods []string // valueAssignMethod of a stored result with array storage
}

// lastingResults returns the stores an explicit return makes, or nil when it makes none.
func (v *Visitor) lastingResults(returnStmt *ast.ReturnStmt, signature *types.Signature) *lastingResultReturn {
	if len(returnStmt.Results) == 0 || signature == nil || signature.Results().Len() == 0 || signature.Results().At(0).Name() == "" {
		return nil
	}

	// A function that defers assigns every result already.
	if v.namedReturnDeferMode {
		return nil
	}

	results := signature.Results()
	oneCall := len(returnStmt.Results) != results.Len()
	plan := &lastingResultReturn{stored: make([]bool, results.Len()), inline: !oneCall}
	first := -1

	for i := range results.Len() {
		if result := results.At(i); !isDiscardedVar(result.Name()) && v.resultReadAfterReturn(result) {
			if !oneCall {
				if ident, isIdent := ast.Unparen(returnStmt.Results[i]).(*ast.Ident); isIdent && v.info.ObjectOf(ident) == result {
					continue
				}
			}

			plan.stored[i] = true

			if first < 0 {
				first = i
			}
		}
	}

	if first < 0 {
		return nil
	}

	plan.targets = make([]string, results.Len())
	plan.values = make([]string, results.Len())
	plan.methods = make([]string, results.Len())

	for i := range results.Len() {
		result := results.At(i)

		if plan.stored[i] {
			plan.targets[i] = v.namedResultName(result)

			// Inside a function literal a boxed result is read through its box (namedReturnAssignTargets).
			if ident := v.getVarIdent(result); ident != nil && v.lambdaCapture != nil && v.lambdaCapture.conversionInLambda && v.isLambdaBoxRefVar(result) {
				plan.targets[i] = AddressPrefix + v.boxBaseName(ident) + namedResultBoxAccessor(result.Type())
			}

			plan.values[i] = v.namedResultCopy(result, plan.targets[i])
			plan.methods[i] = valueAssignMethod(result.Type())

			if plan.methods[i] != "" || plan.values[i] != plan.targets[i] {
				plan.inline = false
			}
		}

		if !oneCall && i > first && !resultReadsNothing(returnStmt.Results[i], v.info) {
			plan.inline = false
		}
	}

	if plan.inline {
		return plan
	}

	for i := range results.Len() {
		if !plan.stored[i] {
			plan.values[i] = v.reserveStatementTemps(1)[0]
			plan.targets[i] = v.getCSharpTypeName(results.At(i).Type()) + " " + plan.values[i]
		}
	}

	return plan
}

// open writes what stands before the results: the store's target and `=`.
func (plan *lastingResultReturn) open(v *Visitor, result *strings.Builder) (after string) {
	if len(plan.targets) == 1 {
		if plan.methods[0] == "" {
			result.WriteString(plan.targets[0] + " = ")
			return ""
		}

		result.WriteString(v.valueAssignOpen(plan.methods[0], plan.targets[0]))
		return ")"
	}

	targets := make([]string, len(plan.targets))

	for i, target := range plan.targets {
		targets[i] = target

		if plan.methods[i] != "" {
			temp := v.reserveStatementTemps(1)[0]
			targets[i] = "var " + temp
			plan.methods[i] = " " + v.valueAssignCall(plan.methods[i], target, temp) + ";"
		}
	}

	result.WriteString("(" + strings.Join(targets, ", ") + ") = ")
	return ""
}

// close writes what follows the stores: the in-place copies of arrays, and the return.
func (plan *lastingResultReturn) close(result *strings.Builder) {
	if len(plan.targets) == 1 {
		result.WriteString(fmt.Sprintf(" return %s;", plan.values[0]))
		return
	}

	for _, assign := range plan.methods {
		result.WriteString(assign)
	}

	result.WriteString(fmt.Sprintf(" return (%s);", strings.Join(plan.values, ", ")))
}

// resultReadsNothing reports whether a result is a literal, a constant, nil, or a variable by its name: one that runs no
// code. The variable may be another result, which the store ahead of it can have changed, so that one does not count.
func resultReadsNothing(expr ast.Expr, info *types.Info) bool {
	switch node := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		return true
	case *ast.Ident:
		variable, isVar := info.Uses[node].(*types.Var)
		return !isVar || variable.Kind() != types.ResultVar
	}

	return info.Types[expr].Value != nil
}

// resultReadAfterReturn reports whether something can read a result once its function has returned: a function literal
// that reads it can still be called, or a pointer to it, or a slice of it, is out (addressKept).
func (v *Visitor) resultReadAfterReturn(result *types.Var) bool {
	scope := v.addressTakenScope(result)

	if scope == nil {
		return false
	}

	read := false

	var stack []ast.Node

	ast.Inspect(scope, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		if read {
			return false
		}

		stack = append(stack, n)

		if ident, isIdent := n.(*ast.Ident); isIdent && v.info.Uses[ident] == result {
			read = v.addressKept(stack) || (!onlyAssigned(ident, stack) && v.literalOutlivesCall(result, stack, scope))
		}

		return true
	})

	return read
}

// onlyAssigned reports whether the identifier at the top of stack is a target of `=`, a use that reads nothing.
func onlyAssigned(ident *ast.Ident, stack []ast.Node) bool {
	assign, isAssign := stack[len(stack)-2].(*ast.AssignStmt)
	return isAssign && assign.Tok == token.ASSIGN && slices.Contains(assign.Lhs, ast.Expr(ident))
}

// literalOutlivesCall is usedInLastingLiteral, less the literals of a local that is only ever called (`help := func() {…}`):
// such a literal runs after the function only where a lasting literal calls it. A literal
// cannot name a local declared after it, so the search ends.
func (v *Visitor) literalOutlivesCall(obj types.Object, stack []ast.Node, scope ast.Node) bool {
	if !usedInLastingLiteral(obj, stack) {
		return false
	}

	for i, n := range stack {
		if lit, isLit := n.(*ast.FuncLit); !isLit || nodeContains(lit, obj.Pos()) || !usedInLastingLiteral(obj, stack[:i+1]) {
			continue
		}

		assign, isAssign := stack[i-1].(*ast.AssignStmt)

		if !isAssign || assign.Tok != token.DEFINE || len(assign.Lhs) != 1 {
			return true
		}

		name, isIdent := assign.Lhs[0].(*ast.Ident)

		if !isIdent {
			return true
		}

		local := v.info.Defs[name]

		if local == nil || !v.objectOnlyCalled(local, scope) {
			return true
		}

		if v.calledFromLastingLiteral(local, scope) {
			return true
		}
	}

	return false
}

// calledFromLastingLiteral reports whether a literal that outlives the call uses the local, or a go statement starts it.
func (v *Visitor) calledFromLastingLiteral(local types.Object, scope ast.Node) bool {
	lasting := false

	var stack []ast.Node

	ast.Inspect(scope, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		if lasting {
			return false
		}

		stack = append(stack, n)

		if ident, isIdent := n.(*ast.Ident); isIdent && v.info.Uses[ident] == local {
			_, isGo := stack[len(stack)-3].(*ast.GoStmt)
			lasting = isGo || v.literalOutlivesCall(local, stack, scope)
		}

		return true
	})

	return lasting
}
