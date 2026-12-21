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
// A cured call under `defer` or `go` takes the statement's temp-parameter form: its operands fill the eager-argument
// slots, evaluated at the statement as Go evaluates them, and the thunk calls the overload on its parameters
// (slotCallEmission). managedAtomicPointerIdiom's calls take the same form. A cured plain store is a statement like any
// other assignment, so a for loop's post statement carries it without the statement's semicolon.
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

	// `unsafe.Pointer(nil)` is the nil literal, converted.
	if inner != nil {
		if tv, has := v.info.Types[ast.Unparen(inner)]; has && tv.IsNil() {
			return ast.Unparen(inner), true
		}
	}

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
func (v *Visitor) atomicSlotWriteEmission(callExpr *ast.CallExpr, funcName string, context LambdaContext) (string, bool) {
	src, values, _, cured := v.atomicSlotWrite(callExpr)

	if !cured {
		return "", false
	}

	operands := []string{v.slotBox(src)}

	for _, value := range values {
		operands = append(operands, v.slotValueOperand(value))
	}

	return v.slotCallEmission(funcName, callExpr, operands, v.slotWriteElem(src), context), true
}

// slotDeferredCall reports whether call, the call of a `defer` or `go` statement, renders its own operands on a pointer
// slot's box: a cured write, or managedAtomicPointerIdiom's load or store. Its statement takes the temp-parameter
// form, so the operands fill the eager-argument slots (slotCallEmission).
func (v *Visitor) slotDeferredCall(call *ast.CallExpr) bool {
	if _, _, _, ok := v.managedAtomicPointerIdiom(call); ok {
		return true
	}

	_, _, _, cured := v.atomicSlotWrite(call)

	return cured
}

// slotCallEmission renders the sync/atomic call funcName on operands, the slot's box and its values, one per argument
// of callExpr. Under `defer` or `go` (callArgs non-nil) each operand fills its eager-argument slot, evaluated at the
// statement as Go evaluates the arguments, and the call takes the thunk's parameters instead (goDeferEagerTemp); an
// argument the statement inlines as a constant keeps its operand in the call. A nil value has no type to infer a slot
// from, so its slot carries the slot's own pointer type, elem, as `default(ж<T>)`.
func (v *Visitor) slotCallEmission(funcName string, callExpr *ast.CallExpr, operands []string, elem types.Type, context LambdaContext) string {
	if context.callArgs == nil || len(context.callArgs) != len(operands) || len(callExpr.Args) != len(operands) {
		return fmt.Sprintf("%s(%s)", funcName, strings.Join(operands, ", "))
	}

	body := make([]string, len(operands))

	for i, operand := range operands {
		if i < len(context.inlineConstArgs) && context.inlineConstArgs[i] {
			body[i] = operand
			continue
		}

		if tv, has := v.info.Types[ast.Unparen(callExpr.Args[i])]; has && tv.IsNil() && elem != nil {
			operand = fmt.Sprintf("default(%s)", v.getCSharpTypeName(elem))
		} else if inner := v.unwrapUnsafePointerConversion(callExpr.Args[i]); inner != nil && elem != nil {
			if tv, has := v.info.Types[ast.Unparen(inner)]; has && tv.IsNil() {
				operand = fmt.Sprintf("default(%s)", v.getCSharpTypeName(elem))
			}
		}

		context.callArgs[i] = operand
		body[i] = goDeferEagerTemp(context.inlineConstArgs, i)
	}

	if !context.renderParams {
		return funcName
	}

	return fmt.Sprintf("%s(%s)", funcName, strings.Join(body, ", "))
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

// unsafeSlotPlainStore renders a cured plain store as a store into the slot's box, `p.ValueSlot = v`: Go's `*p = v`
// with a pointer result, as convStarExpr writes it. A heap box's Value peeks at the value it holds and panics when that
// is nil, the slot's ordinary state before the first store. The caller adds the statement's semicolon, which a for
// loop's post statement does not take.
func (v *Visitor) unsafeSlotPlainStore(lhs ast.Expr, rhs ast.Expr) (string, bool) {
	src, value, _, cured := v.plainSlotStore(lhs, rhs)

	if !cured {
		return "", false
	}

	return fmt.Sprintf("%s.%s = %s", v.slotBox(src), v.pointerWrapperMember(v.info.TypeOf(src), "ValueSlot"), v.slotValueOperand(value)), true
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

					if isWrite && !cured {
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
