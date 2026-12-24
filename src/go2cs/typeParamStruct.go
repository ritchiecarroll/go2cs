// typeParamStruct.go - Gbtc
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
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
)

// typeParamStructCore is the struct type that a type parameter's constraint admits, `struct{ X, Y int }` for
// `T ~struct{ X, Y int }`, or nil. A struct with an embedded field or with an unnamed struct or interface in one of its
// fields is left out: each declaration that writes one of those lifts a C# type of its own, and two lifts share no storage.
func typeParamStructCore(t types.Type) *types.Struct {
	tp, ok := types.Unalias(t).(*types.TypeParam)

	if !ok {
		return nil
	}

	core, ok := compositeCoreType(tp).(*types.Struct)

	if !ok || core.NumFields() == 0 || typeHoldsLiftedType(core) {
		return nil
	}

	for i := range core.NumFields() {
		if core.Field(i).Embedded() {
			return nil
		}
	}

	return core
}

// oneStructTerm reports whether a type parameter's constraint has one term, and that over a struct type.
func oneStructTerm(tp *types.TypeParam) bool {
	_, isStruct := compositeCoreType(tp).(*types.Struct)

	return isStruct && len(typeParamTermTypes(tp)) == 1
}

// structTermClauseNeeded reports whether the i'th type parameter of the function being declared takes its generic constraint with
// one struct term as a clause: the body calls a method through it, or hands it on to a function that does. A clause asks the type
// argument to implement the interface in C#, and another package's struct does not (CS0315), so where nothing needs one, and for
// a generic type, the constraint stays a comment.
func (v *Visitor) structTermClauseNeeded(signature *types.Signature, i int, typeParam *types.TypeParam) bool {
	fn := v.currentGenericFunc(signature)

	return fn != nil && oneStructTerm(typeParam) && v.methodSetConstraintNeeded(fn, i)
}

// typeParamStructLit renders `T{X: 5}` for a type parameter over a struct type. C# constructs a type parameter only
// without arguments, so the literal is one of the constraint's own struct type, read as a T (golib's structcast):
//
//	builtin.structcast<keyed_type, T>(new keyed_type(X: x))
func (v *Visitor) typeParamStructLit(compositeLit *ast.CompositeLit, core *types.Struct, typeName string, context KeyValueContext) string {
	structType := v.structTypeSyntax(core)
	coreLit := &ast.CompositeLit{Type: structType, Lbrace: compositeLit.Lbrace, Elts: compositeLit.Elts, Rbrace: compositeLit.Rbrace}
	v.info.Types[coreLit] = types.TypeAndValue{Type: core}
	context.ident = nil

	literal := v.convCompositeLitAs(coreLit, nil, context)

	return fmt.Sprintf("builtin.structcast<%s, %s>(%s)", v.convStructType(structType, DefaultIdentContext()), typeName, literal)
}

// structTypeSyntax writes a struct type as syntax, for a type that the source names only through a constraint: a lift is
// made from the syntax of its struct. Each field's type is a placeholder that carries the type itself; an array's keeps
// its length and its element in the open, which the field's zero value is written from.
func (v *Visitor) structTypeSyntax(structType *types.Struct) *ast.StructType {
	fields := &ast.FieldList{}

	for i := range structType.NumFields() {
		field := structType.Field(i)
		name := ast.NewIdent(field.Name())
		fieldType := v.placeholderTypeSyntax(field.Type())
		v.info.Defs[name] = field
		fields.List = append(fields.List, &ast.Field{Names: []*ast.Ident{name}, Type: fieldType})
	}

	syntax := &ast.StructType{Fields: fields}
	v.info.Types[syntax] = types.TypeAndValue{Type: structType}

	return syntax
}

func (v *Visitor) placeholderTypeSyntax(t types.Type) ast.Expr {
	var syntax ast.Expr = ast.NewIdent("_")

	if array, ok := types.Unalias(t).(*types.Array); ok {
		length := &ast.BasicLit{Kind: token.INT, Value: strconv.FormatInt(array.Len(), 10)}
		v.info.Types[length] = types.TypeAndValue{Type: types.Typ[types.UntypedInt], Value: constant.MakeInt64(array.Len())}
		syntax = &ast.ArrayType{Len: length, Elt: v.placeholderTypeSyntax(array.Elem())}
	}

	v.info.Types[syntax] = types.TypeAndValue{Type: t}

	return syntax
}

// typeParamStructConversion renders a conversion with a type parameter over a struct type on one side or on both:
// `point(v)`, `T(p)`, `struct{ X, Y int }(v)`. No C# conversion exists between a type parameter and another type
// (CS0030), and the two hold the same fields, so golib's structcast reads the one as the other.
func (v *Visitor) typeParamStructConversion(callExpr *ast.CallExpr) (string, bool) {
	if len(callExpr.Args) != 1 {
		return "", false
	}

	tv, ok := v.info.Types[callExpr.Fun]

	if !ok || !tv.IsType() {
		return "", false
	}

	arg := callExpr.Args[0]
	target, source := tv.Type, v.info.TypeOf(arg)

	if source == nil || typeParamStructCore(target) == nil && typeParamStructCore(source) == nil || types.Identical(target, source) {
		return "", false
	}

	names := make([]string, 2)

	for i, side := range []types.Type{source, target} {
		if typeParamStructCore(side) == nil {
			if _, isStruct := side.Underlying().(*types.Struct); !isStruct {
				return "", false
			}
		}

		if literal, isLiteral := types.Unalias(side).(*types.Struct); isLiteral {
			names[i] = v.convStructType(v.structTypeSyntax(literal), DefaultIdentContext())
		} else {
			names[i] = v.getCSharpTypeName(side)
		}
	}

	return fmt.Sprintf("builtin.structcast<%s, %s>(%s)", names[0], names[1], v.convExpr(arg, nil)), true
}
