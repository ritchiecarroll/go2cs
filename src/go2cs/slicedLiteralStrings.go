// slicedLiteralStrings.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/token"
	"go/types"
)

// markSlicedLiteralStrings marks the sliced string literals that render as an `@string`, `(@string)"abc"u8[1..]`,
// instead of the bare span `"abc"u8[1..]`. A sliced literal is a ReadOnlySpan<byte>, which C# converts to @string by
// itself wherever the slot is typed @string, so an assignment, a `string` parameter, a field or a comparison keeps the
// span. These slots cannot take one:
//
//   - an interface: a span cannot be boxed (CS0029, CS1503). Go's value there is a string;
//   - an inferred type argument, a deferred call's or a `go` call's argument and an operand of `min` or `max` among them:
//     C# would infer the span, which a type argument cannot be (CS9244). The elements of a tuple, which several results
//     or a parallel assignment render as, are type arguments too;
//   - a `[]rune` conversion, which golib defines from an @string (CS1503);
//   - a range operand: a span yields bytes, where Go's range over a string yields runes (CS8130).
//
// A switch tag is the last such slot, and writes its own cast, because a whole literal needs one there too
// (switchTagString).
//
// Only the outermost slice of `"abcdef"[1:][2:]` is marked. The marks are read from the file's own syntax before
// anything converts, as markTargetedSliceLiterals reads its own.
func (v *Visitor) markSlicedLiteralStrings(file *ast.File) {
	var stack []ast.Node

	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		if sliceExpr, ok := n.(*ast.SliceExpr); ok && exprIsSlicedStringLiteral(sliceExpr) && v.slotNeedsString(sliceExpr, stack) {
			if v.slicedLiteralStrings == nil {
				v.slicedLiteralStrings = map[*ast.SliceExpr]bool{}
			}

			v.slicedLiteralStrings[sliceExpr] = true
		}

		stack = append(stack, n)
		return true
	})
}

// slotNeedsString reports whether expr, a string-typed expression that renders as a span, sits in a slot that takes no
// span (markSlicedLiteralStrings). stack holds its ancestors, outermost first.
func (v *Visitor) slotNeedsString(expr ast.Expr, stack []ast.Node) bool {
	// The expression itself, or the parenthesized expression that stands for it in its parent.
	var child ast.Node = expr
	i := len(stack) - 1

	for i >= 0 {
		if _, isParen := stack[i].(*ast.ParenExpr); !isParen {
			break
		}

		child = stack[i]
		i--
	}

	if i < 0 {
		return false
	}

	ancestors := stack[:i]

	switch parent := stack[i].(type) {
	case *ast.RangeStmt:
		return parent.X == child
	case *ast.CaseClause:
		// The clause's switch is two up, past its body block.
		if len(ancestors) > 1 {
			if switchStmt, ok := ancestors[len(ancestors)-2].(*ast.SwitchStmt); ok && switchStmt.Tag != nil {
				return isEmptyInterfaceTarget(v.info.TypeOf(switchStmt.Tag))
			}
		}
	case *ast.AssignStmt:
		if len(parent.Rhs) > 1 {
			return true
		}

		if parent.Tok == token.ASSIGN && len(parent.Lhs) == len(parent.Rhs) {
			return isEmptyInterfaceTarget(v.info.TypeOf(parent.Lhs[0]))
		}
	case *ast.ValueSpec:
		return parent.Type != nil && isEmptyInterfaceTarget(v.info.TypeOf(parent.Type))
	case *ast.ReturnStmt:
		return len(parent.Results) > 1 || isEmptyInterfaceTarget(v.singleResultType(ancestors))
	case *ast.SendStmt:
		if channel := typeChanCore(v.info.TypeOf(parent.Chan)); channel != nil && parent.Value == child {
			return isEmptyInterfaceTarget(channel.Elem())
		}
	case *ast.BinaryExpr:
		other := parent.X

		if other == child {
			other = parent.Y
		}

		return isComparisonOperator(parent.Op) && isEmptyInterfaceTarget(v.info.TypeOf(other))
	case *ast.IndexExpr:
		if t := v.info.TypeOf(parent.X); t != nil && parent.Index == child {
			if mapType, ok := t.Underlying().(*types.Map); ok {
				return isEmptyInterfaceTarget(mapType.Key())
			}
		}
	case *ast.CompositeLit:
		return isEmptyInterfaceTarget(compositeElementType(v.compositeLitValueType(parent), parent, child, nil))
	case *ast.KeyValueExpr:
		if len(ancestors) > 0 {
			if outer, ok := ancestors[len(ancestors)-1].(*ast.CompositeLit); ok {
				return isEmptyInterfaceTarget(compositeElementType(v.compositeLitValueType(outer), outer, child, parent))
			}
		}
	case *ast.CallExpr:
		return v.callArgumentNeedsString(parent, child, ancestors)
	}

	return false
}

