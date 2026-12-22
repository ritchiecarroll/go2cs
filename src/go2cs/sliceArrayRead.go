// sliceArrayRead.go - Gbtc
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
	"go/token"
	"go/types"
)

// packageSliceArrayReads marks each conversion of a slice to an array pointer whose array is only read where it is
// written: `*(*[8]byte)(b)` used for its value, Go's spelling of `[8]byte(b)` before Go 1.20, and `(*[8]byte)(b)[0]`.
// Both render the copy `[8]byte(b)` renders, `new array<byte>(b, 8)`, which reads any slice. The pointer's own form,
// `Ꮡ(array<byte>.Alias(b, 8))`, shares the slice's storage and needs a T[] behind it, which a slice made by unsafe.Slice
// over a value of another type does not have. It stays for every use that writes or addresses the array.
var packageSliceArrayReads map[*ast.CallExpr]bool

// collectSliceArrayReads is the package pre-pass: where a conversion stands is a fact of its ancestors, which the
// emission visitor does not see.
func collectSliceArrayReads(files []FileEntry, info *types.Info) {
	packageSliceArrayReads = map[*ast.CallExpr]bool{}

	for _, fileEntry := range files {
		var stack []ast.Node

		ast.Inspect(fileEntry.file, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}

			if call, ok := n.(*ast.CallExpr); ok && isSliceToArrayPointerConversion(call, info) && arrayIsOnlyRead(call, stack, info) {
				packageSliceArrayReads[call] = true
			}

			stack = append(stack, n)

			return true
		})
	}
}

// isSliceToArrayPointerConversion reports whether call is `(*A)(s)`, s a slice and A an array type of at least one
// element. A nil slice converts to a nil `*[0]T`, whose dereference panics where `[0]T(s)` does not, so a zero length
// keeps the pointer.
func isSliceToArrayPointerConversion(call *ast.CallExpr, info *types.Info) bool {
	if tv, ok := info.Types[call.Fun]; !ok || !tv.IsType() || len(call.Args) != 1 {
		return false
	}

	ptr, isPointer := types.Unalias(info.TypeOf(call)).(*types.Pointer)

	if !isPointer {
		return false
	}

	arr, isArray := ptr.Elem().Underlying().(*types.Array)

	if !isArray || arr.Len() == 0 {
		return false
	}

	source := info.TypeOf(call.Args[0])

	if source == nil {
		return false
	}

	_, isSlice := source.Underlying().(*types.Slice)

	return isSlice
}

// arrayIsOnlyRead reports whether the array call points to is copied or indexed where it stands, and what is reached
// that way is neither written nor addressed. It climbs from the conversion through the dereference, the indexes and the
// fields that name a part of the array to the expression that uses the part.
func arrayIsOnlyRead(call *ast.CallExpr, ancestors []ast.Node, info *types.Info) bool {
	var expr ast.Expr = call
	reached := false

	for at := len(ancestors) - 1; at >= 0; at-- {
		switch parent := ancestors[at].(type) {
		case *ast.ParenExpr:
			expr = parent
			continue
		case *ast.StarExpr:
			if reached {
				return true
			}

			expr, reached = parent, true

			continue
		case *ast.IndexExpr:
			if parent.X == expr && (!reached || typeIsArrayValue(info.TypeOf(expr))) {
				// Go reads the element after the index is evaluated, so a call in the index may write it first.
				if exprHoldsCallOrReceive(parent.Index, info) {
					return false
				}

				expr, reached = parent, true

				continue
			}
		case *ast.SelectorExpr:
			selection, isSelection := info.Selections[parent]

			if !isSelection {
				return false
			}

			if selection.Kind() == types.FieldVal {
				if _, isStruct := info.TypeOf(expr).Underlying().(*types.Struct); isStruct && !selection.Indirect() {
					expr = parent
					continue
				}

				return true
			}

			// A method with a value receiver copies the array or the part it is called on, `(*tag)(b).first()` too. One
			// with a pointer receiver takes its address.
			signature := selection.Obj().Type().(*types.Signature)

			return !isPointerType(signature.Recv().Type()) || reached && isPointerType(info.TypeOf(expr))
		case *ast.SliceExpr:
			return reached && !(parent.X == expr && typeIsArrayValue(info.TypeOf(expr)))
		case *ast.UnaryExpr:
			return reached && parent.Op != token.AND
		case *ast.IncDecStmt:
			return false
		case *ast.AssignStmt:
			for _, lhs := range parent.Lhs {
				if lhs == expr {
					return false
				}
			}
		case *ast.RangeStmt:
			if parent.X != expr {
				return false
			}

			// An index-only range evaluates no array.
			if typeIsArrayValue(info.TypeOf(expr)) && !rangeReadsValues(parent) && !exprHoldsCallOrReceive(expr, info) {
				return false
			}
		case *ast.CallExpr:
			// len and cap of an array are its type's.
			if tv, ok := info.Types[parent]; ok && tv.Value != nil {
				return false
			}
		}

		return reached
	}

	return false
}

func isPointerType(t types.Type) bool {
	_, isPointer := t.Underlying().(*types.Pointer)

	return isPointer
}

// sliceArrayReadOf answers the marked conversion expr is, parentheses aside.
func sliceArrayReadOf(expr ast.Expr) (*ast.CallExpr, bool) {
	call, isCall := ast.Unparen(expr).(*ast.CallExpr)

	return call, isCall && packageSliceArrayReads[call]
}

// sliceArrayReadIsOwnCopy reports whether expr is a dereference rendered as the copy, which a clone adds nothing to.
func sliceArrayReadIsOwnCopy(expr ast.Expr) bool {
	star, isStar := ast.Unparen(expr).(*ast.StarExpr)

	if !isStar {
		return false
	}

	_, isRead := sliceArrayReadOf(star.X)

	return isRead
}

// derefReceiver dereferences the rendering of a pointer a method value copies its receiver from. A slice's array that is
// only read renders as the array, which has no pointer to go through.
func derefReceiver(receiver ast.Expr, rendered string) string {
	if _, isRead := sliceArrayReadOf(receiver); isRead {
		return rendered
	}

	return PointerDerefOp + rendered
}

// sliceToArrayCopy renders Go's `A(s)`: the first N elements of s in a new array, or Go's panic when s is shorter.
func (v *Visitor) sliceToArrayCopy(source ast.Expr, target types.Type) string {
	arr := target.Underlying().(*types.Array)
	elemName := convertToCSTypeName(v.getAliasQualifiedTypeName(arr.Elem(), false))
	copied := fmt.Sprintf("new array<%s>(%s, %d)", elemName, v.convExpr(source, nil), arr.Len())

	if definedName, ok := v.definedArrayTargetName(target); ok {
		return fmt.Sprintf("((%s)%s)", definedName, copied)
	}

	return copied
}
