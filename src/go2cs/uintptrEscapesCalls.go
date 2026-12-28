// uintptrEscapesCalls.go - Gbtc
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

	"golang.org/x/tools/go/packages"
)

// uintptrEscapesDirective marks a function whose uintptr arguments may be pointers: gc keeps the referent of each
// `uintptr(unsafe.Pointer(p))` written in the argument list alive, and in its place, until the call returns. The syscall
// package's (*Proc).Call and (*LazyProc).Call carry it, and so do those of golang.org/x/sys/windows.
const uintptrEscapesDirective = "//go:uintptrescapes"

// heldPointerDoor opens the calls that keep a pointer alive within one expression.
const heldPointerDoor = "global::go.golib.GoHeldPointer."

// uintptrHolders holds the functions declared with uintptrEscapesDirective, by package. Guarded by packageLock, and
// emptied with the load (resetLoadScopedCaches).
var uintptrHolders = map[*types.Package]map[*types.Func]bool{}

// calleeHoldsUintptrs reports whether callExpr calls, by its name, a function declared with uintptrEscapesDirective.
func (v *Visitor) calleeHoldsUintptrs(callExpr *ast.CallExpr) bool {
	callee := uninstantiated(callExpr.Fun)

	if selector, ok := callee.(*ast.SelectorExpr); ok {
		callee = selector.Sel
	}

	name, ok := callee.(*ast.Ident)

	if !ok {
		return false
	}

	fn, ok := v.info.Uses[name].(*types.Func)

	return ok && fn.Pkg() != nil && currentLoadedPackage != nil && declaredUintptrHolders(fn.Pkg())[fn.Origin()]
}

// uninstantiated is the function that callee names, without the type arguments written after it.
func uninstantiated(callee ast.Expr) ast.Expr {
	callee = ast.Unparen(callee)

	switch instance := callee.(type) {
	case *ast.IndexExpr:
		return ast.Unparen(instance.X)
	case *ast.IndexListExpr:
		return ast.Unparen(instance.X)
	}

	return callee
}

// declaredUintptrHolders finds the functions of pkg declared with uintptrEscapesDirective. gc gives a directive to the
// declaration after it, whether or not a blank line or other comments stand between the two, as in x/sys/windows.
func declaredUintptrHolders(pkg *types.Package) map[*types.Func]bool {
	packageLock.Lock()
	defer packageLock.Unlock()

	if holders, cached := uintptrHolders[pkg]; cached {
		return holders
	}

	holders := map[*types.Func]bool{}
	uintptrHolders[pkg] = holders

	packages.Visit([]*packages.Package{currentLoadedPackage}, nil, func(loaded *packages.Package) {
		if loaded.Types != pkg || loaded.TypesInfo == nil {
			return
		}

		for _, file := range loaded.Syntax {
			for _, declaration := range uintptrEscapesDecls(file) {
				if fn, ok := loaded.TypesInfo.Defs[declaration.Name].(*types.Func); ok {
					holders[fn] = true
				}
			}
		}
	})

	return holders
}

// uintptrEscapesDecls lists the functions of file that uintptrEscapesDirective stands before.
func uintptrEscapesDecls(file *ast.File) []*ast.FuncDecl {
	var directives []token.Pos

	for _, group := range file.Comments {
		for _, comment := range group.List {
			if fields := strings.Fields(comment.Text); len(fields) > 0 && fields[0] == uintptrEscapesDirective {
				directives = append(directives, comment.Pos())
			}
		}
	}

	var marked []*ast.FuncDecl
	previousEnd := file.Name.End()

	for _, decl := range file.Decls {
		if funcDecl, ok := decl.(*ast.FuncDecl); ok && slices.ContainsFunc(directives, func(at token.Pos) bool {
			return previousEnd <= at && at < funcDecl.Type.Func
		}) {
			marked = append(marked, funcDecl)
		}

		previousEnd = decl.End()
	}

	return marked
}

// convUintptrEscapesCall converts a call to a function declared with uintptrEscapesDirective. golib holds a pointer's
// storage in place for as long as the pointer's box lives, and the number passed does not keep the box: each pointer
// argument's box is named, and the statement keeps it alive after the call, as convSyscallFunnelCall does for a system
// call. The thunk of a deferred or spawned call keeps them (heldByThunk). Where no statement comes before the call and
// after it, as in a case label or the initial value of a package variable, the expression keeps them, through golib's
// GoHeldPointer.
func (v *Visitor) convUintptrEscapesCall(callExpr *ast.CallExpr, context LambdaContext) (string, bool) {
	thunk := context.callArgs != nil

	if v.heldPointerCall == callExpr {
		return "", false
	}

	var pointers []ast.Expr
	holdsCall := false

	for _, arg := range callExpr.Args {
		if pointerDerivedArgSource(v.info, arg) != nil {
			pointers = append(pointers, arg)
		}

		holdsCall = holdsCall || operandHoldsCall(v, arg)
	}

	if len(pointers) == 0 || !v.calleeHoldsUintptrs(callExpr) {
		return "", false
	}

	inExpression := !thunk && (v.keepsNothing || v.heldPointerSink() == nil)

	if thunk && v.heldPointerSink() == nil {
		return "", false
	}

	// The box is taken ahead of the statement where nothing runs between the two, and at the argument anywhere else.
	ahead := (thunk || v.syscallFunnelRootCalls[callExpr]) && !holdsCall && sideEffectFree(v.info, uninstantiated(callExpr.Fun))

	savedCall, savedArgs, savedIndent := v.heldPointerCall, v.heldPointerArgs, v.heldPointerIndent
	v.heldPointerCall, v.heldPointerArgs, v.heldPointerIndent = callExpr, map[ast.Expr]bool{}, v.indentLevel
	savedInExpression, savedInThunk, savedTaken := v.heldPointerInExpression, v.heldPointerInThunk, v.heldPointerTaken
	v.heldPointerInExpression, v.heldPointerInThunk, v.heldPointerTaken = inExpression, thunk, nil

	for _, pointer := range pointers {
		v.heldPointerArgs[pointer] = ahead
	}

	savedPending := v.pendingSyscallKeepAlive

	if thunk {
		v.pendingSyscallKeepAlive = nil
	}

	emission := v.convCallExpr(callExpr, context)
	taken := v.heldPointerTaken
	v.heldPointerCall, v.heldPointerArgs, v.heldPointerIndent = savedCall, savedArgs, savedIndent
	v.heldPointerInExpression, v.heldPointerInThunk, v.heldPointerTaken = savedInExpression, savedInThunk, savedTaken

	// A call without a result is a statement, and the one after it can keep what the call's argument declares.
	if signature, ok := v.getType(callExpr.Fun, false).Underlying().(*types.Signature); ok && signature.Results().Len() == 0 {
		v.pendingSyscallKeepAlive = append(v.pendingSyscallKeepAlive, taken...)
	} else {
		for _, name := range taken {
			emission = heldPointerDoor + "Until(" + emission + ", " + name + ")"
		}
	}

	if thunk {
		v.thunkKeepAlive, v.pendingSyscallKeepAlive = v.pendingSyscallKeepAlive, savedPending
	}

	return emission, true
}

