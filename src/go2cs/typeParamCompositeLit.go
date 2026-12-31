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
	"slices"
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

// typeParamArrayCore returns the array type that every term of a type parameter's constraint shares, or nil. The length is part
// of it: `[A ~[4]byte | ~[8]byte]` has none.
func typeParamArrayCore(tp *types.TypeParam) *types.Array {
	array, _ := compositeCoreType(tp).(*types.Array)

	return array
}

// omittedZeros says which zero values that an array literal of a type parameter's own type leaves out have no length to be
// built with, where a type argument is an unnamed array.
type omittedZeros struct {
	// unsized is when an element is left out whose type is such a parameter, and no element of the literal has its length:
	// a C# condition, "" for never.
	unsized string

	// held: the parameters that something left out holds inside a struct or a defined array, or outside the array.
	held []heldZero
}

type heldZero struct {
	param *types.TypeParam
	when  string
}

// omittedArrayZeros walks literal, one of the array type core, and the elided literals in it. An element takes the length of one
// that is there (golib's ArrayToType), or the one its parameter's array-dims companion has (elementSinkTypeParams), which is none
// where an exported generic function calls this one with a parameter of its own. An empty literal is not refused: `A{}` always
// built, and is as the plain `[2]T{}`.
func (v *Visitor) omittedArrayZeros(core *types.Array, literal *ast.CompositeLit) omittedZeros {
	var result omittedZeros

	if len(literal.Elts) == 0 {
		return result
	}

	var bare []*types.TypeParam
	present := map[*types.TypeParam]bool{}

	hold := func(when string, params ...*types.TypeParam) {
		for _, param := range params {
			if zero := (heldZero{param, when}); !slices.Contains(result.held, zero) {
				result.held = append(result.held, zero)
			}
		}
	}

	unsizedWhen := func(param *types.TypeParam) string {
		if companion := v.arrayDimsCompanionFor(param); companion != "" {
			return companion + ".Dims.Length == 0"
		}

		return "true"
	}

	// inArray: only unnamed arrays are around t, up to the literal itself, so golib can size it. asElement: t is an element,
	// which the companion sizes, and not a field.
	leaveOut := func(t types.Type, inArray, asElement bool) {
		elem := types.Unalias(t)

		for {
			array, isArray := elem.(*types.Array)

			if !isArray {
				break
			}

			elem = types.Unalias(array.Elem())
		}

		param, isParam := elem.(*types.TypeParam)

		switch {
		case !isParam:
			hold("true", unsizedParamsHeld(elem)...)
		case !typeParamMayBeUnnamedArray(param):
		case inArray:
			bare = append(bare, param)
		case asElement:
			hold(unsizedWhen(param), param)
		default:
			hold("true", param)
		}
	}

	var walk func(t types.Type, literal *ast.CompositeLit, inArray bool)

	element := func(t types.Type, expr ast.Expr, inArray bool) {
		if inArray {
			if param, isParam := types.Unalias(t).(*types.TypeParam); isParam {
				present[param] = true
			}
		}

		if nested, isLiteral := expr.(*ast.CompositeLit); isLiteral && nested.Type == nil {
			if pointer, isPointer := types.Unalias(t).(*types.Pointer); isPointer {
				t, inArray = pointer.Elem(), false
			}

			// A literal of a parameter's own type is converted, and judged, by itself.
			if _, isParam := types.Unalias(t).(*types.TypeParam); !isParam {
				_, unnamed := types.Unalias(t).(*types.Array)
				walk(t.Underlying(), nested, inArray && unnamed)
			}
		}
	}

	walk = func(t types.Type, literal *ast.CompositeLit, inArray bool) {
		values := make([]ast.Expr, len(literal.Elts))
		keyed := false

		for i, elt := range literal.Elts {
			values[i] = elt

			if pair, isPair := elt.(*ast.KeyValueExpr); isPair {
				values[i], keyed = pair.Value, true
			}
		}

		switch t := t.(type) {
		case *types.Array:
			if int64(len(values)) < t.Len() {
				leaveOut(t.Elem(), inArray, true)
			}

			for _, value := range values {
				element(t.Elem(), value, inArray)
			}
		case *types.Slice:
			if keyed {
				leaveOut(t.Elem(), false, true)
			}

			for _, value := range values {
				element(t.Elem(), value, false)
			}
		case *types.Map:
			for i, value := range values {
				element(t.Key(), literal.Elts[i].(*ast.KeyValueExpr).Key, false)
				element(t.Elem(), value, false)
			}
		case *types.Struct:
			for i := range t.NumFields() {
				at := i

				if keyed || len(values) == 0 {
					at = slices.IndexFunc(literal.Elts, func(elt ast.Expr) bool {
						name, isIdent := elt.(*ast.KeyValueExpr).Key.(*ast.Ident)
						return isIdent && name.Name == t.Field(i).Name()
					})
				}

				if at < 0 {
					leaveOut(t.Field(i).Type(), false, false)
				} else {
					element(t.Field(i).Type(), values[at], false)
				}
			}
		}
	}

	walk(core, literal, true)

	// An array nest has one element type at its bottom.
	if len(bare) > 0 && !present[bare[0]] {
		result.unsized = unsizedWhen(bare[0])
	}

	return result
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
// An array literal, `A{1, 2}` with A ~[2]T, goes through golib's ArrayToType<A, T>. The core type's literal has the constraint's
// length, also where it lists no element: an unnamed array type argument does not carry its own.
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
	} else if core := typeParamArrayCore(tp); core != nil {
		omitted := v.omittedArrayZeros(core, compositeLit)
		refusal := ""

		if omitted.unsized != "" {
			refusal = ", refuseUnsized: " + omitted.unsized
		}

		rendered = fmt.Sprintf("builtin.ArrayToType<%s, %s>(%s%s)", typeName, v.getCSharpTypeName(core.Elem()), asCore(core), refusal)

		for _, held := range omitted.held {
			rendered = fmt.Sprintf("builtin.RefuseUnsized<%s, %s>(%s, %s)", v.getCSharpTypeName(held.param), typeName, rendered, held.when)
		}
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
