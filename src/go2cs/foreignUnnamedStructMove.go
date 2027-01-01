// foreignUnnamedStructMove.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/types"

	"github.com/ritchiecarroll/hashset"
)

// A STRUCT VALUE BETWEEN ANOTHER PACKAGE'S NAMED TYPE AND A THIRD ONE'S UNNAMED TYPE
//
// Go assigns a struct value to an unnamed struct type with the same fields, and back, with no conversion written:
//
//	func RangeAsPos(r *hcl.Range) *schema.Pos { return &schema.Pos{Start: r.Start, End: r.End} }
//
// ariga.io/atlas/schemahcl's spec.go, with `Start, End struct{ Line, Column, Byte int }` in schema and r.Start an
// hcl.Pos. The unnamed type is a C# type that schema's conversion declares (importedStructLift), the named one is
// hcl's, and neither can be given an operator from here (CS1503). So the value goes through the function that
// go2cs-gen writes for two foreign types, `schemaꓸSetStart_s(r.Start)`, as a written conversion does
// (foreignPairStructConversion), under the same conditions on the named type.
//
// The empty struct has no lift, it is golib's EmptyStruct everywhere, and another package's `type None struct{}` moves to and
// from it in the same way: `libꓸNone(s)`, `golibꓸEmptyStruct(n)`. A literal moved to the named type is that type's own,
// `new lib.None()`.
//
// A named type of this package, or an unnamed type that this package lifts itself, hosts an operator and stays with
// recordNamedUnnamedStructMoves.
//
// A type parameter over a struct, `func f[T ~struct{ X, Y int }]() T { return struct{ X, Y int }{1, 2} }`, moves to and from
// the unnamed type as well, and hosts no operator. Such a move is the written conversion's structcast
// (genericStructConversion.go).

// foreignStructMove is one such pair: what a value of the type source is moved to.
type foreignStructMove struct {
	target, source types.Type
}

// emptyStructLiteral is how `struct{}{}` is written.
const emptyStructLiteral = "new EmptyStruct()"

// foreignUnnamedStructPair reports whether a value moves between a named struct type of another package and an unnamed
// one that takes another package's lift here.
func (v *Visitor) foreignUnnamedStructPair(target, source types.Type) bool {
	if target == nil || source == nil {
		return false
	}

	unnamed, isUnnamed := types.Unalias(target).(*types.Struct)
	named := v.foreignLiteralStruct(source)

	if !isUnnamed {
		unnamed, isUnnamed = types.Unalias(source).(*types.Struct)
		named = v.foreignLiteralStruct(target)
	}

	if !isUnnamed || named == nil || !types.Identical(named.Underlying(), unnamed) || v.typeLiftedInConvertedPackage(unnamed) {
		return false
	}

	if isEmptyStructType(unnamed) {
		return true
	}

	owner, _ := v.importedStructLiftSource(unnamed)

	return owner != nil && v.foreignStructsShareLifts(owner, named.Obj().Pkg(), named)
}

// typeParamStructMove reports whether a value moves between a type parameter over a struct and an unnamed struct type.
func typeParamStructMove(target, source types.Type) bool {
	if !structTypeParamConverts(target, source) {
		return false
	}

	_, toUnnamed := types.Unalias(target).(*types.Struct)
	_, fromUnnamed := types.Unalias(source).(*types.Struct)

	return toUnnamed || fromUnnamed
}

// markForeignStructMove records an expression that Go assigns to a slot of the type target across such a pair. The slots
// are those of markSliceIntoTypeParamSlots.
func (v *Visitor) markForeignStructMove(target types.Type, expr ast.Expr) {
	if source := v.info.TypeOf(expr); v.foreignUnnamedStructPair(target, source) || typeParamStructMove(target, source) {
		if v.foreignStructMoveSlots == nil {
			v.foreignStructMoveSlots = map[ast.Expr]foreignStructMove{}
		}

		v.foreignStructMoveSlots[expr] = foreignStructMove{target, source}
	}
}

// foreignStructMoveSlot applies a recorded slot (markForeignStructMove) to expr's rendering, or reports false when expr
// fills no such slot. A hoisted temp holds the moved value already: the prelude rendered it from here.
func (v *Visitor) foreignStructMoveSlot(expr ast.Expr, contexts []ExprContext) (string, bool) {
	move, marked := v.foreignStructMoveSlots[expr]

	if !marked {
		return "", false
	}

	if name, hoisted := v.operandTemps[expr]; hoisted {
		return name, true
	}

	// The inner rendering must not re-enter this arm.
	delete(v.foreignStructMoveSlots, expr)
	rendered := v.convExpr(expr, contexts)
	v.foreignStructMoveSlots[expr] = move

	if moved, ok := v.foreignStructMoveCall(move.target, move.source, rendered); ok {
		return moved, true
	}

	return rendered, true
}

// foreignStructMoveCall calls the function go2cs-gen writes for the pair, and records the pair for it.
func (v *Visitor) foreignStructMoveCall(target, source types.Type, operand string) (string, bool) {
	if typeParamStructMove(target, source) {
		return v.structcastOf(target, source, operand), true
	}

	if !v.foreignUnnamedStructPair(target, source) {
		return "", false
	}

	if named := v.foreignLiteralStruct(target); named != nil && operand == emptyStructLiteral {
		return "new " + v.getCSharpTypeName(target) + "()", true
	}

	functionName, ok := v.foreignStructFunctionName(target)

	if !ok {
		return "", false
	}

	sourceName, targetName := v.foreignStructRecordName(source), v.foreignStructRecordName(target)

	packageLock.Lock()

	if conversions, exists := implicitConversions[sourceName]; exists {
		conversions.Add(targetName)
	} else {
		implicitConversions[sourceName] = hashset.NewHashSet([]string{targetName})
	}

	packageLock.Unlock()

	return functionName + "(" + operand + ")", true
}

// foreignStructFunctionName is foreignPairFunctionName for either side of such a pair.
func (v *Visitor) foreignStructFunctionName(target types.Type) (string, bool) {
	if named := v.foreignLiteralStruct(target); named != nil {
		return v.foreignPairFunctionName(named)
	}

	unnamed := types.Unalias(target).(*types.Struct)

	if isEmptyStructType(unnamed) {
		return "golib" + TypeAliasDot + "EmptyStruct", true
	}

	owner, name := v.importedStructLiftSource(unnamed)

	if owner == nil {
		return "", false
	}

	return foreignFunctionName(owner, name)
}

// foreignStructRecordName is the name a record of the pair gives one of its types.
func (v *Visitor) foreignStructRecordName(t types.Type) string {
	if named := v.foreignLiteralStruct(t); named != nil {
		v.recordConversionPackageUsing(named)
	}

	return v.getCSharpTypeName(t)
}
