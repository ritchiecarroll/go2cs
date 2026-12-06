// loopVarVersion.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/token"
	"go/version"
)

// loopVarsPerLoop reports whether the loop at pos sits in a file whose Go language version is before
// go1.22. Before go1.22 a `for` or `range` statement declares ONE variable for the whole loop, and a
// closure, a stored address or a deferred closure sees the value the loop left in it; from go1.22 on
// each iteration has its own. The version is the file's own, as go/types records it in
// Info.FileVersions: the module's `go` line, raised or lowered by the file's `//go:build go1.N` line.
// A module with no `go` line records go1.16 (the go command's default). A standard library file
// records no version and keeps per-iteration variables, as does any file with no recorded version.
func (v *Visitor) loopVarsPerLoop(pos token.Pos) bool {
	if v.info == nil || len(v.info.FileVersions) == 0 || v.fset == nil {
		return false
	}

	tokenFile := v.fset.File(pos)

	if tokenFile == nil {
		return false
	}

	if perLoop, cached := v.perLoopVarFiles[tokenFile]; cached {
		return perLoop
	}

	perLoop := false

	for file, fileVersion := range v.info.FileVersions {
		if file.FileStart <= pos && pos <= file.FileEnd {
			perLoop = version.IsValid(fileVersion) && version.Compare(fileVersion, "go1.22") < 0
			break
		}
	}

	if v.perLoopVarFiles == nil {
		v.perLoopVarFiles = make(map[*token.File]bool)
	}

	v.perLoopVarFiles[tokenFile] = perLoop

	return perLoop
}

// sharedRangeVarIdents returns the variables of a `for k, v := range x` loop in a file before go1.22
// (see loopVarsPerLoop) that must be declared ONCE, before the loop, or nil when the loop emits as
// before. The C# foreach declares its variables per iteration, which is right from go1.22 on and
// observably wrong before it whenever a variable outlives its iteration: a body func literal
// captures it, a deferred or go callee is synthesized over it, or its address is taken (a heap box).
// Every non-blank variable of such a loop is returned, because the loop is then emitted as the
// assigning form (`for k, v = range x`), which assigns both.
func (v *Visitor) sharedRangeVarIdents(rangeStmt *ast.RangeStmt) []*ast.Ident {
	if rangeStmt.Tok != token.DEFINE || !v.loopVarsPerLoop(rangeStmt.For) {
		return nil
	}

	var idents []*ast.Ident
	shared := false

	for _, expr := range []ast.Expr{rangeStmt.Key, rangeStmt.Value} {
		ident, ok := expr.(*ast.Ident)

		if !ok || ident.Name == "_" {
			continue
		}

		obj := v.info.Defs[ident]

		if obj == nil {
			continue
		}

		idents = append(idents, ident)

		if v.funcLitReferences(rangeStmt.Body, obj) || v.deferOrGoCalleeReferences(rangeStmt.Body, obj) || v.identHasHeapBox(obj, obj.Type()) {
			shared = true
		}
	}

	if !shared {
		return nil
	}

	return idents
}

