// sliceTypeParamConversion.go - Gbtc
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

// A conversion to or from a type parameter whose core type is a slice, `T(s)` or `string(t)` with T ~[]byte. C# has no
// cast from or to a type parameter (CS0030), and golib's `@string` constructor takes no ISlice<byte> (CS1503). The
// parameter's constraint carries what both directions need:
//   - from T, golib's sharing constructor reads it as its core slice: `new slice<byte>(t)`;
//   - to T, the static Wrap (golib's ISliceWrap<T, E>) gives a slice the type T over the same elements: `T.Wrap(b)`.
//
// The string step in between, where there is one, is the one a slice of the core type takes (stringSliceConversions.go).

// sliceTypeParamConversion renders callExpr, a conversion of arg, when its target or its operand is such a type
// parameter. expr is the rendered operand. ok is false for every other conversion.
func (v *Visitor) sliceTypeParamConversion(callExpr *ast.CallExpr, arg ast.Expr, expr string) (string, bool) {
	target, source := types.Unalias(v.info.TypeOf(callExpr)), types.Unalias(v.info.TypeOf(arg))

	if target == nil || source == nil {
		return "", false
	}

	// The operand as its core slice.
	sourceTP, isSourceTP := source.(*types.TypeParam)

	if isSourceTP {
		core := typeParamSliceCore(sourceTP)

		if core == nil || !termsShareCore(sourceTP, core) {
			return "", false
		}

		source, expr = core, fmt.Sprintf("new %s(%s)", v.getCSharpTypeName(core), expr)
	}

	if targetTP, ok := target.(*types.TypeParam); ok {
		core := typeParamSliceCore(targetTP)

		if core == nil || !termsShareCore(targetTP, core) {
			return "", false
		}

		wrap := v.getCSharpTypeName(targetTP) + ".Wrap"

		if isStringTyped(source) && isByteOrRuneSlice(core) {
			_, isLiteral := ast.Unparen(arg).(*ast.BasicLit)

			if tv, ok := v.info.Types[arg]; ok && tv.Value != nil && !isLiteral {
				// A constant may render as a `"…"u8` span; a literal takes its own `(@string)` below.
				return fmt.Sprintf("%s(%s)", wrap, v.stringToByteSliceConversion(core, arg, fmt.Sprintf("(@string)%s", parenthesizedOperand(expr)))), true
			}

			return fmt.Sprintf("%s(%s)", wrap, v.stringToByteSliceConversion(core, arg, expr)), true
		}

		if _, isSlice := source.Underlying().(*types.Slice); !isSlice {
			return "", false
		}

		if _, isNamed := source.(*types.Named); isNamed {
			expr = castOf(v.getCSharpTypeName(core), expr)
		}

		return fmt.Sprintf("%s(%s)", wrap, expr), true
	}

	if !isSourceTP {
		return "", false
	}

	targetName := v.getCSharpTypeName(target)
	core := source.(*types.Slice)

	switch under := target.Underlying().(type) {
	case *types.Basic:
		if under.Info()&types.IsString == 0 || !isByteOrRuneSlice(core) {
			return "", false
		}

		converted, projected := v.byteSliceToStringConversion(core, expr)

		if !projected {
			converted = fmt.Sprintf("((@string)%s)", expr)
		}

		if _, isNamed := target.(*types.Named); isNamed {
			// `((@string)X)` becomes `((Target)(@string)X)`.
			converted = fmt.Sprintf("((%s)%s)", targetName, converted[1:len(converted)-1])
		}

		return converted, true
	case *types.Slice:
		if _, isNamed := target.(*types.Named); isNamed {
			return fmt.Sprintf("((%s)%s)", targetName, expr), true
		}

		return expr, true
	}

	return "", false
}

// termsShareCore reports whether every term of tp's constraint has the one underlying type core: `~[]byte | ~[]rune`
// has none, and no single slice reads it.
func termsShareCore(tp *types.TypeParam, core types.Type) bool {
	for _, term := range typeParamTermTypes(tp) {
		if !types.Identical(term.Underlying(), core) {
			return false
		}
	}

	return true
}
