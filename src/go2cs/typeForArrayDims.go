// typeForArrayDims.go - Gbtc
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
)

// reflect.TypeFor[X]() AT A CONCRETE X HOLDING AN UNNAMED ARRAY: emitted as Go's own body.
//
// C# spells every Go `[N]E` as the one `array<E>`, so golib's reflect.TypeFor<T> builds its descriptor
// from a type that has no length in it, and refuses by name the first time anything reads one:
// `reflect.TypeFor[[4]int32]().Len()`, `reflect.New(reflect.TypeFor[[4]int32]())`, and the same through
// a pointer, slice, map value or channel. Go's own body is `TypeOf((*X)(nil)).Elem()`, and the
// converter already stamps a typed nil pointer with every array length along its pointee's element
// chain (nilPointeeDims, arrayDimsNilCargo.go). So the call site emits that body:
// `reflect.TypeOf(ж<array<int32>>.NilBoxOfDims(4L)).Elem()`. Nothing changes in golib and the exported
// TypeFor keeps its arity.
//
// SCOPE (COORD ruling 2026-12-07, queue item D): reflect.TypeFor only. internal/abi.TypeFor has no such
// call site in std, which is the only code that can import it. X must be concrete: a type parameter's
// dims are E's (generic forwarding), not the call site's. And X must hold an UNNAMED array the nil's
// walk reaches: a named array (`type quad [4]int32`) brings its own length, so `TypeFor[quad]` and
// every array-free X keep today's emission byte for byte. A map KEY's arrays ride the nil too, when the
// map is reached through pointers alone (`map[[2]int32]bool`, `*map[[3]byte]string`): emitted as
// `NilBoxOfKeyDims([2L])`. An unnamed array the walk cannot reach -- the key of a map under a slice,
// array, channel or another map, a struct field, a func signature -- keeps today's emission, which
// refuses by name.
// So does an unnamed array OF a named array (`[2]quad`): its typed nil would carry quad's length as
// well, and golib's reflect.New and Zero walk that cargo into quad and throw an exception recover()
// cannot see. A refusal by name is a correct answer; that is not.
//
// Census (go/types over Go 1.26.11 std with tests, all five flavours): 167 TypeFor instantiations,
// 0 of them in scope, so the std emission does not move. The behavioral tree holds three.

// typeForArrayDims returns the Go body's emission for a call of reflect.TypeFor whose type argument is
// in scope, or "" for every other call.
func (v *Visitor) typeForArrayDims(callExpr *ast.CallExpr) string {
	if len(callExpr.Args) != 0 {
		return ""
	}

	funIdent := getCallFunIdent(callExpr.Fun)

	if funIdent == nil {
		return ""
	}

	fn, isFunc := v.info.Uses[funIdent].(*types.Func)

	if !isFunc || fn.Name() != "TypeFor" || fn.Pkg() == nil || fn.Pkg().Path() != "reflect" {
		return ""
	}

	instance, ok := v.info.Instances[funIdent]

	if !ok || instance.TypeArgs == nil || instance.TypeArgs.Len() != 1 {
		return ""
	}

	typeArg := instance.TypeArgs.At(0)

	pointer := types.NewPointer(typeArg)
	nilBox := ""

	if typeForCarriesArrayDims(typeArg) {
		nilBox = v.nilArrayPtrValue(pointer, v.getCSharpTypeName(pointer))
	} else if !typeContainsTypeParams(typeArg) {
		// A channel with a direction, `reflect.TypeFor[chan<- int]()`, which `channel<T>` does not have either.
		nilBox = nilChanPtrValue(pointer, v.getCSharpTypeName(pointer))
	}

	if nilBox == "" {
		return ""
	}

	// The callee's own qualifier, so an aliased or in-package reflect spells TypeOf exactly as it
	// spells TypeFor.
	qualifier := ""

	if selector, isSelector := ast.Unparen(indexedCallee(callExpr.Fun)).(*ast.SelectorExpr); isSelector {
		qualifier = v.convExpr(selector.X, nil) + "."
	}

	return qualifier + "TypeOf(" + nilBox + ").Elem()"
}

