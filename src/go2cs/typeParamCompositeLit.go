// typeParamCompositeLit.go - Gbtc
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
	"go/parser"
	"go/token"
	"go/types"
)

// compositeCoreType is the type whose elements a composite literal of type t holds: t's underlying type, or, for a type
// parameter, whose underlying type is its constraint interface, the one underlying type its set shares. Go accepts a
// composite literal of a type parameter's type only where there is one.
func compositeCoreType(t types.Type) types.Type {
	tp, ok := types.Unalias(t).(*types.TypeParam)

	if !ok {
		return t.Underlying()
	}

	var core types.Type

	for _, term := range typeParamTermTypes(tp) {
		if core != nil && !types.Identical(core, term.Underlying()) {
			return nil
		}

		core = term.Underlying()
	}

	return core
}

// typeParamCompositeLit renders a composite literal of a type parameter's own type, `S{e}` with S ~[]E (samber/lo's
// PartitionBy). C# has no collection initializer for one: `new S{e}` asks S for an Add method (CS1929). So the literal
// renders as its core type's, and the parameter's own factory, the static Wrap its constraint already carries
// (golib's ISliceWrap<S, E>), gives it the type S over the same elements: `S.Wrap(slice<E>([e]))`. An empty literal is
// empty and not nil, as in Go. An elided literal (`[]S{{e}}`, or `[]*S{{e}}`, whose address is taken) takes the same
// form.
//
// A map literal, `M{"a": v}` with M ~map[K]V, goes through golib's MapToType<M, K, V>, and an empty one is `make<M>()`:
// `new M{}` on a defined map type is its zero value, a nil map, whose first store panics.
//
// A struct literal, `T{X: 5}` with T ~struct{ X, Y int }, is the literal of the constraint's own struct type and its conversion
// to T (structTypeParamConversion): `builtin.structcast<f_T, T>(new f_T(X: 5))`.
//
// An elided literal can also be of a type parameter that stands for a pointer, `[]P{{f: 1}}` with P ~*S, which is `&S{f: 1}`:
// the box itself where P is erased to it, `P.FromBox(Ꮡ(new S(f: 1)))` where it is not. ok is false for any other literal.
func (v *Visitor) typeParamCompositeLit(compositeLit *ast.CompositeLit, elidedType types.Type, context KeyValueContext) (string, bool) {
	literalType := elidedType

	if literalType == nil {
		literalType = v.info.TypeOf(compositeLit)
	}

	if literalType == nil {
		return "", false
	}

	address := false

	if pointer, ok := types.Unalias(literalType).(*types.Pointer); ok && compositeLit.Type == nil {
		literalType, address = pointer.Elem(), true
	}

	tp, ok := types.Unalias(literalType).(*types.TypeParam)

	if !ok {
		return "", false
	}

	typeName := v.getCSharpTypeName(tp)

	// The same elements, as an elided literal of the core type.
	asCore := func(core types.Type) string {
		coreLit := &ast.CompositeLit{Lbrace: compositeLit.Lbrace, Elts: compositeLit.Elts, Rbrace: compositeLit.Rbrace}
		v.info.Types[coreLit] = types.TypeAndValue{Type: core}

		return v.convCompositeLitAs(coreLit, nil, context)
	}

	var rendered string

	if core := typeParamSliceCore(tp); core != nil {
		rendered = fmt.Sprintf("%s.Wrap(%s)", typeName, asCore(core))
	} else if core := typeParamMapCore(tp); core != nil && len(compositeLit.Elts) == 0 {
		rendered = fmt.Sprintf("%s<%s>()", v.golibCall("make"), typeName)
	} else if core != nil {
		rendered = fmt.Sprintf("builtin.MapToType<%s, %s, %s>(%s)", typeName, v.getCSharpTypeName(core.Key()), v.getCSharpTypeName(core.Elem()), asCore(core))
	} else if core, unerased := v.unerasedCorePointerType(tp); unerased {
		rendered = fmt.Sprintf("%s.FromBox(%s)", typeName, asCore(core))
	} else if core, erased := v.typeParamPointerCore(tp); erased {
		rendered = asCore(core)
	} else if structType := v.typeParamStructNode(tp, compositeLit.Pos()); structType != nil && len(compositeLit.Elts) > 0 {
		core := v.info.TypeOf(structType)
		coreLit := &ast.CompositeLit{Type: structType, Lbrace: compositeLit.Lbrace, Elts: compositeLit.Elts, Rbrace: compositeLit.Rbrace}
		v.info.Types[coreLit] = types.TypeAndValue{Type: core}
		literal := v.convCompositeLitAs(coreLit, nil, context)
		rendered = fmt.Sprintf("builtin.structcast<%s, %s>(%s)", v.convExpr(structType, nil), typeName, literal)
	} else {
		return "", false
	}

	if address {
		rendered = fmt.Sprintf("%s(%s)", AddressPrefix, rendered)
	}

	return rendered, true
}

// typeParamStructNode is a struct type written in this package that is the core type of tp's constraint, the first in the
// source: for `[T ~struct{ X, Y int }]` the constraint's own. Under another package's constraint this one may write no such type,
// and it is written here, as it reads at pos. nil where the core type is no struct, or its text means another type there.
func (v *Visitor) typeParamStructNode(tp *types.TypeParam, pos token.Pos) *ast.StructType {
	core, isStruct := compositeCoreType(tp).(*types.Struct)

	if !isStruct {
		return nil
	}

	var found *ast.StructType

	for expr, tv := range v.info.Types {
		structType, ok := expr.(*ast.StructType)

		// By file name and line: the files are parsed side by side, so the order of their positions differs from run to run.
		if ok && types.Identical(tv.Type, core) && (found == nil || positionLess(v.fset.Position(structType.Pos()), v.fset.Position(found.Pos()))) {
			found = structType
		}
	}

	if found != nil {
		return found
	}

	// Another package by its own name, which the file may import: the identity below decides.
	qualifier := func(pkg *types.Package) string {
		if pkg == v.pkg {
			return ""
		}

		return pkg.Name()
	}

	written, err := parser.ParseExprFrom(v.fset, "", types.TypeString(core, qualifier), 0)
	structType, isStruct := written.(*ast.StructType)

	if err != nil || !isStruct || types.CheckExpr(v.fset, v.pkg, pos, structType, v.info) != nil || !types.Identical(v.info.TypeOf(structType), core) {
		return nil
	}

	return structType
}
