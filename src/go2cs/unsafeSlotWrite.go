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
// The cure writes the slot itself, in the slot's own type, the inverse of the word the carrying form reads there. One
// table answers what is written, for the emitter and for the refusal:
//
//	slot *p          value                                 plain store                      atomic write
//	*T (unnamed)     nil, unsafe.Pointer(nil)              x = nil                          atomic.X(Ꮡx, nil)
//	                 unsafe.Pointer(e), e a *T             x = e                            atomic.X(Ꮡx, e)
//	                 any other unsafe.Pointer w            x = @unsafe.Pointer.To<T>(w)     atomic.X(Ꮡx, To<T>(w))
//	uintptr          nil / any w                           x = 0 / x = (uintptr)w           through the variable
//	map, chan        nil                                   x = default                      through the variable
//	                 the word read out of m, a variable    x = m                            through the variable
//	                 of the slot's own type
//	any other word, or any other slot of one word          through the variable             through the variable
//	anything else                                          refused                          refused
//
// x is the variable itself for `&x`; any other p is written through its box, `p.ValueSlot = e`, the member convStarExpr
// reads `*p` through when the result is a pointer, since the slot may hold nil before the store. A pointer slot `*T` is
// a ж<T> held in p's box (ж<ж<T>>), and golib's sync/atomic has managed-referent overloads on that box (doc_impl.cs:
// LoadPointer, StorePointer, SwapPointer and CompareAndSwapPointer over ж<ж<T>>). To<T> is the box a Pointer retains,
// the inverse of FromPinnedBox.
//
// THROUGH THE VARIABLE: every other use of the conversion, one kept in a variable, handed to a function, compared, or
// written in a tuple, is the emission of `(*unsafe.Pointer)(up)` for an unsafe.Pointer up, `@unsafe.Pointer.To<…>(…)`,
// which golib answers with a pointer to the variable. A load, a store and the atomic functions reach the variable through
// it (unsafe.cs, PointerVariableView), and golib refuses by name what it cannot store.
//
// A write into a slot that is not one word is refused by name (GO2CS2027) before any file is written: a small integer, a
// string, a slice, an interface, a struct or an array that begins with one of them, a named pointer type, which is a C#
// struct over the box, and a store into a conversion to more than one level that no variable holds. The refusal and the emitter read one predicate,
// foldedSlotSource, and one route each.
//
// A cured call under `defer` or `go` takes the statement's temp-parameter form: its operands fill the eager-argument
// slots, evaluated at the statement as Go evaluates them, and the thunk calls the overload on its parameters
// (slotCallEmission). managedAtomicPointerLoad's call takes the same form. A cured plain store is a statement like any
// other assignment, so a for loop's post statement carries it without the statement's semicolon.
//
// A READ where the conversion stands keeps its emission: LoadPointer through `&x` keeps managedAtomicPointerLoad's
// overload, and through any other spelling keeps the carrying form, which reads the word Go reads.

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

// slotConversionIsReadInPlace reports whether the word of conversion, `(*unsafe.Pointer)(unsafe.Pointer(p))`, is read
// where the conversion stands: under `*`, or as the operand of atomic.LoadPointer. Every other use keeps the pointer or
// writes through it. The word of a struct or an array is its first field's or element's, which golib finds, so that
// conversion names the variable at every use.
func (v *Visitor) slotConversionIsReadInPlace(conversion *ast.CallExpr) bool {
	if _, slot, _ := v.pointerConversionSource(conversion, conversion.Args[0]); slot != nil {
		switch slot.Elem().Underlying().(type) {
		case *types.Struct, *types.Array:
			return false
		}
	}

	parents := v.currentFuncParents()
	child, parent := ast.Node(conversion), parents[conversion]

	for {
		if _, isParen := parent.(*ast.ParenExpr); !isParen {
			break
		}

		child, parent = parent, parents[parent]
	}

	switch user := parent.(type) {
	case *ast.StarExpr:
		// `&*c` is c.
		up := parents[user]

		for {
			if _, isParen := up.(*ast.ParenExpr); !isParen {
				break
			}

			up = parents[up]
		}

		if assign, isAssign := up.(*ast.AssignStmt); isAssign {
			return !slices.ContainsFunc(assign.Lhs, func(target ast.Expr) bool { return ast.Unparen(target) == user })
		}

		unary, isUnary := up.(*ast.UnaryExpr)
		return !isUnary || unary.Op != token.AND
	case *ast.CallExpr:
		return len(user.Args) == 1 && user.Args[0] == child && v.syncAtomicPointerFunc(user) == "LoadPointer"
	}

	return false
}