// indexedCallee strips the explicit instantiation from a generic callee: `reflect.TypeFor[X]` is the
// selector `reflect.TypeFor`.
func indexedCallee(fun ast.Expr) ast.Expr {
	switch e := ast.Unparen(fun).(type) {
	case *ast.IndexExpr:
		return e.X
	case *ast.IndexListExpr:
		return e.X
	}

	return fun
}

// typeForCarriesArrayDims reports whether a TypeFor type argument is in scope: concrete, holding at
// least one UNNAMED array, every unnamed array in it on the element chain the nil's walk follows
// (array, slice, pointer, map value, channel element; nilPointeeDims) or on the key of a map reached
// through pointers alone (nilArrayPtrKeyDims), and no named array at the end of that chain.
func typeForCarriesArrayDims(t types.Type) bool {
	if typeContainsTypeParams(t) {
		return false
	}

	unnamed := false

	// A map KEY's arrays ride the nil's key cargo (nilArrayPtrKeyDims), which reaches only the first map, and
	// only through pointers: the emitted nil is a pointer to X, so X itself counts as reached.
	throughPointers := true

	for range 64 {
		t = types.Unalias(t)

		switch e := t.(type) {
		case *types.Array:
			unnamed = true
			throughPointers = false
			t = e.Elem()
		case *types.Slice:
			throughPointers = false
			t = e.Elem()
		case *types.Pointer:
			t = e.Elem()
		case *types.Chan:
			throughPointers = false
			t = e.Elem()
		case *types.Map:
			if typeHoldsUnnamedArray(e.Key(), 0) {
				if !throughPointers || !arrayChainFullyCarried(e.Key()) {
					return false
				}

				unnamed = true
			}

			throughPointers = false
			t = e.Elem()
		default:
			// An unnamed array whose chain reaches a NAMED array ([2]quad, [2]*quad) stays out: its
			// typed nil would carry the named element's length too, and golib's reflect.New and Zero
			// follow that cargo into the named element and die uncatchably (MakeSizedArray), where
			// today's TypeFor refuses by name (COORD ruling (a), 2026-12-07).
			if isNamedArrayType(t) {
				return false
			}

			// The chain ends at a named type (whose own declaration answers for it) or at anything
			// else; an unnamed array beyond that point is one the nil cannot carry.
			return unnamed && !typeHoldsUnnamedArray(t, 0)
		}
	}

	return false
}

// isNamedArrayType reports whether t is a defined type whose underlying type is an array.
func isNamedArrayType(t types.Type) bool {
	named, isNamed := types.Unalias(t).(*types.Named)

	if !isNamed {
		return false
	}

	_, isArray := named.Underlying().(*types.Array)

	return isArray
}

// typeHoldsUnnamedArray reports whether an unnamed array appears anywhere in t outside a named type:
// along its element chain, a map key, a struct field or a func signature.
func typeHoldsUnnamedArray(t types.Type, depth int) bool {
	if depth > 32 {
		return false
	}

	switch e := types.Unalias(t).(type) {
	case *types.Array:
		return true
	case *types.Slice:
		return typeHoldsUnnamedArray(e.Elem(), depth+1)
	case *types.Pointer:
		return typeHoldsUnnamedArray(e.Elem(), depth+1)
	case *types.Chan:
		return typeHoldsUnnamedArray(e.Elem(), depth+1)
	case *types.Map:
		return typeHoldsUnnamedArray(e.Key(), depth+1) || typeHoldsUnnamedArray(e.Elem(), depth+1)
	case *types.Struct:
		for i := range e.NumFields() {
			if typeHoldsUnnamedArray(e.Field(i).Type(), depth+1) {
				return true
			}
		}
	case *types.Signature:
		for _, tuple := range []*types.Tuple{e.Params(), e.Results()} {
			for i := range tuple.Len() {
				if typeHoldsUnnamedArray(tuple.At(i).Type(), depth+1) {
					return true
				}
			}
		}
	}

	return false
}
