// sstringViewLifetime.go - Gbtc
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
	"go/types"
	"slices"
)

// `s := string(b)` copies b's bytes in Go. Emitted as an sstring, s is a view of them (markSStringEligible), which reads
// the same only while nobody writes the bytes. The name b does not say who can: a method that owns the buffer, a second
// slice of the array, another goroutine. So the view is kept only where nothing that could write bytes runs between the
// conversion and a read of s:
//
//	b := r.buf
//	s := string(b)
//	r.next()          // may write r.buf
//	return s == "fig" // must see the old bytes: s is an @string, a copy
//
// The walk follows the statements in the order they run. What it does not know it takes for a write: every call but a
// conversion and the builtins that store nothing, every channel operation, and every store but one into a map or into a
// local variable whose address nobody has. The type stored says nothing: package unsafe lays a []uint32 over the same
// bytes. A read inside the arguments of a call comes before the call.

// viewLifetime is one walk, for the view held by the local obj, declared at declIdent.
type viewLifetime struct {
	v         *Visitor
	obj       types.Object
	declIdent *ast.Ident
	body      *ast.BlockStmt // the body viewMayGoStale was given
	stale     bool           // a read of obj may come after a write
	targets   []*jumpTarget  // the loops, switches and selects around the statement, the innermost last
	label     string         // the label of the statement that comes next
}

// jumpTarget is a statement that a break ends or a continue starts again. What was written goes with the jump: the list
// the jump stands in may have a return further down, `if c { r.next(); if d { break }; return }`.
type jumpTarget struct {
	label           string
	isLoop          bool
	left            bool // a break leaves it
	leftWritten     bool // one after a write
	repeatedWritten bool // a continue after a write
}

// enter puts a statement that a break can end on the stack; leave takes it off.
func (w *viewLifetime) enter(isLoop bool) *jumpTarget {
	target := &jumpTarget{label: w.label, isLoop: isLoop}
	w.label = ""
	w.targets = append(w.targets, target)

	return target
}

func (w *viewLifetime) leave() {
	w.targets = w.targets[:len(w.targets)-1]
}

// jump hands the state at a break or a continue to the statement it names.
func (w *viewLifetime) jump(s *ast.BranchStmt, written bool) {
	for _, target := range slices.Backward(w.targets) {
		if s.Label != nil && s.Label.Name != target.label || s.Tok == token.CONTINUE && !target.isLoop {
			continue
		}

		if s.Tok == token.BREAK {
			target.left = true
			target.leftWritten = target.leftWritten || written
		} else {
			target.repeatedWritten = target.repeatedWritten || written
		}

		return
	}
}

// viewMayGoStale reports whether the bytes the local obj views may be written before one of its reads. body is a
// function body that holds the declaration.
func (v *Visitor) viewMayGoStale(obj types.Object, declIdent *ast.Ident, body *ast.BlockStmt) bool {
	// The function that declares the local runs the walk's statements: the innermost func literal around it, or body.
	declaringBody := body
	hasGoto := false

	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			if containsNode(n.Body, declIdent) {
				declaringBody = n.Body
			}
		case *ast.BranchStmt:
			hasGoto = hasGoto || n.Tok == token.GOTO
		}

		return true
	})

	if hasGoto {
		return true
	}

	walk := &viewLifetime{v: v, obj: obj, declIdent: declIdent, body: body}
	walk.stmt(declaringBody, false)

	return walk.stale
}

// containsNode reports whether target is root or below it.
func containsNode(root, target ast.Node) bool {
	found := false

	ast.Inspect(root, func(n ast.Node) bool {
		found = found || n == target
		return !found
	})

	return found
}

