// twinMapElemStore.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A WRITE to an element of a map field stored as a layout twin (structTwinEmission.go): `b.M[k] = v`, `b.N[k] += 1`,
// `b.N[k]++`. The Go field is a by-value property, and golib's map<K, V> is a struct, so an indexer setter on the value
// the property returns is CS1612, whatever the base: a local, a parameter, even a `this ref B` receiver. The element is
// written through the field's ref door instead, `B.ᏑM(ref b)[k] = v`, the accessor `&b.M` already uses, so the store
// and every compound form bind to a variable, evaluated once. A base C# cannot take by reference (a call's result, a
// range variable, a map element) is copied into a fresh box first, `B.ᏑM(ref heap(f(), out _))[k] = v`: the copy holds
// the same map, so the element lands where Go's does. A field reached through a ref accessor (a pointer's field, a
// promoted twin, a defined type's forward) is already a variable and keeps its emission.

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// twinMapElemDoorFor is twinMapElemDoor for an index expression that is an assignment TARGET: a store, a compound
// assignment or an increment. A READ keeps the by-value property.
func (v *Visitor) twinMapElemDoorFor(indexExpr *ast.IndexExpr, context IndexExprContext, xContexts []ExprContext) (string, bool) {
	if !context.isAssignmentTarget {
		return "", false
	}

	return v.twinMapElemDoor(indexExpr, xContexts)
}

// twinMapElemDoor renders the base of a map-element WRITE whose map is a twin field selected by its Go name directly
// off a struct VALUE, as the field's ref door over that value. ok is false for every other index target.
func (v *Visitor) twinMapElemDoor(indexExpr *ast.IndexExpr, xContexts []ExprContext) (string, bool) {
	sel, ok := ast.Unparen(indexExpr.X).(*ast.SelectorExpr)

	if !ok || v.info == nil {
		return "", false
	}

	if _, isMap := v.getType(indexExpr.X, true).(*types.Map); !isMap {
		return "", false
	}

	selection := v.info.Selections[sel]

	// Through an embed (`e.M`) the field is a ref accessor already, and a defined type over the owner (`type DB B`)
	// forwards it by ref (go2cs-gen); neither is the owner's own twin by isStructTwinField's key.
	if selection == nil || selection.Kind() != types.FieldVal || len(selection.Index()) != 1 {
		return "", false
	}

	if selection.Indirect() {
		return v.twinMapElemDoorThroughPointer(indexExpr, sel, xContexts)
	}

	if !isStructTwinField(v.pkg, selection.Recv(), sel.Sel.Name) {
		return "", false
	}

	if _, isStruct := v.getType(sel.X, true).(*types.Struct); !isStruct {
		return "", false
	}

	// The owner's accessor, spelled as `&b.M` spells it (convUnaryExpr).
	door := fmt.Sprintf("%s.%s%s", v.boxAccessorType(v.dynamicStructTypeName(sel.X), "", nil), AddressPrefix, v.structFieldBoxName(sel.Sel, sel.X))
	base := v.convExpr(sel.X, xContexts)

	if !v.twinDoorBaseIsVariable(sel.X) {
		base = fmt.Sprintf("%s(%s, out _)", v.golibCall("heap"), base)
	}

	return fmt.Sprintf("%s(ref %s)", door, base), true
}

// twinMapElemDoorThroughPointer is twinMapElemDoor for a twin map field selected through a POINTER to its owner,
// `p.M[k] = v`. How the selection renders decides it. A pointer held in a box variable (`ж<B> p`, a local, a map's
// element) renders `p.M`, which binds go2cs-gen's ref accessor on the box and compiles: it keeps its emission. A pointer
// the converter renders as the VALUE it points at renders the owner's by-value property over a `ref B`, CS1612, and
// takes the door over that value: a pointer receiver (`this ref B b`), a ref-lowered parameter, a parameter's entry
// alias (`ref var p = ref Ꮡp.DerefOrNull()`) and a read through the box (`p.DerefOrNull().M`). Each such value is a
// variable, so it takes `ref` as it is. The selection is rendered once, as the caller would have rendered it.
func (v *Visitor) twinMapElemDoorThroughPointer(indexExpr *ast.IndexExpr, sel *ast.SelectorExpr, xContexts []ExprContext) (string, bool) {
	pointer, ok := types.Unalias(v.getType(sel.X, true)).(*types.Pointer)

	if !ok {
		return "", false
	}

	if _, isStruct := pointer.Elem().Underlying().(*types.Struct); !isStruct || !isStructTwinField(v.pkg, pointer.Elem(), sel.Sel.Name) {
		return "", false
	}

	rendered := v.convExpr(indexExpr.X, xContexts)
	base, cut := strings.CutSuffix(rendered, "."+v.structFieldMemberName(sel.Sel, sel.X))

	// A pointer held in a box keeps the box's field accessor, a ref already.
	if !cut || !v.pointerRendersAsValue(sel.X) {
		return rendered, true
	}

	// The owner is spelled from the pointer's element type, as a declaration names it; sel.X itself is the pointer.
	owner := convertToCSTypeName(v.getScopeCheckedTypeName(pointer.Elem()))
	door := fmt.Sprintf("%s.%s%s", v.boxAccessorType(owner, "", nil), AddressPrefix, v.structFieldBoxName(sel.Sel, sel.X))

	return fmt.Sprintf("%s(ref %s)", door, base), true
}