// slotHoldsPointer reports whether slot, the type of a folded source p, points at a variable that holds a pointer: an
// unsafe.Pointer or an unnamed *T.
func slotHoldsPointer(slot *types.Pointer) bool {
	_, isPtr := types.Unalias(slot.Elem()).(*types.Pointer)
	return isPtr || isBasicKind(slot.Elem(), types.UnsafePointer)
}

// slotIsOneWord reports whether the variable a folded source p points at is one word that golib writes through a pointer to
// it (@unsafe.Pointer.StoreWord): an unnamed pointer, a map, a channel, a func, or an integer of a pointer's size. A struct's
// or an array's first word is its first field's or element's, which golib writes where that is a pointer, a map, a channel or
// a func.
func (v *Visitor) slotIsOneWord(src ast.Expr) bool {
	return isOneWordSlot(v.info.TypeOf(src).Underlying().(*types.Pointer).Elem(), false)
}

func isOneWordSlot(slot types.Type, first bool) bool {
	slot = types.Unalias(slot)

	if _, isPtr := slot.(*types.Pointer); isPtr {
		return true
	}

	if _, isTypeParam := slot.(*types.TypeParam); isTypeParam {
		return false
	}

	switch under := slot.Underlying().(type) {
	case *types.Struct:
		return under.NumFields() > 0 && isOneWordSlot(under.Field(0).Type(), true)
	case *types.Array:
		return under.Len() > 0 && isOneWordSlot(under.Elem(), true)
	case *types.Map, *types.Chan, *types.Signature:
		return true
	case *types.Basic:
		switch under.Kind() {
		case types.Uintptr, types.Int, types.Uint, types.Int64, types.Uint64:
			return !first
		case types.UnsafePointer:
			return first
		}
	}

	return false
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

// isNilWord reports whether value is a nil unsafe.Pointer by its spelling: the nil literal, or `unsafe.Pointer(nil)`.
func (v *Visitor) isNilWord(value ast.Expr) bool {
	if tv, has := v.info.Types[ast.Unparen(value)]; has && tv.IsNil() {
		return true
	}

	inner := v.unwrapUnsafePointerConversion(value)

	if inner == nil {
		return false
	}

	tv, has := v.info.Types[ast.Unparen(inner)]

	return has && tv.IsNil()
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
		return src, nil, !v.slotIsOneWord(src), false
	}

	return src, callExpr.Args[1:], true, true
}

// slotBox renders the box of a folded source p: the ж<ж<T>> the slot lives in. It is the carrying arm's own rendering
// of the source (reinterpretManagedEmission's boxExpr), so a pointer parameter renders as its box.
func (v *Visitor) slotBox(src ast.Expr) string {
	identContext := DefaultIdentContext()
	identContext.isPointer = true

	return v.parenthesizeConversionBase(src, v.convExpr(src, []ExprContext{identContext}))
}

// slotPointerValue renders value, an unsafe.Pointer written into a slot that holds an elem (`*T`), as the ж<T> the slot
// takes: nil for a nil word, e itself for `unsafe.Pointer(e)` with e a *T, and for any other word the box it retains,
// `@unsafe.Pointer.To<T>(w)`. A pointer PARAMETER's bare name is its deref'd value alias, and so is a direct-box pointer
// RECEIVER's, so either renders in pointer context, its box (`mi`, protobuf's StoreMessageInfo): the alias binds no
// overload (CS1503). Parentheses (`unsafe.Pointer((mi))`) do not change the operand.
func (v *Visitor) slotPointerValue(value ast.Expr, elem *types.Pointer) string {
	if v.isNilWord(value) {
		return "nil"
	}

	inner := v.unwrapUnsafePointerConversion(value)

	if inner == nil || !types.Identical(v.info.TypeOf(inner), elem) {
		return fmt.Sprintf("%s<%s>(%s)", typedPointerDoor, v.getCSharpTypeName(elem.Elem()), v.convExpr(value, nil))
	}

	if unparened := ast.Unparen(inner); v.exprHasReceiverBoxInScope(unparened) {
		identContext := DefaultIdentContext()
		identContext.isPointer = true

		return v.convExpr(unparened, []ExprContext{identContext})
	}

	return v.convExpr(inner, nil)
}