// stmt walks one statement. written says whether the bytes may have been written when it starts; the results say the same
// for its end, and whether its end is reached at all. A break or a continue does not reach it: jump hands the state on.
func (w *viewLifetime) stmt(stmt ast.Stmt, written bool) (writtenAfter, reached bool) {
	switch s := stmt.(type) {
	case nil:
		return written, true
	case *ast.BlockStmt:
		if s == nil {
			return written, true
		}

		return w.stmts(s.List, written)
	case *ast.LabeledStmt:
		w.label = s.Label.Name
		writtenAfter, reached = w.stmt(s.Stmt, written)
		w.label = ""

		return writtenAfter, reached
	case *ast.BranchStmt:
		if s.Tok == token.BREAK || s.Tok == token.CONTINUE {
			w.jump(s, written)
		}

		return written, false
	case *ast.IfStmt:
		written, _ = w.stmt(s.Init, written)
		written = w.simple(s.Cond, written)

		thenWritten, thenReached := w.stmt(s.Body, written)
		elseWritten, elseReached := w.stmt(s.Else, written)

		return thenReached && thenWritten || elseReached && elseWritten, thenReached || elseReached
	case *ast.ForStmt:
		target := w.enter(true)
		defer w.leave()

		written, _ = w.stmt(s.Init, written)

		// Twice: the second round starts with what the first one wrote.
		for range 2 {
			if s.Cond != nil {
				written = w.simple(s.Cond, written)
			}

			bodyWritten, bodyReached := w.stmt(s.Body, written)
			postWritten, _ := w.stmt(s.Post, bodyReached && bodyWritten || target.repeatedWritten)
			written = written || postWritten
		}

		return written || target.leftWritten, true
	case *ast.RangeStmt:
		target := w.enter(true)
		defer w.leave()

		written = w.simple(s.X, written)

		for range 2 {
			written = written || w.rangeStepWrites(s)
			bodyWritten, bodyReached := w.stmt(s.Body, written)
			written = written || bodyReached && bodyWritten || target.repeatedWritten
		}

		return written || target.leftWritten, true
	case *ast.SwitchStmt:
		written, _ = w.stmt(s.Init, written)

		if s.Tag != nil {
			written = w.simple(s.Tag, written)
		}

		return w.clauses(s.Body, written)
	case *ast.TypeSwitchStmt:
		written, _ = w.stmt(s.Init, written)
		written, _ = w.stmt(s.Assign, written)

		return w.clauses(s.Body, written)
	case *ast.SelectStmt:
		return w.clauses(s.Body, written)
	case *ast.ReturnStmt:
		return w.simple(s, written), false
	case *ast.GoStmt, *ast.DeferStmt:
		return w.simple(s, written), true
	case *ast.ExprStmt:
		written = w.simple(s, written)

		call, isCall := ast.Unparen(s.X).(*ast.CallExpr)
		return written, !isCall || w.builtinName(call) != "panic"
	case *ast.AssignStmt:
		if len(s.Lhs) == 1 && s.Lhs[0] == w.declIdent {
			w.simple(s, written)
			return false, true
		}
	}

	return w.simple(stmt, written), true
}

func (w *viewLifetime) stmts(list []ast.Stmt, written bool) (writtenAfter, reached bool) {
	for _, stmt := range list {
		if written, reached = w.stmt(stmt, written); !reached {
			return written, false
		}
	}

	return written, true
}

// clauses walks the clauses of a switch or a select, each from the state before it. One that falls through hands its own
// state on.
func (w *viewLifetime) clauses(body *ast.BlockStmt, written bool) (writtenAfter, reached bool) {
	target := w.enter(false)
	defer w.leave()

	// What runs before a clause: the labels down to its own, all of them before a default clause wherever it stands, and
	// the channels and values of every case before a select waits. Another goroutine may run while it does.
	entries := make([]bool, len(body.List))
	defaultClause := -1
	isSelect := false

	for i, clause := range body.List {
		switch c := clause.(type) {
		case *ast.CaseClause:
			if c.List == nil {
				defaultClause = i
			}

			for _, label := range c.List {
				written = w.simple(label, written)
			}

			entries[i] = written
		case *ast.CommClause:
			isSelect = true

			if c.Comm != nil {
				written, _ = w.stmt(c.Comm, written)
			}

			entries[i] = true
		}
	}

	if defaultClause >= 0 {
		entries[defaultClause] = written
	}

	fellThrough := false

	for i, clause := range body.List {
		var list []ast.Stmt

		switch c := clause.(type) {
		case *ast.CaseClause:
			list = c.Body
		case *ast.CommClause:
			list = c.Body
		}

		clauseWritten, clauseReached := w.stmts(list, entries[i] || fellThrough)
		fellThrough = false

		if len(list) > 0 {
			if branch, isBranch := list[len(list)-1].(*ast.BranchStmt); isBranch && branch.Tok == token.FALLTHROUGH {
				fellThrough = clauseWritten
			}
		}

		if clauseReached {
			reached = true
			writtenAfter = writtenAfter || clauseWritten
		}
	}

	if defaultClause < 0 && !isSelect {
		reached = true
		writtenAfter = writtenAfter || written
	}

	return writtenAfter || target.leftWritten, reached || target.left
}

// rangeStepWrites reports whether taking the next element of a range may write bytes: a channel lets another goroutine
// run, a func is a call, and `for _, b[0] = range x` stores.
func (w *viewLifetime) rangeStepWrites(s *ast.RangeStmt) bool {
	if rangeType := w.v.info.TypeOf(s.X); rangeType == nil {
		return true
	} else {
		switch rangeType.Underlying().(type) {
		case *types.Chan, *types.Signature, *types.Interface:
			return true
		}
	}

	return s.Tok == token.ASSIGN && (w.storeWrites(s.Key) || s.Value != nil && w.storeWrites(s.Value))
}