// twinDoorBaseIsVariable reports whether the struct value x converts to a C# VARIABLE, which `ref` can take: a local,
// parameter or package variable that no range clause declares (a foreach iteration variable is readonly), a field of
// one, an element of an array or slice (golib's indexers return ref), or a pointer's dereference (its box's ref Value).
// Anything else is a value, and the caller copies it into a box.
func (v *Visitor) twinDoorBaseIsVariable(x ast.Expr) bool {
	switch e := ast.Unparen(x).(type) {
	case *ast.Ident:
		obj, isVar := v.info.Uses[e].(*types.Var)
		return isVar && !v.rangeIterationVars[obj]
	case *ast.SelectorExpr:
		selection := v.info.Selections[e]

		if selection == nil {
			// A package-qualified variable, `pkg.V`: a static field.
			_, isVar := v.info.Uses[e.Sel].(*types.Var)
			return isVar
		}

		if selection.Kind() != types.FieldVal {
			return false
		}

		return selection.Indirect() || v.twinDoorBaseIsVariable(e.X)
	case *ast.IndexExpr:
		switch t := v.getType(e.X, true).(type) {
		case *types.Slice:
			return true
		case *types.Array:
			return v.twinDoorBaseIsVariable(e.X)
		case *types.Pointer:
			_, isArray := t.Elem().Underlying().(*types.Array)
			return isArray
		}

		return false
	case *ast.StarExpr:
		return true
	}

	return false
}

// pointerRendersAsValue reports whether the pointer x renders, in a field selection, as the VALUE it points at rather
// than as its box. Text cannot tell: a parameter's entry alias and a box local both render as the bare name. A pointer
// PARAMETER or RECEIVER does (a `ref B` receiver or ref-lowered parameter, the entry alias `ref var p = ref
// Ꮡp.DerefOrNull()`, or, where the alias cannot stand, a read through the box, `Ꮡp.DerefOrNull()`), unless its own
// address is taken, which keeps it a box local. A func literal's own pointer parameter is a box, and so is everything
// else: a local, a named result, a field, an element, a call's result.
//
// It reads the records the renderer itself decides on, rather than a second predicate that could drift from them:
// identIsParameter (the declaration's parameter objects, a boxed local excluded), which the selector and index
// emitters consult for the same value-versus-box question, and identResolvesToReceiver, which the ident renderer
// consults for the receiver.
func (v *Visitor) pointerRendersAsValue(x ast.Expr) bool {
	ident, ok := ast.Unparen(x).(*ast.Ident)

	if !ok || v.currentFuncDecl == nil {
		return false
	}

	if v.identIsParameter(ident) {
		return true
	}

	isPointerReceiver, receiverName := v.isPointerReceiver()

	return isPointerReceiver && v.identResolvesToReceiver(ident, receiverName)
}

// markRangeIterationVars records the variables a range clause declares: C# declares them as foreach iteration
// variables, which are readonly, so a twin map write through one copies it (twinDoorBaseIsVariable).
func (v *Visitor) markRangeIterationVars(rangeStmt *ast.RangeStmt) {
	if v.info == nil {
		return
	}

	for _, expr := range []ast.Expr{rangeStmt.Key, rangeStmt.Value} {
		if ident, ok := expr.(*ast.Ident); ok {
			if obj := v.info.Defs[ident]; obj != nil {
				if v.rangeIterationVars == nil {
					v.rangeIterationVars = map[types.Object]bool{}
				}

				v.rangeIterationVars[obj] = true
			}
		}
	}
}