// heldPointerSink takes the lines that go before the statement being converted, or is nil where nothing can.
func (v *Visitor) heldPointerSink() *strings.Builder {
	if v.hoistedDecls != nil {
		return v.hoistedDecls
	}

	return v.syscallKeepAliveDeclSink
}

// thunkHoldsPointers reports whether a deferred or spawned call needs a thunk that keeps its pointer arguments alive.
func (v *Visitor) thunkHoldsPointers(callExpr *ast.CallExpr) bool {
	for _, arg := range callExpr.Args {
		if pointerDerivedArgSource(v.info, arg) != nil {
			return v.calleeHoldsUintptrs(callExpr)
		}
	}

	return false
}

// heldByThunk is the body of a deferred or spawned call's thunk: the call, and after it a KeepAlive of each box that
// convUintptrEscapesCall named for it. The thunk captures the box, whose number the statement passed as the argument.
func (v *Visitor) heldByThunk(call string) string {
	if len(v.thunkKeepAlive) == 0 {
		return call
	}

	body := strings.Builder{}
	body.WriteString("{ " + v.thunkBodySentinel() + call + ";")

	for _, name := range dedupeKeepAliveNames(v.thunkKeepAlive) {
		body.WriteString(" " + keepAliveStatement(name))
	}

	v.thunkKeepAlive = nil
	return body.String() + " }"
}

// convHeldPointerArg converts arg, a pointer argument that convUintptrEscapesCall marked, and names its box.
func (v *Visitor) convHeldPointerArg(arg *ast.CallExpr, context LambdaContext) (string, bool) {
	ahead, marked := v.heldPointerArgs[arg]

	if !marked {
		return "", false
	}

	delete(v.heldPointerArgs, arg)
	emission := v.convCallExpr(arg, context)
	box, isCast := strings.CutPrefix(emission, syscallFunnelUintptrCastPrefix)

	if !isCast {
		return emission, true
	}

	declSink := v.heldPointerSink()

	// A value the statement has already taken into a local needs no other name.
	if declSink != nil && !v.heldPointerInExpression && strings.Contains(declSink.String(), "var "+box+" = ") {
		v.pendingSyscallKeepAlive = append(v.pendingSyscallKeepAlive, box)
		return emission, true
	}

	// The declaration below names the pointer's type by the pointer's own text, which must not declare a variable or read
	// one that the statement itself declares.
	typeless := !ahead && (strings.Contains(box, "out var ") || v.shortCircuitPrefix != nil && strings.Contains(box, TempVarMarker))
	name := fmt.Sprintf("ᴋ%d", v.syscallKeepAliveCounter)
	v.syscallKeepAliveCounter++

	if v.heldPointerInExpression || typeless && !v.heldPointerInThunk {
		v.heldPointerTaken = append(v.heldPointerTaken, name)
		return fmt.Sprintf("%s%sTake(%s, out var %s)", syscallFunnelUintptrCastPrefix, heldPointerDoor, box, name), true
	}

	// A loop's condition that takes a pointer takes it on every pass (visitForStmt).
	v.operandHoistCount++

	v.pendingSyscallKeepAlive = append(v.pendingSyscallKeepAlive, name)

	if !strings.HasSuffix(declSink.String(), v.newline) {
		declSink.WriteString(v.newline)
	}

	declSink.WriteString(v.indent(v.heldPointerIndent))

	// A thunk is written before its arguments, and cannot read a name they declare.
	if typeless {
		declSink.WriteString(fmt.Sprintf("object %s = default;%s", name, v.newline))
		return fmt.Sprintf("%s%sTake(%s, out %s)", syscallFunnelUintptrCastPrefix, heldPointerDoor, box, name), true
	}

	if ahead {
		declSink.WriteString(fmt.Sprintf("var %s = %s;%s", name, box, v.newline))
		return syscallFunnelUintptrCastPrefix + name, true
	}

	declSink.WriteString(fmt.Sprintf("var %s = false ? %s : default;%s", name, box, v.newline))
	return fmt.Sprintf("%s(%s = %s)", syscallFunnelUintptrCastPrefix, name, box), true
}
