// visitStmt.go - Gbtc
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
	"strings"
)

type StmtContext interface {
	getDefault() StmtContext
}

type FormattingContext struct {
	useNewLine         bool
	includeSemiColon   bool
	useIndent          bool
	forInit            bool // statement is the init clause of a for-loop (single `;`-free clause)
	heapTypeDeclTarget *strings.Builder
}

func DefaultFormattingContext() FormattingContext {
	return FormattingContext{
		useNewLine:         true,
		includeSemiColon:   true,
		useIndent:          true,
		forInit:            false,
		heapTypeDeclTarget: nil,
	}
}

func (c FormattingContext) getDefault() StmtContext {
	return DefaultFormattingContext()
}

type BlockStmtContext struct {
	format      FormattingContext
	innerPrefix string
	innerSuffix string
	outerPrefix string
	outerSuffix string
}

func DefaultBlockStmtContext() BlockStmtContext {
	return BlockStmtContext{
		format:      DefaultFormattingContext(),
		innerPrefix: "",
		innerSuffix: "",
		outerPrefix: "",
		outerSuffix: "",
	}
}

func (c BlockStmtContext) getDefault() StmtContext {
	return DefaultBlockStmtContext()
}

type LabeledStmtContext struct {
	label string
}

func DefaultLabeledStmtContext() LabeledStmtContext {
	return LabeledStmtContext{
		label: "",
	}
}

func (c LabeledStmtContext) getDefault() StmtContext {
	return DefaultLabeledStmtContext()
}

func getStmtContext[TContext StmtContext](contexts []StmtContext) TContext {
	var zeroValue TContext

	if len(contexts) == 0 {
		return zeroValue.getDefault().(TContext)
	}

	for _, context := range contexts {
		if context != nil {
			if targetContext, ok := context.(TContext); ok {
				return targetContext
			}
		}
	}

	return zeroValue.getDefault().(TContext)
}

// visitListStmt converts one statement of a statement LIST — a block body, a `case` or `select`
// clause body — where every statement occupies its own emitted line or lines.
//
// That is the only slot in which a Go end-of-line comment can be honored as one: the statement's
// text ends the current output line, so a comment written straight after it trails the statement
// exactly as it did in the source (writeTrailingComment). The init clause of an `if`/`for`/`switch`
// is deliberately NOT a list statement — the rest of the header follows it on the same line — which
// is why those callers keep calling visitStmt directly.
func (v *Visitor) visitListStmt(stmt ast.Stmt) {
	v.visitStmt(stmt, []StmtContext{})
	v.writeTrailingComment(stmt.End())
	v.trailingCommentAnchor = commentAnchor{}
}

func (v *Visitor) visitStmt(stmt ast.Stmt, contexts []StmtContext) {
	// `*p = x` right after `p := new(T)`: the box was built from x (collectUnsizedNewStores).
	if v.unsizedNewStoreStmts[stmt] {
		return
	}

	v.lastStatementWasReturn = false
	// Position map: this statement's Go line, carried in the text so the block-builder swaps
	// and hoisted-declaration splices below move it with the statement (positionMapOperations).
	v.writePositionSentinelCalls(stmt.Pos(), sentinelCallRoots(stmt)...)
	v.writeStackAppendMove(stmt)

	if call, ok := v.pullYields[stmt]; ok {
		v.visitPullYield(call)
		return
	}

	switch stmtType := stmt.(type) {
	case *ast.AssignStmt:
		format := getStmtContext[FormattingContext](contexts)
		v.visitAssignStmt(stmtType, format)
	case *ast.BlockStmt:
		context := getStmtContext[BlockStmtContext](contexts)
		v.visitBlockStmt(stmtType, context)
	case *ast.BranchStmt:
		v.visitBranchStmt(stmtType)
	case *ast.CommClause:
		v.visitCommClause(stmtType)
	case *ast.DeclStmt:
		if !v.hoistRangeFuncResult(stmtType) {
			v.visitDeclStmt(stmtType)
		}
	case *ast.DeferStmt:
		v.visitDeferStmt(stmtType)
	case *ast.ExprStmt:
		format := getStmtContext[FormattingContext](contexts)
		v.visitExprStmt(stmtType, format)
	case *ast.ForStmt:
		target := getStmtContext[LabeledStmtContext](contexts)
		v.visitForStmt(stmtType, target)
	case *ast.GoStmt:
		v.visitGoStmt(stmtType)
	case *ast.IfStmt:
		v.visitIfStmt(stmtType)
	case *ast.IncDecStmt:
		format := getStmtContext[FormattingContext](contexts)
		v.visitIncDecStmt(stmtType, format)
	case *ast.LabeledStmt:
		v.visitLabeledStmt(stmtType)
	case *ast.RangeStmt:
		target := getStmtContext[LabeledStmtContext](contexts)
		v.visitRangeStmt(stmtType, target)
	case *ast.ReturnStmt:
		v.visitReturnStmt(stmtType)
		v.lastStatementWasReturn = true
		v.lastReturnIndentLevel = v.indentLevel
	case *ast.SelectStmt:
		target := getStmtContext[LabeledStmtContext](contexts)
		v.visitSelectStmt(stmtType, target)
	case *ast.SendStmt:
		format := getStmtContext[FormattingContext](contexts)
		v.visitSendStmt(stmtType, format)
	case *ast.SwitchStmt:
		target := getStmtContext[LabeledStmtContext](contexts)
		v.visitSwitchStmt(stmtType, target)
	case *ast.TypeSwitchStmt:
		target := getStmtContext[LabeledStmtContext](contexts)
		v.visitTypeSwitchStmt(stmtType, target)
	case *ast.BadStmt:
		v.showWarning("@visitStmt - BadStmt encountered: %#v", stmtType)
	case *ast.EmptyStmt:
		// Nothing to do, but for a placeholder of the range-over-func lowering, which stands for one C# line.
		if text, found := rangeFuncRawStmt(stmtType); found {
			v.outputBuilder.WriteString(v.newline)
			v.outputBuilder.WriteString(v.indent(v.indentLevel))
			v.outputBuilder.WriteString(text)
		}
	default:
		panic(fmt.Sprintf("@visitStmt - Unexpected Stmt type: %#v", v.getPrintedNode(stmtType)))
	}

	// Every statement drains the KeepAlives its own calls named (a funnel's ᴋ temps, a
	// bridged-wrapper argument's box — syscallKeepAliveAnalysis.go). Assign and Expr statements
	// were the only drain points until 2026-09-05, which left a box named inside an `if` condition
	// to be drained by whatever statement was converted NEXT — inside the body or after it
	// (measured in internal/concurrent's emission: still correct by liveness, since a use on any
	// path after the call keeps the local live at it, but placed by accident, and a body with no
	// draining statement would have carried the box into the next function). A `for` INIT or POST
	// clause is emitted inside the header, where nothing can follow it: visitForStmt places what it queues.
	if format := getStmtContext[FormattingContext](contexts); format.includeSemiColon || !v.inForPost && !format.forInit {
		v.drainSyscallKeepAlive()
	}
}
