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

// typeParamArrayCore returns the array type that every term of a type parameter's constraint shares, or nil. The length is part
// of it: `[A ~[4]byte | ~[8]byte]` has none.
func typeParamArrayCore(tp *types.TypeParam) *types.Array {
	array, _ := compositeCoreType(tp).(*types.Array)

	return array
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
		rendered = fmt.Sprintf("builtin.ArrayToType<%s, %s>(%s)", typeName, v.getCSharpTypeName(core.Elem()), asCore(core))
	} else if core, unerased := v.unerasedCorePointerType(tp); unerased {
		rendered = fmt.Sprintf("%s.FromBox(%s)", typeName, asCore(core))
	} else if core, erased := v.typeParamPointerCore(tp); erased {
		rendered = asCore(core)
	} else {
		return "", false
	}

	if address {
		rendered = fmt.Sprintf("%s(%s)", AddressPrefix, rendered)
	}

	return rendered, true
}
