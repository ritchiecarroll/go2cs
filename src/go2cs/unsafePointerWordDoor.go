// unsafePointerWordDoor.go - Gbtc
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
	"path/filepath"
	"strconv"
)

// THE unsafe.Pointer WORD DOOR (W1 and W2; docs/phase4/DESIGN-cgo-phase3-marshaling.md 18.3 to 18.7, cure S-B1).
//
// `*p` and `*p = v`, where p's static type is *unsafe.Pointer, are emitted as calls:
//
//	*p        @unsafe.Pointer.LoadWord(p)
//	*p = v    @unsafe.Pointer.StoreWord(p, v);
//
// golib's unsafe.Pointer is a CLR class, and `p.Value` is a `ref` to a Pointer slot. Over a box that holds a CLR Pointer
// slot (a variable, a field or an element typed unsafe.Pointer) that is the value. Over a NATIVE box, the reinterpret
// `(*unsafe.Pointer)(unsafe.Pointer(&w))` of a Go word or a word of C memory, the slot is a WORD, and converting between
// a word and a CLR object cannot sit behind a `ref`: a write through the ref has no way to tell the box what to publish.
// So the load and the store are calls, and the calls decide by the box (unsafe.Pointer.LoadWord / StoreWord).
//
// SCOPE: exactly the dereference of an expression whose type is *unsafe.Pointer. A named pointer type, a pointer to a
// named type whose underlying type is unsafe.Pointer, and every other pointee keep their emission. A tuple assignment
// target (`*p, x = a, b`) keeps `.Value`: the door is a statement, and a tuple element is not one.
//
// A PROVABLY MANAGED SLOT keeps its emission too (unsafePointerWordSlotIsManaged): a slot the converter itself allocated
// in managed memory, which no native box can be. Over it the doors would take their `.Value` arm anyway, so the call
// buys no behavior and costs the Go-like shape. Two shapes, and only these:
//
//	(a) the reinterpret CARRYING arm, `(*unsafe.Pointer)(unsafe.Pointer(p))` of a Go pointer p whose pointee is not
//	    unsafe.Pointer (and its deref at more than one level), which reinterpretManagedEmission renders as a fresh
//	    `Ꮡ(<rvalue>)` box: `new Pointer(..)`, `OfFunc(f)`, `FromPinnedBox(..)`;
//	(b) `&x`, through the identity round trip `(*unsafe.Pointer)(unsafe.Pointer(&x))`, where x is a LOCAL variable or a
//	    PARAMETER: its box is the converter's `heap(..)`.
//
// A package variable, a field, an element, a call result, a *unsafe.Pointer variable or parameter and every pointer
// derived from a number stay on the doors. A mistake in this predicate fails LOUD: W4 refuses a `.Value` over a native
// box by name, so a slot wrongly called managed is a refusal and never a silent wrong read.
//
// A STORE through shape (a) would write into the fresh box, which nothing else reads, so the write would be lost
// (reinterpretManagedEmission's own comment names it; the (ff) LOST WRITE finding of 2026-11-20, 9cec06ef4c). It is
// rendered against *p itself by unsafePointerCarriedWordStore below, or refused by name where *p has no managed form. A
// func word (runtime's debugcall.cs dispatchF and the per-OS cgocall.cs cb) takes the func-word route first.

// isUnsafePointerPointerType reports whether t is exactly *unsafe.Pointer.
func isUnsafePointerPointerType(t types.Type) bool {
	if t == nil {
		return false
	}

	pointer, isPointer := types.Unalias(t).(*types.Pointer)

	if !isPointer {
		return false
	}

	basic, isBasic := types.Unalias(pointer.Elem()).(*types.Basic)
	return isBasic && basic.Kind() == types.UnsafePointer
}

// unsafePointerWordOperand answers the operand of `*x` when x is a *unsafe.Pointer, and false otherwise.
func (v *Visitor) unsafePointerWordOperand(expr ast.Expr) (ast.Expr, bool) {
	star, isStar := ast.Unparen(expr).(*ast.StarExpr)

	if !isStar {
		return nil, false
	}

	// A TYPE `*unsafe.Pointer` (a conversion's target) is not a dereference.
	if tv, isType := v.info.Types[star.X]; isType && tv.IsType() {
		return nil, false
	}

	if !isUnsafePointerPointerType(v.info.TypeOf(star.X)) {
		return nil, false
	}

	// A REF-LOWERED parameter (refLoweringEmissionOperations.go) is a C# `ref` to a CLR Pointer slot: every caller passes
	// the address of an unsafe.Pointer variable, so it names a slot and never a word, and it has no box to hand a door.
	if ident, isIdent := ast.Unparen(star.X).(*ast.Ident); isIdent && v.paramIsRefLoweredObj(v.info.ObjectOf(ident)) {
		return nil, false
	}

	if v.unsafePointerWordSlotIsManaged(star.X) {
		return nil, false
	}

	return star.X, true
}