// visitSharedVarRangeStmt emits a range loop whose variables are shared across iterations (see
// sharedRangeVarIdents): a block holding one declaration per variable (its heap box when its address
// is taken) and the loop, which assigns them each iteration. The block keeps the variables scoped to
// the loop, as Go scopes them, so a sibling loop may reuse the names.
//
//	{
//	    nint v = default;
//	    foreach (var (_, vᴛ1) in range(xs)) {
//	        v = vᴛ1;
//	        …
//	    }
//	}
func (v *Visitor) visitSharedVarRangeStmt(rangeStmt *ast.RangeStmt, target LabeledStmtContext, idents []*ast.Ident) {
	v.outputBuilder.WriteString(v.newline)
	v.writeOutput("{")
	v.indentLevel++

	// The declarations below are written BEFORE visitRangeStmt converts the range expression, and an anonymous
	// struct written inline there (`for _, c := range []struct{…}{…}`) is lifted only by that conversion: the
	// declaration found no lifted name, deferred to the package registry, which never holds a function-local lift,
	// and emitted the raw Go type (testify assert's assertion_order_test, go 1.17). The lift the conversion performs
	// is made here first, and the conversion then finds the type lifted. A go1.22 loop declares its box in the body,
	// after the conversion, so it never met this.
	v.liftInlineRangeOperandStruct(rangeStmt.X)

	for _, ident := range idents {
		decl := v.convertToHeapTypeDecl(ident, true)

		if decl == "" {
			identType := v.info.TypeOf(ident)
			decl = v.getCSharpTypeName(identType) + " " + getSanitizedIdentifier(v.getIdentName(ident)) + " = " + v.zeroValueInitializer(identType) + ";"
		}

		v.outputBuilder.WriteString(v.newline)
		v.writeOutput("%s", decl)
	}

	if v.sharedVarRanges == nil {
		v.sharedVarRanges = make(map[*ast.RangeStmt]bool)
	}

	v.sharedVarRanges[rangeStmt] = true
	v.visitRangeStmt(rangeStmt, target)
	v.indentLevel--
	v.outputBuilder.WriteString(v.newline)
	v.writeOutput("}")
}

// liftInlineRangeOperandStruct lifts the anonymous struct type of a range operand written as a composite literal,
// exactly as convCompositeLit lifts it (same name, same indent offset), so a declaration written before the operand
// is converted can name it. A type already lifted is left alone, which is also what makes the later conversion skip
// its own lift.
func (v *Visitor) liftInlineRangeOperandStruct(operand ast.Expr) {
	compositeLit, ok := ast.Unparen(operand).(*ast.CompositeLit)

	if !ok {
		return
	}

	structType, exprType := v.extractStructType(compositeLit.Type)

	if structType == nil || v.liftedTypeExists(structType) {
		return
	}

	var indentOffset int

	if v.inFunction {
		indentOffset = 1
	}

	v.indentLevel += indentOffset
	v.visitStructType(structType, exprType, "type", nil, true, nil)
	v.indentLevel -= indentOffset
}

// forStmtSharesClauseVars reports whether a three-clause loop in a file before go1.22 declares a clause variable
// with a heap box: its address is taken, or a closure that shares it reaches it through the box. The box is declared
// before the C# `for` (the clause variable is the loop's one variable), so the loop takes a block of its own, as the
// range form does (visitSharedVarRangeStmt): the box then claims its name only inside that block, and a sibling
// loop's same-named variable cannot collide with it (CS0136). A clause variable a closure captures natively needs no
// block: the C# `for` variable is already one variable for the whole loop.
func (v *Visitor) forStmtSharesClauseVars(forStmt *ast.ForStmt) bool {
	assign, ok := forStmt.Init.(*ast.AssignStmt)

	if !ok || assign.Tok != token.DEFINE || !v.loopVarsPerLoop(forStmt.For) {
		return false
	}

	for _, lhs := range assign.Lhs {
		ident, ok := lhs.(*ast.Ident)

		if !ok || ident.Name == "_" {
			continue
		}

		obj := v.info.Defs[ident]

		if obj == nil {
			continue
		}

		if v.identHasHeapBox(obj, obj.Type()) {
			return true
		}
	}

	return false
}

// visitSharedVarForStmt writes a three-clause loop whose clause variable outlives an iteration inside a block of
// its own (see forStmtSharesClauseVars).
func (v *Visitor) visitSharedVarForStmt(forStmt *ast.ForStmt, target LabeledStmtContext) {
	v.outputBuilder.WriteString(v.newline)
	v.writeOutput("{")
	v.indentLevel++

	if v.sharedVarFors == nil {
		v.sharedVarFors = make(map[*ast.ForStmt]bool)
	}

	v.sharedVarFors[forStmt] = true
	v.visitForStmt(forStmt, target)
	v.indentLevel--
	v.outputBuilder.WriteString(v.newline)
	v.writeOutput("}")
}