// simple walks a statement or an expression without control flow inside it. A read of the local is stale when a write
// came before the statement, and also when one is in the same statement beside it: C# may run the call of
// `f(s == "x", r.next())` first. A call the read is an argument of runs after it.
func (w *viewLifetime) simple(node ast.Node, written bool) bool {
	var stack, writes []ast.Node
	var reads [][]ast.Node

	ast.Inspect(node, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		switch n := n.(type) {
		case *ast.FuncLit:
			return false // not run here; the local is not captured (sstringUsesAreSafe)
		case *ast.Ident:
			if n != w.declIdent && w.v.info.ObjectOf(n) == w.obj && !w.readsLengthOnly(stack) {
				reads = append(reads, slices.Clone(stack))
			}
		case *ast.CallExpr:
			if w.callWrites(n) {
				writes = append(writes, n)
			}
		case *ast.UnaryExpr:
			if n.Op == token.ARROW {
				writes = append(writes, n)
			}
		case *ast.SendStmt, *ast.GoStmt, *ast.DeferStmt:
			writes = append(writes, n)
		case *ast.IncDecStmt:
			if w.storeWrites(n.X) {
				writes = append(writes, n)
			}
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				// `a, n := x, 1` stores in an a that is there already.
				if ident, isIdent := lhs.(*ast.Ident); n.Tok == token.DEFINE && isIdent && w.v.info.Defs[ident] != nil {
					continue
				}

				if !w.storeWrites(lhs) {
					continue
				}

				// One store runs after its right side. Several stores may run between the values.
				if len(n.Lhs) == 1 {
					writes = append(writes, n)
				} else {
					writes = append(writes, lhs)
				}
			}
		}

		stack = append(stack, n)
		return true
	})

	for _, read := range reads {
		if written || slices.ContainsFunc(writes, func(write ast.Node) bool { return !slices.Contains(read, write) }) {
			w.stale = true
		}
	}

	return written || len(writes) > 0
}

// readsLengthOnly reports whether the identifier below stack is the argument of len: no write changes a view's length.
func (w *viewLifetime) readsLengthOnly(stack []ast.Node) bool {
	if len(stack) == 0 {
		return false
	}

	call, isCall := stack[len(stack)-1].(*ast.CallExpr)
	return isCall && w.builtinName(call) == "len"
}

// callWrites reports whether a call may write bytes.
func (w *viewLifetime) callWrites(call *ast.CallExpr) bool {
	if tv, ok := w.v.info.Types[call.Fun]; ok && tv.IsType() {
		return false
	}

	switch w.builtinName(call) {
	case "":
		return true
	case "append", "copy", "clear", "close": // what waits for the close of a channel goes on
		return true
	}

	return false
}

// builtinName answers the name of the builtin a call calls, or "".
func (w *viewLifetime) builtinName(call *ast.CallExpr) string {
	var ident *ast.Ident

	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		ident = fun
	case *ast.SelectorExpr: // unsafe.Slice
		ident = fun.Sel
	default:
		return ""
	}

	if builtin, ok := w.v.info.Uses[ident].(*types.Builtin); ok {
		return builtin.Name()
	}

	return ""
}

// storeWrites reports whether a store to target may write bytes that something else can see. One into a map cannot, and
// one into a local variable, `n = 1`, `p.x = 1` or `a[i] = 1` with p a struct and a an array, only where its address is taken.
func (w *viewLifetime) storeWrites(target ast.Expr) bool {
	switch t := ast.Unparen(target).(type) {
	case *ast.Ident:
		return t.Name != "_" && w.addressTaken(w.v.info.ObjectOf(t))
	case *ast.SelectorExpr:
		if selection := w.v.info.Selections[t]; selection != nil && !selection.Indirect() {
			return w.storeWrites(t.X)
		}
	case *ast.IndexExpr:
		if indexed := w.v.info.TypeOf(t.X); indexed != nil {
			switch indexed.Underlying().(type) {
			case *types.Map:
				return false
			case *types.Array:
				return w.storeWrites(t.X)
			}
		}
	}

	return true
}

// addressTaken reports whether a pointer or a slice may lead to the variable obj: it belongs to no function of the body,
// or the body has `&obj`, `obj[:]` or a call of a method on it.
func (w *viewLifetime) addressTaken(obj types.Object) bool {
	if obj == nil || obj.Parent() == nil {
		return true
	}

	// The package's scope has no position, and a function around the body ends after it. The scope of the body's own
	// function, which has the parameters, ends with it.
	if scope := obj.Parent(); !scope.Pos().IsValid() || scope.End() > w.body.End() {
		return true
	}

	taken := false

	ast.Inspect(w.body, func(n ast.Node) bool {
		var base ast.Expr

		switch n := n.(type) {
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				base = n.X
			}
		case *ast.SliceExpr:
			base = n.X
		case *ast.SelectorExpr:
			if selection := w.v.info.Selections[n]; selection != nil && selection.Kind() == types.MethodVal {
				base = n.X
			}
		}

		taken = taken || base != nil && w.v.info.ObjectOf(variableOf(base)) == obj
		return !taken
	})

	return taken
}

// variableOf answers the variable an expression starts at, `h` of `h.in[2]`, or nil.
func variableOf(expr ast.Expr) *ast.Ident {
	for {
		switch e := ast.Unparen(expr).(type) {
		case *ast.Ident:
			return e
		case *ast.SelectorExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.SliceExpr:
			expr = e.X
		case *ast.StarExpr:
			expr = e.X
		default:
			return nil
		}
	}
}
