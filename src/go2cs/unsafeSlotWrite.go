// unsafeSlotWrite.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A WRITE through `(*unsafe.Pointer)(unsafe.Pointer(p))`, where p is the address of a typed pointer: a plain store
// `*(*unsafe.Pointer)(unsafe.Pointer(p)) = v`, atomic.StorePointer, atomic.SwapPointer or atomic.CompareAndSwapPointer.
//
// reinterpretManagedEmission renders that conversion in its CARRYING form: a fresh `Ꮡ(…)` box over the word p's
// pointee holds, which serves a read (atomic.LoadPointer, `*` on the right-hand side) exactly. A write lands in that
// fresh box and nowhere else, so it was lost; CompareAndSwapPointer reported true and the slot kept its value.
// protobuf writes this way through a **T parameter: internal/protolazy's atomicStoreIndex (the lazy decoding index)
// and internal/impl's atomicStoreShadowPresence.
//
// The cure writes the slot itself. A pointer slot `*T` is a ж<T> held in p's box (ж<ж<T>>), and golib's sync/atomic
// has managed-referent overloads on that box (doc_impl.cs: LoadPointer, StorePointer, SwapPointer and
// CompareAndSwapPointer over ж<ж<T>>). So:
//   - an atomic write renders on p's box: `atomic.SwapPointer(p, v)`;
//   - a plain store renders as a store into p's box: `p.ValueSlot = v;`, the member convStarExpr reads `*p` through
//     when the result is a pointer, since the slot may hold nil before the store.
//
// The value must be one the overloads take as a ж<T>: the nil literal, or `unsafe.Pointer(e)` with e a *T of the
// slot's own type. Every other write through the carrying form is refused by name (GO2CS2027) before any file is
// written: another slot kind (a struct, a uintptr, a named pointer type), another value shape, a plain store in a
// tuple or operator assignment. The refusal and the emitter read one predicate, foldedSlotSource, and one route each.
//
// A READ keeps its emission: LoadPointer through `&x.field` keeps managedAtomicPointerIdiom's overload, and through
// any other spelling keeps the carrying form, which reads the word Go reads. A write through the conversion held in a
// variable first, or handed to a function, is outside this gate (docs/KnownIssues.md#unsafe-pointer-slot-write).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/packages"
)

// foldedSlotSource returns p when expr is `(*unsafe.Pointer)(unsafe.Pointer(p))` and reinterpretManagedEmission renders
// it in its ONE-level carrying form, a box over a copy of the word p's pointee holds; nil otherwise. It is the arm's
// own condition: the conversion's source is a Go pointer whose pointee is not unsafe.Pointer itself (which aliases),
// and not a defined type over unsafe.Pointer (which the arm leaves to Reinterpret).
func (v *Visitor) foldedSlotSource(expr ast.Expr) ast.Expr {
	call, isCall := ast.Unparen(expr).(*ast.CallExpr)

	if !isCall || len(call.Args) != 1 {
		return nil
	}

	src, srcPtr, targetPtr := v.pointerConversionSource(call, call.Args[0])

	if src == nil || types.Identical(srcPtr.Elem(), targetPtr.Elem()) {
		return nil
	}

	if levels, ok := unsafePointerTargetLevels(targetPtr); !ok || levels != 1 {
		return nil
	}

	if pointeeIsDefinedUnsafePointer(srcPtr) {
		return nil
	}

	return src
}

// slotWriteElem returns the *T a folded source p (a **T) holds, when the cure can write it: an unnamed pointer, which
// the converted code holds as a ж<T>. nil otherwise.
func (v *Visitor) slotWriteElem(src ast.Expr) *types.Pointer {
	srcPtr, isPtr := types.Unalias(v.info.TypeOf(src)).(*types.Pointer)

	if !isPtr {
		return nil
	}

	elem, isElemPtr := types.Unalias(srcPtr.Elem()).(*types.Pointer)

	if !isElemPtr {
		return nil
	}

	return elem
}

// slotWriteValue returns the operand the cure renders for value, an unsafe.Pointer written into a slot that holds an
// elem: the nil literal itself, or e for `unsafe.Pointer(e)` with e of type elem. ok is false for any other shape.
func (v *Visitor) slotWriteValue(value ast.Expr, elem *types.Pointer) (ast.Expr, bool) {
	if tv, has := v.info.Types[ast.Unparen(value)]; has && tv.IsNil() {
		return ast.Unparen(value), true
	}

	inner := v.unwrapUnsafePointerConversion(value)

	if inner == nil || !types.Identical(v.info.TypeOf(inner), elem) {
		return nil, false
	}

	return inner, true
}