// unsafePointerWordSlotIsManaged reports whether a *unsafe.Pointer operand provably names a slot the converter allocated
// in managed memory: shapes (a) and (b) of the door's header comment.
func (v *Visitor) unsafePointerWordSlotIsManaged(operand ast.Expr) bool {
	return v.unsafePointerManagedSlotShape(operand) != 0
}

// unsafePointerShapeBStoreAccessor answers the accessor of a STORE `*p = v` through shape (b), `&x` of a local or a
// parameter: `.ValueSlot`, the converter's own convention for writing a held reference (`pp.ValueSlot = Ꮡx`). `.Value`
// would read the held value first and panic on a nil unsafe.Pointer, where Go stores (design decision on the review of
// cure S-B1, 2026-11-20; d02c2dda3b). Loads through (b) already read the slot (`~Ꮡx`), and shape (a)'s store is rendered by
// unsafePointerCarriedWordStore before this is asked. Every other operand keeps accessor.
func (v *Visitor) unsafePointerShapeBStoreAccessor(operand ast.Expr, accessor string) string {
	if isUnsafePointerPointerType(v.info.TypeOf(operand)) && v.unsafePointerManagedSlotShape(operand) == 'b' {
		return ".ValueSlot"
	}

	return accessor
}

// unsafePointerManagedSlotShape answers which provably managed shape a *unsafe.Pointer operand names, 'a' or 'b' of the
// door's header comment, and 0 for every other operand.
func (v *Visitor) unsafePointerManagedSlotShape(operand ast.Expr) byte {
	expr := ast.Unparen(operand)
	stripped := false

	// (a) at any level: the deref of a carrying conversion's fresh box is itself a fresh box.
	for {
		star, isStar := expr.(*ast.StarExpr)

		if !isStar {
			break
		}

		expr = ast.Unparen(star.X)
		stripped = true
	}

	call, isCall := expr.(*ast.CallExpr)

	if isCall && len(call.Args) == 1 {
		// The carrying arm's own test, asked of the function that makes it (never re-derived here), so the two cannot
		// drift: a source it declines is rendered by another route, which is not a fresh box.
		if _, isWordTarget := unsafePointerTargetLevels(v.info.TypeOf(call)); isWordTarget {
			if src, _, _ := v.pointerReinterpretManagedSource(call, call.Args[0]); src != nil {
				return 'a'
			}
		}

		// (b)'s identity round trip: (*unsafe.Pointer)(unsafe.Pointer(x)), x itself a *unsafe.Pointer.
		if inner, isRoundTrip := v.unsafePointerIdentityRoundTrip(call); isRoundTrip {
			expr = ast.Unparen(inner)
		}
	}

	// (b) &x, x a local variable or a parameter, and only as the operand itself: a stripped star means the slot is read
	// out of x (`**&x`, x a local *unsafe.Pointer), and what x holds may be a native box.
	unary, isAddr := expr.(*ast.UnaryExpr)

	if stripped || !isAddr || unary.Op != token.AND {
		return 0
	}

	ident, isIdent := ast.Unparen(unary.X).(*ast.Ident)

	if !isIdent {
		return 0
	}

	variable, isVar := v.info.ObjectOf(ident).(*types.Var)

	if isVar && !variable.IsField() && variable.Pkg() != nil && variable.Parent() != nil && variable.Parent() != variable.Pkg().Scope() {
		return 'b'
	}

	return 0
}

// unsafePointerIdentityRoundTrip answers x for the conversion `(*unsafe.Pointer)(unsafe.Pointer(x))` where x is itself a
// *unsafe.Pointer, and false for every other call.
func (v *Visitor) unsafePointerIdentityRoundTrip(call *ast.CallExpr) (ast.Expr, bool) {
	if tv, isType := v.info.Types[call.Fun]; !isType || !tv.IsType() || !isUnsafePointerPointerType(v.info.TypeOf(call)) {
		return nil, false
	}

	inner, isCall := ast.Unparen(call.Args[0]).(*ast.CallExpr)

	if !isCall || len(inner.Args) != 1 {
		return nil, false
	}

	if tv, isType := v.info.Types[inner.Fun]; !isType || !tv.IsType() {
		return nil, false
	}

	if basic, isBasic := types.Unalias(v.info.TypeOf(inner)).(*types.Basic); !isBasic || basic.Kind() != types.UnsafePointer {
		return nil, false
	}

	if !isUnsafePointerPointerType(v.info.TypeOf(inner.Args[0])) {
		return nil, false
	}

	return inner.Args[0], true
}