// atomicSlotWriteEmission renders a cured atomic write on the slot's box, funcName being the call's rendered name.
func (v *Visitor) atomicSlotWriteEmission(callExpr *ast.CallExpr, funcName string, context LambdaContext) (string, bool) {
	src, values, _, cured := v.atomicSlotWrite(callExpr)

	if !cured {
		return "", false
	}

	elem := v.slotWriteElem(src)
	operands := []string{v.slotBox(src)}

	for _, value := range values {
		operands = append(operands, v.slotPointerValue(value, elem))
	}

	return v.slotCallEmission(funcName, callExpr, operands, elem, context), true
}

// slotDeferredCall reports whether call, the call of a `defer` or `go` statement, renders its own operands on a pointer
// slot's box: a cured write, or managedAtomicPointerLoad's load. Its statement takes the temp-parameter
// form, so the operands fill the eager-argument slots (slotCallEmission).
func (v *Visitor) slotDeferredCall(call *ast.CallExpr) bool {
	if _, ok := v.managedAtomicPointerLoad(call); ok {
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

		if elem != nil && v.isNilWord(callExpr.Args[i]) {
			operand = fmt.Sprintf("default(%s)", v.getCSharpTypeName(elem))
		}

		context.callArgs[i] = operand
		body[i] = goDeferEagerTemp(context.inlineConstArgs, i)
	}

	if !context.renderParams {
		return funcName
	}

	return fmt.Sprintf("%s(%s)", funcName, strings.Join(body, ", "))
}

// plainSlotStore reports whether lhs is a store through the carrying form, `*(*unsafe.Pointer)(unsafe.Pointer(p))` or a
// deeper level of it, over a folded slot (isWrite), and returns the slot's source p. value renders what the cure stores
// of rhs in the slot, in the slot's own type; nil when the cure does not take the store. It is a function because the
// refusal asks before anything may be rendered.
func (v *Visitor) plainSlotStore(lhs ast.Expr, rhs ast.Expr) (src ast.Expr, value func() string, isWrite bool) {
	star, isStar := ast.Unparen(lhs).(*ast.StarExpr)

	if !isStar {
		return nil, nil, false
	}

	src = v.foldedSlotSource(star.X)

	if src == nil {
		src = v.foldedSlotSourceDeep(star.X)
		return src, nil, src != nil
	}

	if rhs == nil {
		return src, nil, !v.slotIsOneWord(src)
	}

	if elem := v.slotWriteElem(src); elem != nil {
		return src, func() string { return v.slotPointerValue(rhs, elem) }, true
	}

	slot := v.info.TypeOf(src).Underlying().(*types.Pointer).Elem()
	isNil := v.isNilWord(rhs)

	if basic, isBasic := types.Unalias(slot).(*types.Basic); isBasic && basic.Kind() == types.Uintptr {
		if isNil {
			return src, func() string { return "0" }, true
		}

		return src, func() string { return fmt.Sprintf("(uintptr)%s", v.convExpr(rhs, nil)) }, true
	}

	// A map or a channel variable is one word, the reference itself: nil clears it, and the word read out of another
	// variable of the identical type, `*(*unsafe.Pointer)(unsafe.Pointer(&m2))`, is that variable's value.
	switch slot.Underlying().(type) {
	case *types.Map, *types.Chan:
		if isNil {
			return src, func() string { return "default" }, true
		}

		if variable := v.slotWordRead(rhs); variable != nil && types.Identical(v.info.TypeOf(variable).Underlying().(*types.Pointer).Elem(), slot) {
			return src, func() string { return v.slotVariable(variable) }, true
		}
	}

	return src, nil, !v.slotIsOneWord(src)
}

