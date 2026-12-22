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

// sliceArrayRead says how the array of a conversion `(*[N]T)(s)`, s a slice, is read where the conversion stands. The
// pointer's own form, `Ꮡ(array<byte>.Alias(b, 8))`, shares the slice's storage and needs a T[] behind it, which a slice
// made by unsafe.Slice over a value of another type does not have. It stays for every use that writes or addresses the
// array, sliceArrayNotRead; the other two read any slice.
type sliceArrayRead int

const (
	sliceArrayNotRead sliceArrayRead = iota

	// `*(*[8]byte)(b)` used for its value is Go's spelling of `[8]byte(b)` before Go 1.20: `new array<byte>(b, 8)`.
	sliceArrayCopied

	// `(*[8]byte)(b)[i]`, or a method with a value receiver, reads a part and copies no array:
	// `array<byte>.Read(b, 8)[i]`.
	sliceArrayReadInPlace
)

// packageSliceArrayReads holds each conversion of a slice to an array pointer whose array is only read.
var packageSliceArrayReads map[*ast.CallExpr]sliceArrayRead

// collectSliceArrayReads is the package pre-pass: where a conversion stands is a fact of its ancestors, which the
// emission visitor does not see.
func collectSliceArrayReads(files []FileEntry, info *types.Info) {
	packageSliceArrayReads = map[*ast.CallExpr]sliceArrayRead{}

	for _, fileEntry := range files {
		var stack []ast.Node

		ast.Inspect(fileEntry.file, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}

			if call, ok := n.(*ast.CallExpr); ok && isSliceToArrayPointerConversion(call, info) {
				if read := sliceArrayReadAt(call, stack, info); read != sliceArrayNotRead {
					packageSliceArrayReads[call] = read
				}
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

// sliceArrayReadAt answers how the array call points to is read. It climbs from the conversion through the dereference, the
// indexes and the fields that name a part of the array to the expression that uses the array or the part, and answers
// sliceArrayNotRead when that writes or addresses it.
func sliceArrayReadAt(call *ast.CallExpr, ancestors []ast.Node, info *types.Info) sliceArrayRead {
	var expr ast.Expr = call
	read := sliceArrayNotRead

	for at := len(ancestors) - 1; at >= 0; at-- {
		switch parent := ancestors[at].(type) {
		case *ast.ParenExpr:
			expr = parent
			continue
		case *ast.StarExpr:
			if read != sliceArrayNotRead {
				return read
			}

			expr, read = parent, sliceArrayCopied

			continue
		case *ast.IndexExpr:
			if parent.X == expr && (read == sliceArrayNotRead || typeIsArrayValue(info.TypeOf(expr))) {
				// Go reads the element after the index is evaluated, so a call in the index may write it first.
				if exprHoldsCallOrReceive(parent.Index, info) {
					return sliceArrayNotRead
				}

				expr, read = parent, sliceArrayReadInPlace

				continue
			}
		case *ast.SelectorExpr:
			selection, isSelection := info.Selections[parent]

			if !isSelection {
				return sliceArrayNotRead
			}

			if selection.Kind() == types.FieldVal {
				if _, isStruct := info.TypeOf(expr).Underlying().(*types.Struct); isStruct && !selection.Indirect() {
					expr = parent
					continue
				}

				return read
			}

			// A method with a value receiver reads the array or the part it is called on, `(*tag)(b).first()` too. One
			// with a pointer receiver takes its address.
			signature := selection.Obj().Type().(*types.Signature)

			if !isPointerType(signature.Recv().Type()) || read != sliceArrayNotRead && isPointerType(info.TypeOf(expr)) {
				return sliceArrayReadInPlace
			}

			return sliceArrayNotRead
		case *ast.SliceExpr:
			if parent.X == expr && typeIsArrayValue(info.TypeOf(expr)) {
				return sliceArrayNotRead
			}
		case *ast.UnaryExpr:
			if parent.Op == token.AND {
				return sliceArrayNotRead
			}
		case *ast.IncDecStmt:
			return sliceArrayNotRead
		case *ast.AssignStmt:
			for _, lhs := range parent.Lhs {
				if lhs == expr {
					return sliceArrayNotRead
				}
			}
		case *ast.RangeStmt:
			if parent.X != expr {
				return sliceArrayNotRead
			}

			// An index-only range evaluates no array.
			if typeIsArrayValue(info.TypeOf(expr)) && !rangeReadsValues(parent) && !exprHoldsCallOrReceive(expr, info) {
				return sliceArrayNotRead
			}
		case *ast.CallExpr:
			// len and cap of an array are its type's.
			if tv, ok := info.Types[parent]; ok && tv.Value != nil {
				return sliceArrayNotRead
			}
		}

		return read
	}

	return sliceArrayNotRead
}

func isPointerType(t types.Type) bool {
	_, isPointer := t.Underlying().(*types.Pointer)

	return isPointer
}

// sliceArrayReadOf answers the marked conversion expr is, parentheses aside.
func sliceArrayReadOf(expr ast.Expr) (*ast.CallExpr, bool) {
	call, isCall := ast.Unparen(expr).(*ast.CallExpr)

	return call, isCall && packageSliceArrayReads[call] != sliceArrayNotRead
}

// sliceArrayReadIsOwnCopy reports whether expr is a dereference rendered as the copy, which a clone adds nothing to.
func sliceArrayReadIsOwnCopy(expr ast.Expr) bool {
	star, isStar := ast.Unparen(expr).(*ast.StarExpr)

	if !isStar {
		return false
	}

	call, isRead := sliceArrayReadOf(star.X)

	return isRead && packageSliceArrayReads[call] == sliceArrayCopied
}

// derefReceiver dereferences the rendering of a pointer a method value copies its receiver from. A slice's array that is
// only read renders as the array, which has no pointer to go through.
func derefReceiver(receiver ast.Expr, rendered string) string {
	if _, isRead := sliceArrayReadOf(receiver); isRead {
		return rendered
	}

	return PointerDerefOp + rendered
}

// sliceArrayReadEmission renders the array of a conversion that is only read, `(*A)(s)`: a copy where Go copies the array,
// and otherwise golib's Read, which shares the slice's storage where it can.
func (v *Visitor) sliceArrayReadEmission(read sliceArrayRead, source ast.Expr, target types.Type) string {
	if read == sliceArrayCopied {
		return v.sliceToArray("new array<%s>", source, target)
	}

	return v.sliceToArray("array<%s>.Read", source, target)
}

// sliceToArray renders one of golib's slice-to-array entries, whose name holds the element type: the first N elements of
// source as target, or Go's panic when source is shorter.
func (v *Visitor) sliceToArray(entry string, source ast.Expr, target types.Type) string {
	arr := target.Underlying().(*types.Array)
	elemName := convertToCSTypeName(v.getAliasQualifiedTypeName(arr.Elem(), false))
	converted := fmt.Sprintf("%s(%s, %d)", fmt.Sprintf(entry, elemName), v.convExpr(source, nil), arr.Len())

	if definedName, ok := v.definedArrayTargetName(target); ok {
		return fmt.Sprintf("((%s)%s)", definedName, converted)
	}

	return converted
}