// unsafePointerWordBox renders the BOX a *unsafe.Pointer operand names: never a parameter's deref alias.
func (v *Visitor) unsafePointerWordBox(operand ast.Expr) string {
	if ident, isIdent := ast.Unparen(operand).(*ast.Ident); isIdent && v.isDerefdPointerParamIdent(ident) {
		return AddressPrefix + v.getIdentName(ident)
	}

	return v.convExpr(operand, nil)
}

// unsafePointerWordLoad renders W1 for `*x`, x a *unsafe.Pointer, reporting false for every other expression.
func (v *Visitor) unsafePointerWordLoad(starExpr *ast.StarExpr, context StarExprContext) (string, bool) {
	if context.inLhsAssign {
		return "", false
	}

	operand, isWord := v.unsafePointerWordOperand(starExpr)

	if !isWord {
		return "", false
	}

	return fmt.Sprintf("@unsafe.Pointer.LoadWord(%s)", v.unsafePointerWordBox(operand)), true
}

// unsafePointerWordStore renders W2 for the single assignment `*x = v`, x a *unsafe.Pointer, as a statement.
func (v *Visitor) unsafePointerWordStore(assign *ast.AssignStmt) (string, bool) {
	// A func-word store (funcWordOperations.go) keeps its own door.
	if assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 || packageFuncWords[assign] != nil {
		return "", false
	}

	if store, isCarried := v.unsafePointerCarriedWordStore(assign); isCarried {
		return store, true
	}

	operand, isWord := v.unsafePointerWordOperand(assign.Lhs[0])

	if !isWord {
		return "", false
	}

	return fmt.Sprintf("@unsafe.Pointer.StoreWord(%s, %s);", v.unsafePointerWordBox(operand), v.convExpr(assign.Rhs[0], nil)), true
}