// syncAtomicPointerFunc returns the name of the sync/atomic function callExpr calls, when it is one of the four
// unsafe.Pointer functions; "" otherwise. A dot import's bare name is matched too.
func (v *Visitor) syncAtomicPointerFunc(callExpr *ast.CallExpr) string {
	var ident *ast.Ident

	switch fun := ast.Unparen(callExpr.Fun).(type) {
	case *ast.SelectorExpr:
		ident = fun.Sel
	case *ast.Ident:
		ident = fun
	default:
		return ""
	}

	fn, isFn := v.info.ObjectOf(ident).(*types.Func)

	if !isFn || fn.Pkg() == nil || fn.Pkg().Path() != "sync/atomic" {
		return ""
	}

	switch fn.Name() {
	case "LoadPointer", "StorePointer", "SwapPointer", "CompareAndSwapPointer":
		return fn.Name()
	}

	return ""
}

// atomicSlotWrite reports whether callExpr is an atomic WRITE through a folded slot (isWrite), and, when the cure
// takes it, the slot's source p and the values to render after p's box (cured). Arity follows Go's signatures:
// StorePointer and SwapPointer take one value, CompareAndSwapPointer two.
func (v *Visitor) atomicSlotWrite(callExpr *ast.CallExpr) (src ast.Expr, values []ast.Expr, isWrite bool, cured bool) {
	switch name := v.syncAtomicPointerFunc(callExpr); name {
	case "StorePointer", "SwapPointer":
		if len(callExpr.Args) != 2 {
			return nil, nil, false, false
		}
	case "CompareAndSwapPointer":
		if len(callExpr.Args) != 3 {
			return nil, nil, false, false
		}
	default:
		return nil, nil, false, false
	}

	src = v.foldedSlotSource(callExpr.Args[0])

	if src == nil {
		return nil, nil, false, false
	}

	elem := v.slotWriteElem(src)

	if elem == nil {
		return src, nil, true, false
	}

	for _, arg := range callExpr.Args[1:] {
		value, ok := v.slotWriteValue(arg, elem)

		if !ok {
			return src, nil, true, false
		}

		values = append(values, value)
	}

	return src, values, true, true
}

// slotBox renders the box of a folded source p: the ж<ж<T>> the slot lives in. It is the carrying arm's own rendering
// of the source (reinterpretManagedEmission's boxExpr), so a pointer parameter renders as its box.
func (v *Visitor) slotBox(src ast.Expr) string {
	identContext := DefaultIdentContext()
	identContext.isPointer = true

	return v.parenthesizeConversionBase(src, v.convExpr(src, []ExprContext{identContext}))
}

// slotValueOperand renders a value slotWriteValue returned, as managedAtomicPointerIdiom renders a stored pointer: a
// pointer parameter or direct-box receiver in pointer context, its box, which is what binds the ж<T> overloads.
func (v *Visitor) slotValueOperand(value ast.Expr) string {
	if unparened := ast.Unparen(value); v.exprHasReceiverBoxInScope(unparened) {
		identContext := DefaultIdentContext()
		identContext.isPointer = true

		return v.convExpr(unparened, []ExprContext{identContext})
	}

	return v.convExpr(value, nil)
}

// atomicSlotWriteEmission renders a cured atomic write on the slot's box, funcName being the call's rendered name.
func (v *Visitor) atomicSlotWriteEmission(callExpr *ast.CallExpr, funcName string) (string, bool) {
	src, values, _, cured := v.atomicSlotWrite(callExpr)

	if !cured {
		return "", false
	}

	operands := []string{v.slotBox(src)}

	for _, value := range values {
		operands = append(operands, v.slotValueOperand(value))
	}

	return fmt.Sprintf("%s(%s)", funcName, strings.Join(operands, ", ")), true
}

// plainSlotStore reports whether lhs is `*(*unsafe.Pointer)(unsafe.Pointer(p))` over a folded slot (isWrite), and,
// when the cure takes the store of rhs, the slot's source p and the value to store (cured).
func (v *Visitor) plainSlotStore(lhs ast.Expr, rhs ast.Expr) (src ast.Expr, value ast.Expr, isWrite bool, cured bool) {
	star, isStar := ast.Unparen(lhs).(*ast.StarExpr)

	if !isStar {
		return nil, nil, false, false
	}

	src = v.foldedSlotSource(star.X)

	if src == nil {
		return nil, nil, false, false
	}

	elem := v.slotWriteElem(src)

	if elem == nil || rhs == nil {
		return src, nil, true, false
	}

	value, ok := v.slotWriteValue(rhs, elem)

	if !ok {
		return src, nil, true, false
	}

	return src, value, true, true
}

// unsafeSlotPlainStore renders a cured plain store as a store into the slot's box, `p.ValueSlot = v;`: Go's `*p = v`
// with a pointer result, as convStarExpr writes it. A heap box's Value peeks at the value it holds and panics when that
// is nil, the slot's ordinary state before the first store.
func (v *Visitor) unsafeSlotPlainStore(lhs ast.Expr, rhs ast.Expr) (string, bool) {
	src, value, _, cured := v.plainSlotStore(lhs, rhs)

	if !cured {
		return "", false
	}

	return fmt.Sprintf("%s.%s = %s;", v.slotBox(src), v.pointerWrapperMember(v.info.TypeOf(src), "ValueSlot"), v.slotValueOperand(value)), true
}

