// gotoLoopBlocks.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns the C# block that a variable declared after a label takes when a later `goto` jumps back over it.
//
// Go makes a new variable each time a declaration runs, so in `again: x := i; … func() int { return x } …; goto again`
// every function literal keeps an x of its own. C# makes the captured variables of a block once, when the block is
// entered, and a goto inside a block does not enter it again: all the literals share the last x. The declaration
// therefore starts a block of its own, which ends where the enclosing one does, and the goto leaves it.
//
// Nothing can jump into the new block: Go refuses a goto that passes over a variable's declaration.
//
// A method value (`c.get`), and the method of a `go` statement, takes its receiver when the statement runs. The C#
// copies the receiver to a local ahead of the statement, which would be shared the same way. A declaration that holds
// one starts a block too. Any other statement is put in a block alone, because Go lets a goto pass over it.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
)

// gotoBlock says which C# block, if any, starts at a statement.
type gotoBlock int

const (
	gotoBlockNone gotoBlock = iota
	gotoBlockToEnd
	gotoBlockAlone
)

// gotoBlocks answers the blocks of the statements in list, by index, and how many of them run to its end.
func (v *Visitor) gotoBlocks(list []ast.Stmt) (blocks map[int]gotoBlock, toEnd int) {
	labels := map[types.Object]int{}

	for i, stmt := range list {
		for {
			labeled, isLabeled := stmt.(*ast.LabeledStmt)

			if !isLabeled {
				break
			}

			labels[v.info.Defs[labeled.Label]] = i
			stmt = labeled.Stmt
		}
	}

	if len(labels) == 0 {
		return nil, 0
	}

	blocks = map[int]gotoBlock{}

	// The label of a block's first statement stands outside the block, and any later one inside it.
	lastStart := -1

	for i, stmt := range list {
		if !v.gotoRepeats(list, i, lastStart, labels) {
			continue
		}

		stmt = unlabeled(stmt)
		declared := v.declaredVars(stmt)
		bindsReceiver := v.bindsReceiver(stmt)

		switch {
		case len(declared) > 0 && (bindsReceiver || v.literalNames(list[i:], declared)):
			blocks[i] = gotoBlockToEnd
			lastStart = i
			toEnd++
		case bindsReceiver:
			blocks[i] = gotoBlockAlone
		}
	}

	return blocks, toEnd
}

// gotoRepeats reports whether a goto in list[i:] jumps to a label of list after lastStart and no later than i, which
// runs list[i] again without entering a block.
func (v *Visitor) gotoRepeats(list []ast.Stmt, i, lastStart int, labels map[types.Object]int) bool {
	found := false

	for _, stmt := range list[i:] {
		ast.Inspect(stmt, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.BranchStmt:
				if node.Tok == token.GOTO {
					target, inList := labels[v.info.Uses[node.Label]]
					found = found || inList && target > lastStart && target <= i
				}
			}

			return !found
		})
	}

	return found
}

// declaredVars answers the variables stmt declares.
func (v *Visitor) declaredVars(stmt ast.Stmt) map[types.Object]bool {
	declared := map[types.Object]bool{}

	declare := func(ident *ast.Ident) {
		if obj, isVar := v.info.Defs[ident].(*types.Var); isVar {
			declared[obj] = true
		}
	}

	switch node := stmt.(type) {
	case *ast.AssignStmt:
		if node.Tok == token.DEFINE {
			for _, lhs := range node.Lhs {
				if ident, isIdent := lhs.(*ast.Ident); isIdent {
					declare(ident)
				}
			}
		}
	case *ast.DeclStmt:
		if decl, isGen := node.Decl.(*ast.GenDecl); isGen {
			for _, spec := range decl.Specs {
				if value, isValue := spec.(*ast.ValueSpec); isValue {
					for _, name := range value.Names {
						declare(name)
					}
				}
			}
		}
	}

	return declared
}

// literalNames reports whether a function literal in stmts names one of vars.
func (v *Visitor) literalNames(stmts []ast.Stmt, vars map[types.Object]bool) bool {
	named := false

	for _, stmt := range stmts {
		ast.Inspect(stmt, func(n ast.Node) bool {
			// The lowered body of a range-over-func loop runs only while its loop does (rangeFuncLowering.go).
			if lit, isLit := n.(*ast.FuncLit); isLit && !isRangeFuncLit(lit) {
				ast.Inspect(lit.Body, func(inner ast.Node) bool {
					ident, isIdent := inner.(*ast.Ident)
					named = named || isIdent && vars[v.info.Uses[ident]]

					return !named
				})
			}

			return !named
		})
	}

	return named
}

// bindsReceiver reports whether stmt itself, and not a block or a function literal inside it, takes the receiver of a
// method to call later.
func (v *Visitor) bindsReceiver(stmt ast.Stmt) bool {
	binds := false
	called := map[ast.Expr]bool{}

	ast.Inspect(stmt, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit, *ast.BlockStmt:
			return false
		case *ast.GoStmt:
			binds = binds || v.selectsMethod(node.Call.Fun)
		case *ast.CallExpr:
			called[ast.Unparen(node.Fun)] = true
		case *ast.SelectorExpr:
			binds = binds || !called[node] && v.selectsMethod(node)
		}

		return !binds
	})

	return binds
}

// selectsMethod reports whether expr selects a method of a value.
func (v *Visitor) selectsMethod(expr ast.Expr) bool {
	selector, isSelector := ast.Unparen(expr).(*ast.SelectorExpr)

	if !isSelector {
		return false
	}

	selection := v.info.Selections[selector]
	return selection != nil && selection.Kind() == types.MethodVal
}

// unlabeled answers the statement stmt's labels stand on.
func unlabeled(stmt ast.Stmt) ast.Stmt {
	for {
		labeled, isLabeled := stmt.(*ast.LabeledStmt)

		if !isLabeled {
			return stmt
		}

		stmt = labeled.Stmt
	}
}

// startGotoBlock opens block ahead of stmt. A labeled statement opens it after its label, which
// the goto has to reach (visitLabeledStmt).
func (v *Visitor) startGotoBlock(block gotoBlock, stmt ast.Stmt) {
	if block == gotoBlockNone {
		return
	}

	if labeled, isLabeled := stmt.(*ast.LabeledStmt); isLabeled {
		v.gotoBlockLabeled, v.gotoBlockOfLabeled = labeled, block
		return
	}

	v.outputBuilder.WriteString(v.newline)
	v.writeOutput("{")
	v.indentLevel++
}

// endGotoBlock closes block after its statement where it holds that statement alone.
func (v *Visitor) endGotoBlock(block gotoBlock) {
	if block == gotoBlockAlone {
		v.closeGotoBlocks(1)
	}
}

// closeGotoBlocks closes count blocks: those that run to the end of a statement list, once it has been written.
func (v *Visitor) closeGotoBlocks(count int) {
	for range count {
		v.indentLevel--
		v.outputBuilder.WriteString(v.newline)
		v.writeOutput("}")
	}
}
