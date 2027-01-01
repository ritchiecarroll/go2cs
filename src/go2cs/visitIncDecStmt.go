// visitIncDecStmt.go - Gbtc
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
	"strings"
)

func (v *Visitor) visitIncDecStmt(incDecStmt *ast.IncDecStmt, format FormattingContext) {
	// `x++` / `x--` reads AND writes the operand, so it must be assignable. A field accessed through
	// a pointer must therefore use the assignable `.Value` dereference, not the value-returning `~`:
	// `(~mp).ncgocall++` increments a field of an rvalue (CS1059). Convert the operand in assignment
	// context so a pointer-field selector emits `mp.Value.ncgocall++`.
	assignContext := DefaultLambdaContext()
	assignContext.isAssignment = true
	v.markHeaderFieldStores(incDecStmt.X)

	contexts := []ExprContext{assignContext}

	// An INDEX operand (`req.Count["hits"]++`) is likewise a write: mark it the assignment
	// target so its BASE takes the `.Value` path too (see IndexExprContext.isAssignmentTarget).
	if _, isIndex := incDecStmt.X.(*ast.IndexExpr); isIndex {
		indexContext := DefaultIndexExprContext()
		indexContext.isAssignmentTarget = true
		contexts = append(contexts, indexContext)
	}

	// A dereferenced pointer-cast operand (`*(*int32)(unsafe.Pointer(p))++`) is a write as well: it takes the
	// box's `.Value`, as the same operand does on the left of an assignment (visitAssignStmt). The prefix `~`
	// form is a value, and incrementing it does not compile (CS1059).
	if _, isStar := incDecStmt.X.(*ast.StarExpr); isStar {
		starExprContext := DefaultStarExprContext()
		starExprContext.inLhsAssign = true
		contexts = append(contexts, starExprContext)
	}

	// The operand can need declarations of its own ahead of the statement, as any statement's can (visitExprStmt): the
	// copy of a method value's receiver in an index, `xs[store(o.Get)]++`, or a call Go runs before it reads an operand.
	// Go defines `x++` as `x += 1`, so the operand is ordered as that statement's left side is. A for statement's post
	// clause brings a sink of its own (visitForStmt).
	savedHoist := v.hoistedDecls
	var hoistBuf *strings.Builder

	if format.useNewLine {
		hoistBuf = &strings.Builder{}
		v.hoistedDecls = hoistBuf
	}

	defer func() { v.hoistedDecls = savedHoist }()

	// `h.Len++` on a header that is committed after the statement, as visitAssignStmt commits `h.Len = n`.
	var commits []string

	if format.useNewLine && format.includeSemiColon {
		commits = v.interfaceHeaderFieldCommits(v.interfaceHeaderTargets([]ast.Expr{incDecStmt.X}), func(name string, value string) {
			hoistBuf.WriteString(fmt.Sprintf("%s%svar %s = %s;%s", v.newline, v.indent(v.indentLevel), name, value, v.newline))
		})
	}

	endOperandOrder := v.beginOperandOrder([]ast.Expr{incDecStmt.X}, true)
	defer endOperandOrder()

	ident := v.convExpr(incDecStmt.X, contexts)

	if hoistBuf != nil && hoistBuf.Len() > 0 {
		// The hoisted declarations carry their own leading newline and indentation.
		v.outputBuilder.WriteString(hoistBuf.String())
	} else if format.useNewLine {
		v.outputBuilder.WriteString(v.newline)
	}

	if format.useIndent {
		v.writeOutput("")
	}

	if incDecStmt.Tok == token.INC {
		v.outputBuilder.WriteString(fmt.Sprintf("%s++", ident))
	} else {
		v.outputBuilder.WriteString(fmt.Sprintf("%s--", ident))
	}

	if format.includeSemiColon {
		v.outputBuilder.WriteRune(';')
	}

	for _, commit := range commits {
		v.outputBuilder.WriteString(fmt.Sprintf("%s%s%s", v.newline, v.indent(v.indentLevel), commit))
	}
}