// foldedSlotSourceDeep returns the source p of a conversion to more than one level when expr points at one of its words,
// as `c` and `*c` do for c `(**unsafe.Pointer)(unsafe.Pointer(p))`; nil otherwise. The carrying form nests one fresh box
// per level, and no store into any of them reaches p. Where p points at a pointer variable, two levels down is the word that
// pointer points at, and a store reaches it.
func (v *Visitor) foldedSlotSourceDeep(expr ast.Expr) ast.Expr {
	below := 0

	for {
		star, isStar := ast.Unparen(expr).(*ast.StarExpr)

		if !isStar {
			break
		}

		expr = star.X
		below++
	}

	call, isCall := ast.Unparen(expr).(*ast.CallExpr)

	if !isCall || len(call.Args) != 1 {
		return nil
	}

	src, srcPtr, targetPtr := v.pointerConversionSource(call, call.Args[0])

	if src == nil || types.Identical(srcPtr.Elem(), targetPtr.Elem()) {
		return nil
	}

	if levels, ok := unsafePointerTargetLevels(targetPtr); !ok || levels < 2 || below >= levels || levels == 2 && below == 1 && slotHoldsPointer(srcPtr) {
		return nil
	}

	return src
}

// slotWordRead returns q when value reads a slot's word, `*(*unsafe.Pointer)(unsafe.Pointer(q))`; nil otherwise.
func (v *Visitor) slotWordRead(value ast.Expr) ast.Expr {
	star, isStar := ast.Unparen(value).(*ast.StarExpr)

	if !isStar {
		return nil
	}

	return v.foldedSlotSource(star.X)
}

// slotVariable renders the variable a folded source p points at, as a statement reads or writes it: x itself for `&x`,
// else through p's box, by convStarExpr's own accessor for `*p`. A held pointer goes through ValueSlot: a heap box's
// Value peeks at the value it holds and panics when that is nil, the slot's ordinary state before the first store.
func (v *Visitor) slotVariable(src ast.Expr) string {
	if unary, isAddr := ast.Unparen(src).(*ast.UnaryExpr); isAddr && unary.Op == token.AND {
		return v.convExpr(unary.X, nil)
	}

	srcType := v.info.TypeOf(src)
	member := "Value"

	if isInherentlyHeapAllocatedType(srcType.Underlying().(*types.Pointer).Elem()) {
		member = "ValueSlot"
	}

	return fmt.Sprintf("%s.%s", v.slotBox(src), v.pointerWrapperMember(srcType, member))
}

// unsafeSlotPlainStore renders a cured plain store as a store into the slot's variable. The caller adds the statement's
// semicolon, which a for loop's post statement does not take.
func (v *Visitor) unsafeSlotPlainStore(lhs ast.Expr, rhs ast.Expr) (string, bool) {
	src, value, _ := v.plainSlotStore(lhs, rhs)

	if value == nil {
		return "", false
	}

	// A **T that this package makes from an unsafe.Pointer may read a number in memory as the pointer: told of the store, as
	// `*p = v` tells it, golib writes the number (isViewedPointerWord).
	if slot := v.info.TypeOf(src).Underlying().(*types.Pointer).Elem(); isViewedPointerWord(slot) && !isAddressExpr(src) {
		return fmt.Sprintf("%s<%s>(%s, %s)", v.headerStoreMethod(slot), v.getCSharpTypeName(slot), v.slotBox(src), value()), true
	}

	return fmt.Sprintf("%s = %s", v.slotVariable(src), value()), true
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
// atomicSlotWrite does not cure, and a store that is not a single plain assignment plainSlotStore has a value for, nor a
// func variable's store funcWordOperations writes (w4). nil when none.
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
				"box over a copy of the word %s points at, so the write would be lost. go2cs writes such a slot when it holds one word: an "+
				"unnamed pointer *T, a map, a channel, a func or an integer of a pointer's size, or a struct or an array that begins with "+
				"a pointer, a map, a channel or a func; "+
				"write the slot through its own type instead (docs/KnownIssues.md#unsafe-pointer-slot-write)",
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

					src, value, isWrite := v.plainSlotStore(lhs, rhs)

					if isWrite && value == nil {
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