// unsafeSlotWriteSite is one refused write.
type unsafeSlotWriteSite struct {
	position token.Position
	text     string
}

// unsafeSlotWriteRefusal is the error refuseUnsafeSlotWrites returns: one canonical diagnostic per site.
type unsafeSlotWriteRefusal struct {
	pkgPath string
	sites   []unsafeSlotWriteSite
}

func (refusal *unsafeSlotWriteRefusal) Error() string {
	return fmt.Sprintf("package %s writes through (*unsafe.Pointer)(unsafe.Pointer(p)) over a slot go2cs cannot write that way (%d site(s)); see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticUnsafeSlotWriteRefused)
}

// report prints each refused write as a canonical diagnostic.
func (refusal *unsafeSlotWriteRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticUnsafeSlotWriteRefused, site.text)
	}
}

// refuseUnsafeSlotWrites finds every write through a folded slot the cure does not take: an atomic write
// atomicSlotWrite does not cure (and managedAtomicPointerIdiom does not take), and a store into
// `*(*unsafe.Pointer)(unsafe.Pointer(p))` that is not a single plain assignment plainSlotStore cures, nor a func
// variable's store funcWordOperations writes (w4). nil when none.
func refuseUnsafeSlotWrites(pkg *packages.Package) *unsafeSlotWriteRefusal {
	if pkg.Types == nil || pkg.TypesInfo == nil {
		return nil
	}

	v := newGenericRouteVisitor(pkg)
	refusal := &unsafeSlotWriteRefusal{pkgPath: pkg.PkgPath}

	refuse := func(at ast.Expr, src ast.Expr, what string) {
		refusal.sites = append(refusal.sites, unsafeSlotWriteSite{
			position: pkg.Fset.Position(at.Pos()),
			text: fmt.Sprintf("%s through (*unsafe.Pointer)(unsafe.Pointer(%s)) is not converted: the converted conversion is a "+
				"box over a copy of the word %s points at, so the write would be lost. go2cs writes such a slot only when it holds "+
				"an unnamed pointer *T and the value is nil or unsafe.Pointer(e) with e a *T, in a single assignment or an atomic "+
				"StorePointer, SwapPointer or CompareAndSwapPointer; write the slot through its own type instead "+
				"(docs/KnownIssues.md#unsafe-pointer-slot-write)",
				what, types.ExprString(src), types.ExprString(src)),
		})
	}

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.CallExpr:
				src, _, isWrite, cured := v.atomicSlotWrite(n)

				if !isWrite || cured {
					return true
				}

				// StorePointer through `&x.field` keeps its own overload, which takes any `unsafe.Pointer(e)` value.
				if _, _, _, legacy := v.managedAtomicPointerIdiom(n); legacy {
					return true
				}

				refuse(n.Args[0], src, "atomic."+v.syncAtomicPointerFunc(n))

			case *ast.AssignStmt:
				// A func variable's slot is written by its own route, funcWordOperations' w4, which stores the word's func.
				if recognizeFuncWordStore(n, pkg.TypesInfo) != nil {
					return true
				}

				for i, lhs := range n.Lhs {
					var rhs ast.Expr

					if n.Tok == token.ASSIGN && len(n.Lhs) == 1 && len(n.Rhs) == 1 {
						rhs = n.Rhs[i]
					}

					src, _, isWrite, cured := v.plainSlotStore(lhs, rhs)

					if isWrite && !cured && !v.carriedWordStoreTakes(src, rhs) {
						refuse(lhs, src, "a store")
					}
				}
			}

			return true
		})
	}

	if len(refusal.sites) == 0 {
		return nil
	}

	return refusal
}

// carriedWordStoreTakes reports whether unsafePointerCarriedWordStore (unsafePointerWordDoor.go) writes the store of rhs
// into the slot src names: any word into an unnamed pointer or a uintptr variable, and nil or the word read out of a
// variable of the identical type into a map or a channel.
func (v *Visitor) carriedWordStoreTakes(src ast.Expr, rhs ast.Expr) bool {
	srcPtr, isPtr := types.Unalias(v.info.TypeOf(src)).(*types.Pointer)

	if !isPtr || rhs == nil {
		return false
	}

	switch slotType := types.Unalias(srcPtr.Elem()).(type) {
	case *types.Pointer:
		return true
	case *types.Basic:
		return slotType.Kind() == types.Uintptr
	}

	switch srcPtr.Elem().Underlying().(type) {
	case *types.Map, *types.Chan:
		return v.info.Types[ast.Unparen(rhs)].IsNil() || v.unsafePointerWordReadOf(rhs, srcPtr.Elem()) != nil
	}

	return false
}
