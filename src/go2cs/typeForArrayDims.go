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
// call site in std, which is the only code that can import it. X must be concrete: a type parameter's lengths
// arrive in its array-dims companion (arrayDimsCompanion.go), not at the call site. And X must reach an UNNAMED array: a
// named array (`type quad [4]int32`) brings its own length, so `TypeFor[quad]` and every array-free X keep today's
// emission byte for byte. The first map KEY on the way rides the nil too (`map[[2]int32]bool`, `[]map[[3]byte]string`):
// `NilBoxOfKeyDims([2L])`.
//
// X follows the VALUES of the type. A literal and a make record the lengths on the element chain and on the first map's
// key (withMapDims, withSliceElemDims, chanCargoExpr), so TypeFor does wherever they do, also where a further length in X
// is on neither (`map[[3]int]map[[2]byte]string`, `[2]quad`): TypeFor and TypeOf know the same lengths and are one
// reflect.Type (J344, J348), and the further one refuses by name from both. An array on neither (a struct field, a func
// signature, the key of a second map) keeps today's emission, which refuses by name.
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

	if !typeContainsTypeParams(typeArg) {
		// A channel with a direction, `reflect.TypeFor[chan<- int]()`, which `channel<T>` does not have either. Its cargo
		// carries the lengths below it as well.
		nilBox = nilChanPtrValue(pointer, v.getCSharpTypeName(pointer))
	}

	if nilBox == "" && typeForCarriesArrayDims(typeArg) {
		nilBox = v.nilArrayPtrValue(pointer, v.getCSharpTypeName(pointer))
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

// typeForCarriesArrayDims reports whether a TypeFor type argument is in scope: concrete, and with an UNNAMED array on
// its element chain (array, slice, pointer, map value, channel element; nilPointeeDims) or on the key of the first map
// that chain reaches (nilArrayPtrKeyDims). Those are the lengths a value of the type records where it is made.
func typeForCarriesArrayDims(t types.Type) bool {
	return !typeContainsTypeParams(t) && (reachesUnnamedArray(t) || len(chainMapKeyDims(t)) > 0)
}
