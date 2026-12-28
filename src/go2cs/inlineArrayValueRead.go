// inlineArrayValueRead.go - Gbtc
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

// AN INLINE ARRAY READ AS A VALUE
//
// `d := x.f`, with f an array field of a struct ANOTHER package lays out inline (windows.GUID's Data4), reads a Go
// [N]T value: a copy, which is an array<T> everywhere but in that struct. The declaring package keeps its own such
// struct out of the admission when it reads an array whole (GO2CS2009); an importer has no such choice, and its reads
// were `x.f.Clone()`, or the bare member handed to an array<T> slot, neither of which C# compiles. Each such read is
// now the member's deep array<T> copy, `x.f.ΔCopy()` (inlineArrayBoxCopy), whatever takes the value: a variable, an
// argument, a result, an element, a map key, a channel, an interface.
//
// What is NOT a value read keeps the member: its element, slice, address, range, len and cap; a store into it; and a
// comparison with an array literal or with another inline array, which the member's own == does.

// inlineArrayValueRead answers the array type of expr when it reads an inline array as a value.
func (v *Visitor) inlineArrayValueRead(expr ast.Expr) (*types.Array, bool) {
	switch expr.(type) {
	case *ast.SelectorExpr, *ast.IndexExpr:
	default:
		return nil, false
	}

	if packageInlineAdmission == nil || v.astFile == nil {
		return nil, false
	}

	if v.inlineArrayValueReads == nil {
		v.inlineArrayValueReads = v.collectInlineArrayValueReads()
	}

	array := v.inlineArrayValueReads[expr]
	return array, array != nil
}

// inlineArrayReadAsValue reports whether expr reads an inline array as a value (inlineArrayValueRead).
func (v *Visitor) inlineArrayReadAsValue(expr ast.Expr) bool {
	_, isValue := v.inlineArrayValueRead(ast.Unparen(expr))
	return isValue
}

// inlineArrayReadIsOwnCopy reports whether the C# value of expr shares nothing with the inline array it reads: the
// array<T> copy of a value read, or the member that fills the same field of a struct literal, a C# value itself.
func (v *Visitor) inlineArrayReadIsOwnCopy(expr ast.Expr) bool {
	if v.inlineArrayReadAsValue(expr) {
		return true
	}

	_, fillsMember := v.inlineArrayValueReads[ast.Unparen(expr)]
	return fillsMember
}

// collectInlineArrayValueReads finds the file's inline arrays that are read as values.
func (v *Visitor) collectInlineArrayValueReads() map[ast.Expr]*types.Array {
	reads := map[ast.Expr]*types.Array{}

	// kept holds the operands that stay the member. A parent is visited before its operands, so it is filled in time.
	kept := map[ast.Expr]bool{}
	keep := func(expr ast.Expr) { kept[ast.Unparen(expr)] = true }

	// comparesAsMember reports whether the member's own == takes the operand: an array literal, which is then written
	// as the member's constructor, or another inline array.
	comparesAsMember := func(expr ast.Expr) bool {
		_, isLiteral := ast.Unparen(expr).(*ast.CompositeLit)
		return isLiteral || v.isInlineArrayExpr(expr)
	}

	ast.Inspect(v.astFile, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.SelectorExpr:
			if !v.inlineArrayValueReceiver(node) {
				keep(node.X)
			}
		case *ast.IndexExpr:
			// An array has elements; a map's or a type argument's index is the other operand, and stays a value.
			keep(node.X)
		case *ast.SliceExpr:
			keep(node.X)
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				keep(node.X)
			}
		case *ast.RangeStmt:
			// The elements of an array of arrays are arrays that the loop's variable holds as values.
			if array, isArray := inlineArrayTypeOf(v.info.TypeOf(node.X)); !isArray || inlineArrayIsPlain(array) || getIdentifier(node.Value) == nil {
				keep(node.X)
			}

			for _, target := range []ast.Expr{node.Key, node.Value} {
				if target != nil {
					keep(target)
				}
			}
		case *ast.AssignStmt:
			for i, target := range node.Lhs {
				keep(target)

				// One inline array stored into another is the member already, and a C# copy of it is Go's copy.
				if len(node.Lhs) == len(node.Rhs) && v.isInlineArrayExpr(target) && v.isInlineArrayExpr(node.Rhs[i]) {
					keep(node.Rhs[i])
					reads[ast.Unparen(node.Rhs[i])] = nil
				}
			}
		case *ast.CallExpr:
			switch fun := ast.Unparen(node.Fun).(type) {
			case *ast.Ident:
				if builtin, isBuiltin := v.info.Uses[fun].(*types.Builtin); isBuiltin && (builtin.Name() == "len" || builtin.Name() == "cap") {
					keep(node.Args[0])
				}
			case *ast.SelectorExpr:
				// unsafe.Sizeof and its kin evaluate nothing.
				if _, isBuiltin := v.info.Uses[fun.Sel].(*types.Builtin); isBuiltin {
					for _, arg := range node.Args {
						keep(arg)
					}
				}
			}
		case *ast.BinaryExpr:
			// A [4]byte and an addr have one member type and two Go types, whose values C# compares.
			if comparesAsMember(node.X) && comparesAsMember(node.Y) && inlineArrayIsDefined(v.info.TypeOf(node.X)) == inlineArrayIsDefined(v.info.TypeOf(node.Y)) {
				keep(node.X)
				keep(node.Y)
			}
		case *ast.SwitchStmt:
			if node.Tag == nil || !v.isInlineArrayExpr(node.Tag) {
				break
			}

			operands := []ast.Expr{node.Tag}
			asMember := true

			for _, clause := range node.Body.List {
				for _, value := range clause.(*ast.CaseClause).List {
					operands = append(operands, value)
					asMember = asMember && comparesAsMember(value)
				}
			}

			if asMember {
				for _, operand := range operands {
					keep(operand)
				}
			}
		case *ast.CompositeLit:
			structType, isStruct := v.info.TypeOf(node).Underlying().(*types.Struct)

			if !isStruct || !inlineArrayHeld(v.info.TypeOf(node)) {
				break
			}

			// Another inline array is the member already, and a C# copy of it is Go's copy.
			for i, element := range node.Elts {
				if _, value := structLitField(structType, i, element); value != nil && v.isInlineArrayExpr(value) {
					keep(value)
					reads[ast.Unparen(value)] = nil
				}
			}
		}

		expr, isExpr := node.(ast.Expr)

		if !isExpr || kept[expr] {
			return true
		}

		switch expr.(type) {
		case *ast.SelectorExpr, *ast.IndexExpr:
		default:
			return true
		}

		if tv, typed := v.info.Types[expr]; !typed || !tv.IsValue() || !v.isInlineArrayExpr(expr) {
			return true
		}

		if array, isArray := types.Unalias(v.info.TypeOf(expr)).Underlying().(*types.Array); isArray && array.Len() > 0 {
			reads[expr] = array
		}

		return true
	})

	return reads
}