// unsafePointerCarriedWordStore renders the STORE through shape (a) at one level, `*(*unsafe.Pointer)(unsafe.Pointer(p))
// = w`, which reinterpretManagedEmission's carrying arm would render into a fresh box that nothing reads (the lost write
// the header comment names). Go writes w as the word stored at *p, so the store is emitted against *p itself, the
// inverse of the word the carrying arm reads there:
//
//	*p a pointer *E      *p = q                          (w is unsafe.Pointer(q), q a *E: the pointer itself)
//	                     *p = nil
//	                     *p = @unsafe.Pointer.To<E>(w)   (any other word: the box it retains, FromPinnedBox's inverse)
//	*p a uintptr         *p = (uintptr)w
//	*p a map or chan     *p = default                    (w is nil)
//	                     *p = m2                         (w is the word read out of m2, a variable of *p's own type)
//
// A func source is the func-word door's (w4) and never reaches here. A word the managed model cannot write back (a
// string's or a slice's data pointer, any other word into a map or a channel, plain storage, a named pointer type, a
// store below the first level) is refused by name: before, its write was lost without a word.
func (v *Visitor) unsafePointerCarriedWordStore(assign *ast.AssignStmt) (string, bool) {
	star, isStar := ast.Unparen(assign.Lhs[0]).(*ast.StarExpr)

	if !isStar || !isUnsafePointerPointerType(v.info.TypeOf(star.X)) || v.unsafePointerManagedSlotShape(star.X) != 'a' {
		return "", false
	}

	call, isCall := ast.Unparen(star.X).(*ast.CallExpr)
	var src ast.Expr

	if isCall && len(call.Args) == 1 {
		src, _, _ = v.pointerReinterpretManagedSource(call, call.Args[0])

		// The carrying arm's own exclusion: a pointer to a DEFINED type over unsafe.Pointer is not carried but aliased
		// (Reinterpret), so a store through it already reaches the variable and keeps its emission.
		if src != nil && pointeeIsDefinedUnsafePointer(v.info.TypeOf(src)) {
			return "", false
		}
	}

	var srcPtr *types.Pointer

	if src != nil {
		srcPtr, _ = types.Unalias(v.info.TypeOf(src)).(*types.Pointer)
	}

	value := ast.Unparen(assign.Rhs[0])
	isNil := false

	if ident, isIdent := value.(*ast.Ident); isIdent {
		_, isNil = v.info.ObjectOf(ident).(*types.Nil)
	}

	if srcPtr != nil {
		// The slot *p: x itself for the literal `&x`, else the box p names, dereferenced.
		slot := func() string {
			if unary, isAddr := ast.Unparen(src).(*ast.UnaryExpr); isAddr && unary.Op == token.AND {
				return v.convExpr(unary.X, nil)
			}

			identContext := DefaultIdentContext()
			identContext.isPointer = true

			// convStarExpr's accessor for `*p`: a held pointer is written through ValueSlot, since Value refuses a
			// variable that holds nil, which is the ordinary start of one this store fills.
			member := "Value"

			if isInherentlyHeapAllocatedType(srcPtr.Elem()) {
				member = "ValueSlot"
			}

			return v.parenthesizeConversionBase(src, v.convExpr(src, []ExprContext{identContext})) + "." + v.pointerWrapperMember(srcPtr, member)
		}

		switch slotType := types.Unalias(srcPtr.Elem()).(type) {
		case *types.Pointer:
			// The managed atomic idiom's own rule for the word stored into a pointer variable: `unsafe.Pointer(p)` of a
			// p typed like the variable is p itself, nil is nil, any other word is the box it retains.
			return fmt.Sprintf("%s = %s;", slot(), v.managedAtomicPointerValue(value, slotType)), true
		case *types.Basic:
			if slotType.Kind() == types.Uintptr {
				if isNil {
					return fmt.Sprintf("%s = 0;", slot()), true
				}

				return fmt.Sprintf("%s = (uintptr)%s;", slot(), v.convExpr(value, nil)), true
			}
		}

		// A map or a channel variable is one word, the reference itself: nil clears it, and the word read out of another
		// variable of the identical type, `*(*unsafe.Pointer)(unsafe.Pointer(&m2))`, is that variable's value.
		switch srcPtr.Elem().Underlying().(type) {
		case *types.Map, *types.Chan:
			if isNil {
				return fmt.Sprintf("%s = default;", slot()), true
			}

			if variable := v.unsafePointerWordReadOf(value, srcPtr.Elem()); variable != nil {
				return fmt.Sprintf("%s = %s;", slot(), v.convExpr(variable, nil)), true
			}
		}
	}

	// A source this arm cannot name is a store below the first level, `**(**unsafe.Pointer)(unsafe.Pointer(&f)) = w`.
	kind := "a word below the first level of the conversion"

	if srcPtr != nil {
		kind = srcPtr.Elem().String()
	}

	position := v.fset.Position(assign.Pos())
	message := fmt.Sprintf("go2cs: a store of a pointer word through (*unsafe.Pointer)(unsafe.Pointer(p)) into %s has no managed equivalent (%s:%d)",
		kind, filepath.Base(position.Filename), position.Line)
	v.showWarning("%s", message)

	return fmt.Sprintf("throw %s(%s);", v.golibCall("panic"), strconv.Quote(message)), true
}

// unsafePointerWordReadOf answers the variable whose word `value` reads when value is `*(*unsafe.Pointer)(unsafe.Pointer(q))`
// with q a pointer to a variable of exactly the type want: the expression `*q` (or x itself for `&x`). Otherwise nil.
func (v *Visitor) unsafePointerWordReadOf(value ast.Expr, want types.Type) ast.Expr {
	star, isStar := ast.Unparen(value).(*ast.StarExpr)

	if !isStar || !isUnsafePointerPointerType(v.info.TypeOf(star.X)) {
		return nil
	}

	outer, isCall := ast.Unparen(star.X).(*ast.CallExpr)

	if !isCall || len(outer.Args) != 1 {
		return nil
	}

	inner, isCall := ast.Unparen(outer.Args[0]).(*ast.CallExpr)

	if !isCall || len(inner.Args) != 1 || !isUnsafePointer(v.info.TypeOf(inner)) {
		return nil
	}

	q := ast.Unparen(inner.Args[0])
	qPtr, isPtr := types.Unalias(v.info.TypeOf(q)).(*types.Pointer)

	if !isPtr || !types.Identical(qPtr.Elem(), want) {
		return nil
	}

	if unary, isAddr := q.(*ast.UnaryExpr); isAddr && unary.Op == token.AND {
		return unary.X
	}

	return &ast.StarExpr{Star: q.Pos(), X: q}
}
