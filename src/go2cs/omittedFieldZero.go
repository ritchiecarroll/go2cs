// omittedFieldZero.go - Gbtc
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
	"strconv"
	"strings"
)

// A keyed literal of a struct leaves fields out, and Go gives each its zero value. The generated constructor builds that
// zero where the field's own type says it must be built (a fixed-size array, a struct that holds one). Where a TYPE
// ARGUMENT says so, `Pair[int, S]{k: 1}` with `v V` and `type S struct{ id [3]int }`, the constructor cannot know, and a
// test in it cost every literal of every generic struct (golib's GoTypeArgZero). So the literal names the zero:
//
//	new Pair<nint, S>(k: 1, v: new())                              // V is S here
//	new Pair<K, V>(k: k, v: golib.GoTypeArgZero.Of<V>())           // in a generic function: `default` for most V
//
// An unnamed array type argument is written with its length where the literal names it, `Pair[int, [3]int]{k: 1}`, and in
// a generic function where the constraint names one (constraintArrayLength.go).

// omittedFieldZeros renders the arguments a keyed literal of litType, a struct or a pointer to one, owes for the fields it
// leaves out, each with its leading comma, or "".
func (v *Visitor) omittedFieldZeros(compositeLit *ast.CompositeLit, litType types.Type) string {
	if litType == nil || !compositeLitIsKeyed(compositeLit.Elts) {
		return ""
	}

	litType = types.Unalias(litType)

	if pointer, isPointer := types.Unalias(litType).(*types.Pointer); isPointer {
		litType = types.Unalias(pointer.Elem())
	}

	// A type defined over a named struct is built through that struct's constructor.
	if named, isNamed := litType.(*types.Named); isNamed {
		if base := namedStructWrapBase(named); base != nil {
			litType = base
		}
	}

	structType, isStruct := litType.Underlying().(*types.Struct)

	if !isStruct {
		return ""
	}

	declared := structType

	if named, isNamed := litType.(*types.Named); isNamed {
		declared, _ = named.Origin().Underlying().(*types.Struct)
	}

	written := map[string]bool{}

	for _, elt := range compositeLit.Elts {
		if keyValue, isKeyed := elt.(*ast.KeyValueExpr); isKeyed {
			if key, isIdent := keyValue.Key.(*ast.Ident); isIdent {
				written[key.Name] = true
			}
		}
	}

	result := strings.Builder{}

	for i := range structType.NumFields() {
		field := structType.Field(i)

		// The constructor builds an embed a literal leaves out, and a foreign package's literal cannot name an unexported
		// field, which that constructor builds too.
		if field.Embedded() || field.Name() == "_" || written[field.Name()] || !field.Exported() && field.Pkg() != v.pkg {
			continue
		}

		if v.zeroBuiltForEveryTypeArg(declared.Field(i).Type(), 0) {
			continue
		}

		if zero := v.typeArgZero(field.Type()); zero != "" {
			key := structFieldParameterName(field.Name(), getCoreSanitizedIdentifier(field.Name()), litType)
			result.WriteString(fmt.Sprintf(", %s: %s", key, zero))
		}
	}

	return result.String()
}

// typeArgZero renders the zero value of a struct's field of type t where `default` is not it, or may not be for some type
// argument of the generic function it is in; "" otherwise.
func (v *Visitor) typeArgZero(t types.Type) string {
	if _, isParam := types.Unalias(t).(*types.TypeParam); !isParam {
		if v.structHasPromotedEmbeds(t) {
			return "new(nil)"
		}

		if v.structZeroValueNeedsConstruction(t) {
			return "new()"
		}

		if array, isArray := types.Unalias(t).(*types.Array); isArray {
			return fmt.Sprintf("new(%s)", v.arrayZeroValueArgs(strconv.FormatInt(array.Len(), 10), array))
		}
	}

	if zero := v.constraintArrayZero(t); zero != "" {
		return zero
	}

	if typeArgMayHoldArray(t, 0) {
		return fmt.Sprintf("golib.GoTypeArgZero.Of<%s>()", v.getCSharpTypeName(t))
	}

	return ""
}

// zeroBuiltForEveryTypeArg reports whether the generated constructor builds the zero of an omitted field declared with
// type t, which it reads from the declaration alone: a fixed-size array, or a struct that holds one or an embed.
func (v *Visitor) zeroBuiltForEveryTypeArg(t types.Type, depth int) bool {
	t = types.Unalias(t)

	if named, isNamed := t.(*types.Named); isNamed {
		t = named.Origin()
	}

	switch underlying := t.Underlying().(type) {
	case *types.Array:
		return true
	case *types.Struct:
		if v.structHasPromotedEmbeds(t) {
			return true
		}

		for i := range underlying.NumFields() {
			field := underlying.Field(i)

			// Go's value types nest finitely, so the depth only guards against a malformed type.
			if field.Name() != "_" && depth < 32 && v.zeroBuiltForEveryTypeArg(field.Type(), depth+1) {
				return true
			}
		}
	}

	return false
}

// typeArgMayHoldArray reports whether t is a type parameter, or a struct that holds one by value, whose type argument can
// be a struct: only a struct's zero is one its constructor must build.
func typeArgMayHoldArray(t types.Type, depth int) bool {
	t = types.Unalias(t)

	if typeParam, isParam := t.(*types.TypeParam); isParam {
		iface, isIface := typeParam.Constraint().Underlying().(*types.Interface)

		return !isIface || typeSetMayHold(iface, 0, func(term types.Type) bool {
			_, isStruct := term.(*types.Struct)
			return isStruct
		})
	}

	if structType, isStruct := t.Underlying().(*types.Struct); isStruct && depth < 32 {
		for i := range structType.NumFields() {
			if structType.Field(i).Name() != "_" && typeArgMayHoldArray(structType.Field(i).Type(), depth+1) {
				return true
			}
		}
	}

	return false
}