// compositeLitValueType is the type a composite literal builds, through the pointer go/types records for an element
// whose `&T` its outer literal elides (`[]*T{{"a"}}`).
func (v *Visitor) compositeLitValueType(lit *ast.CompositeLit) types.Type {
	t := v.info.TypeOf(lit)

	if t == nil {
		return nil
	}

	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		return pointer.Elem()
	}

	return t
}

// singleResultType is the type of the one result of the function that a return statement with these ancestors returns
// from.
func (v *Visitor) singleResultType(ancestors []ast.Node) types.Type {
	for j := len(ancestors) - 1; j >= 0; j-- {
		var signature *types.Signature

		switch fn := ancestors[j].(type) {
		case *ast.FuncLit:
			signature, _ = v.info.TypeOf(fn).(*types.Signature)
		case *ast.FuncDecl:
			if obj, ok := v.info.Defs[fn.Name].(*types.Func); ok {
				signature = obj.Signature()
			}
		default:
			continue
		}

		if signature != nil && signature.Results().Len() == 1 {
			return signature.Results().At(0).Type()
		}

		return nil
	}

	return nil
}

func (v *Visitor) callArgumentNeedsString(call *ast.CallExpr, arg ast.Node, ancestors []ast.Node) bool {
	index := -1

	for j, a := range call.Args {
		if a == arg {
			index = j
		}
	}

	// `append(b, "abc"[1:]...)` spreads the span's own bytes.
	if index < 0 || call.Ellipsis.IsValid() {
		return false
	}

	if tv, ok := v.info.Types[call.Fun]; ok && tv.IsType() {
		if slice, ok := tv.Type.Underlying().(*types.Slice); ok {
			elem, ok := slice.Elem().Underlying().(*types.Basic)
			return ok && elem.Kind() == types.Int32
		}

		return isEmptyInterfaceTarget(tv.Type)
	}

	// A deferred or `go` call's arguments are evaluated into locals before the call, whose types C# infers.
	if len(ancestors) > 0 {
		switch ancestors[len(ancestors)-1].(type) {
		case *ast.DeferStmt, *ast.GoStmt:
			return true
		}
	}

	fun := ast.Unparen(call.Fun)

	if ident, ok := fun.(*ast.Ident); ok {
		if builtin, isBuiltin := v.info.Uses[ident].(*types.Builtin); isBuiltin {
			switch builtin.Name() {
			case "panic", "print", "println", "min", "max":
				return true
			case "append":
				if slice, ok := v.info.TypeOf(call).Underlying().(*types.Slice); ok {
					return isEmptyInterfaceTarget(slice.Elem())
				}
			case "delete":
				if mapType, ok := v.info.TypeOf(call.Args[0]).Underlying().(*types.Map); ok {
					return isEmptyInterfaceTarget(mapType.Key())
				}
			}

			return false
		}
	}

	signature, ok := v.info.TypeOf(call.Fun).(*types.Signature)

	if !ok {
		return false
	}

	if isEmptyInterfaceTarget(callParamType(signature, index)) {
		return true
	}

	// An argument C# infers a type argument from. An explicit instantiation (`id[string]("abc"[1:])`) names the type
	// itself, and so does a generic type for its methods, so C# converts the span there.
	var callee types.Object

	switch f := fun.(type) {
	case *ast.Ident:
		callee = v.info.Uses[f]
	case *ast.SelectorExpr:
		callee = v.info.Uses[f.Sel]
	}

	if fn, ok := callee.(*types.Func); ok && fn.Origin().Signature().TypeParams().Len() > 0 {
		_, isTypeParam := types.Unalias(callParamType(fn.Origin().Signature(), index)).(*types.TypeParam)
		return isTypeParam
	}

	return false
}

// callParamType is the type of the parameter that a call's argument at index fills: the element type for an argument
// of the variadic parameter, passed without `...`. nil when there is none.
func callParamType(signature *types.Signature, index int) types.Type {
	params := signature.Params()

	if signature.Variadic() && index >= params.Len()-1 {
		if slice, ok := params.At(params.Len() - 1).Type().(*types.Slice); ok {
			return slice.Elem()
		}

		return nil
	}

	if index >= params.Len() {
		return nil
	}

	return params.At(index).Type()
}
