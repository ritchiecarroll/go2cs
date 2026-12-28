// arrayTypeParamConversion.go - Gbtc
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
)

// A conversion to or from a type parameter whose core type is an array, `T(a)` or `[4]byte(t)` with T ~[4]byte (issue 153),
// and one of a slice type parameter to an array, `[4]byte(s)` with S ~[]byte. C# has no cast from or to a type parameter
// (CS0030, CS1503). Both directions go through what golib has:
//   - from T, its IArray<byte> constraint gives the elements, copied: `t.ToSpan().ToArray().array(4)`. The length is the
//     constraint's, since a zero T made from the type alone can have none (arrayTypeArgZero.go): it gives Go's zeros here;
//   - to T, ArrayToType<T, byte>, which an array literal of T takes too (typeParamCompositeLit.go).
//
// An array is a value, so a copy here is what Go makes; elements that hold arrays are copied by the statement that stores the
// result, as for any array.

// arrayFromTypeParam reports whether source is a type parameter whose core type, an array or a slice, converts to target.
func arrayFromTypeParam(target *types.Array, source types.Type) bool {
	typeParam, ok := types.Unalias(source).(*types.TypeParam)

	if !ok {
		return false
	}

	if core := typeParamArrayCore(typeParam); core != nil {
		return types.Identical(core, target)
	}

	core := typeParamSliceCore(typeParam)

	return core != nil && termsShareCore(typeParam, core) && types.Identical(core.Elem(), target.Elem())
}

// arrayTypeParamConversion renders callExpr, a conversion of arg to an array, when its target or its operand is such a type
// parameter. expr is the rendered operand. ok is false for every other conversion.
func (v *Visitor) arrayTypeParamConversion(callExpr *ast.CallExpr, arg ast.Expr, expr string) (string, bool) {
	target, source := types.Unalias(v.info.TypeOf(callExpr)), types.Unalias(v.info.TypeOf(arg))

	if target == nil || source == nil || types.Identical(target, source) {
		return "", false
	}

	targetTP, isTargetTP := target.(*types.TypeParam)
	_, isSourceTP := source.(*types.TypeParam)

	if !isTargetTP && !isSourceTP {
		return "", false
	}

	core, _ := compositeCoreType(target).(*types.Array)

	if core == nil {
		return "", false
	}

	coreName := v.getCSharpTypeName(core)

	// The operand as an array of the core type.
	switch under := compositeCoreType(source).(type) {
	case *types.Array:
		if isSourceTP {
			expr = fmt.Sprintf("%s.ToSpan().ToArray().array(%s)", postfixOperand(expr), v.arrayZeroValueArgs(strconv.FormatInt(core.Len(), 10), core))
		} else if _, isNamed := source.(*types.Named); isNamed {
			expr = castOf(coreName, expr)
		}
	case *types.Slice:
		// Go's slice to array conversion, which panics where the slice is too short.
		if isSourceTP {
			expr = fmt.Sprintf("new %s(%s)", v.getCSharpTypeName(under), expr)
		} else if _, isNamed := source.(*types.Named); isNamed {
			expr = castOf(v.getCSharpTypeName(under), expr)
		}

		expr = fmt.Sprintf("new %s(%s, %d)", coreName, expr, core.Len())
	default:
		return "", false
	}

	if isTargetTP {
		return fmt.Sprintf("builtin.ArrayToType<%s, %s>(%s)", v.getCSharpTypeName(targetTP), v.getCSharpTypeName(core.Elem()), expr), true
	}

	if _, isNamed := target.(*types.Named); isNamed {
		return fmt.Sprintf("((%s)%s)", v.getCSharpTypeName(target), expr), true
	}

	return expr, true
}
