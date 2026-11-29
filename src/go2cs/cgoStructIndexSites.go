// cgoStructIndexSites.go - Gbtc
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

// DOOR B'S REFERENCE ELEMENTS, THE CONVERTER HALF (docs/phase4/DESIGN-array-pointer-doors.md 23.8, amended rule 4)
//
// An element of a C struct the converter marks (cgoStructMarker: cmd/cgo's struct for a C struct with a pointer or
// unsafe.Pointer field, on the -cgo route only) has no ref into C memory: its CLR layout is not C's. golib's native
// struct window (slice<T>.IsNativeStructWindow) therefore hands out no ref, and its indexer refuses by name. So every
// access whose path starts at an index of such an element goes through the element's BOX, which over C memory is a
// native box at the element's address and over Go memory the element's own box:
//
//	s[i].f, s[i].f = v, s[i].f++     Ꮡ(s, i).f ...       the field property: a ref at the Go offset, or the pointer
//	                                                      word's accessor (ж<T>.cgoPointerField, cgoWordField)
//	s[i].arr[j] (read)               Ꮡ(s, i).GoValue()   a field with no reference into C memory (an array, or a struct
//	                                   .arr[j]           holding one or a pointer word), read out of a fresh decode; its
//	                                                      store keeps the field route, refused by name (NativeBox.FieldRef)
//	v := s[i] (read by value)        Ꮡ(s, i).GoValue()   a fresh decode over C memory (NativeStructMarshal)
//	s[i].arr[lo:hi]                  Ꮡ(s, i).of(T.Ꮡarr)  the member's box, sliced: over C memory a native window on
//	                                   .slice(lo, hi)    the C bytes, over Go memory the element's own array
//	s[i] = v, s[i]++ on the whole,   Ꮡ(s, i).Value       a store: over Go memory the element, over C memory refused
//	for _, s[i] = range x                                 by name (NativeBox.Value)
//
// with the box spelled per base: Ꮡ(s, i) for a slice or an array value, p.at<E>(i) for a pointer to an array (a local
// bound by door C included), and @unsafe.Pointer.Element<E>(p, i, N) for `(*A)(p)[i]` written where it is indexed.
// `&s[i]` is already the box and is not a site. Over Go memory the box reads and writes the same storage the index did.
//
// The predicate is the marker's, so off the -cgo route (the standard library, every behavioral project) there is no
// site and nothing moves.

// cgoStructIndexUse is how a site uses the element.
type cgoStructIndexUse int

const (
	cgoStructIndexField cgoStructIndexUse = iota + 1 // the base of a field selection
	cgoStructIndexRead                               // read by value
	cgoStructIndexStore                              // an assignment target, or ++/--
)

// packageCgoStructIndexSites is the package being converted's sites; resetPackageState clears it.
var packageCgoStructIndexSites map[*ast.IndexExpr]cgoStructIndexUse

// collectCgoStructIndexSites returns the index expressions in files whose element is a marked C struct, keyed to their
// use. It reads cgoStructMarker, so it answers nil off the -cgo route.
func collectCgoStructIndexSites(files []*ast.File, info *types.Info) map[*ast.IndexExpr]cgoStructIndexUse {
	if !cgoRouteActive {
		return nil
	}

	var sites map[*ast.IndexExpr]cgoStructIndexUse

	for _, file := range files {
		var stack []ast.Node

		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}

			stack = append(stack, n)

			if index, ok := n.(*ast.IndexExpr); ok {
				if use := cgoStructIndexSiteUse(stack, info); use != 0 {
					if sites == nil {
						sites = map[*ast.IndexExpr]cgoStructIndexUse{}
					}

					sites[index] = use
				}
			}

			return true
		})
	}

	return sites
}

// cgoStructIndexSiteUse answers the use of the IndexExpr on top of stack, or 0 when it is no site: its element is not a
// marked C struct, its base is not a slice, an array or a pointer to an array, it is the operand of &, or it sits
// inside a constant (unsafe.Sizeof(s[0]) reads nothing).
func cgoStructIndexSiteUse(stack []ast.Node, info *types.Info) cgoStructIndexUse {
	index := stack[len(stack)-1].(*ast.IndexExpr)

	if cgoStructMarker(info.TypeOf(index)) == "" || cgoStructIndexBase(info.TypeOf(index.X)) == "" || insideConstant(stack, info) {
		return 0
	}

	var node ast.Node = index
	i := len(stack) - 2

	for i >= 0 {
		if _, paren := stack[i].(*ast.ParenExpr); !paren {
			break
		}

		node = stack[i]
		i--
	}

	if i < 0 {
		return cgoStructIndexRead
	}

	switch parent := stack[i].(type) {
	case *ast.SelectorExpr:
		if parent.X == node {
			// A field with no reference into C memory (an array, or a struct holding an array or a pointer word) is read
			// out of the element's fresh decode; a store into it keeps the field route, which refuses it by name.
			if cgoFieldHoldsReference(info.TypeOf(parent)) && !cgoSelectionIsStored(stack, i) {
				return cgoStructIndexRead
			}

			return cgoStructIndexField
		}
	case *ast.UnaryExpr:
		if parent.Op == token.AND {
			return 0
		}
	case *ast.IncDecStmt:
		return cgoStructIndexStore
	case *ast.AssignStmt:
		for _, lhs := range parent.Lhs {
			if lhs == node {
				return cgoStructIndexStore
			}
		}
	case *ast.RangeStmt:
		// `for _, s[i] = range x` assigns the element each iteration: a store, never a write into a decode.
		if parent.Key == node || parent.Value == node {
			return cgoStructIndexStore
		}
	}

	return cgoStructIndexRead
}

// cgoFieldHoldsReference reports whether a field of type t has no reference into C memory through the element's box: an
// array (its CLR field is an array<T> object), or a struct holding an array or a pointer word at any depth. A pointer
// field itself is not one: its accessor reads and writes the word (ж<T>.cgoPointerField, cgoWordField).
func cgoFieldHoldsReference(t types.Type) bool {
	if t == nil {
		return false
	}

	switch field := t.Underlying().(type) {
	case *types.Array:
		return true
	case *types.Struct:
		for i := 0; i < field.NumFields(); i++ {
			switch inner := field.Field(i).Type().Underlying().(type) {
			case *types.Pointer, *types.Array:
				return true
			case *types.Basic:
				if inner.Kind() == types.UnsafePointer {
					return true
				}
			case *types.Struct:
				if cgoFieldHoldsReference(inner) {
					return true
				}
			}
		}
	}

	return false
}

// cgoSelectionIsStored reports whether the selection at stack[i], with any selection, index or parentheses applied to it,
// is stored to: an assignment target, ++/--, the operand of &, a range statement's key or value, or the operand of a
// slice expression (a slice of an array member shares the member's storage, so a write through it is a store: an
// array member is sliced through its box, cgoStructIndexArrayMember, and any other keeps the field route).
func cgoSelectionIsStored(stack []ast.Node, i int) bool {
	node := stack[i]

	for i--; i >= 0; i-- {
		switch parent := stack[i].(type) {
		case *ast.ParenExpr:
			node = parent
			continue
		case *ast.SelectorExpr:
			if parent.X == node {
				node = parent
				continue
			}
		case *ast.IndexExpr:
			if parent.X == node {
				node = parent
				continue
			}
		case *ast.AssignStmt:
			for _, lhs := range parent.Lhs {
				if lhs == node {
					return true
				}
			}
		case *ast.IncDecStmt:
			return true
		case *ast.UnaryExpr:
			return parent.Op == token.AND
		case *ast.SliceExpr:
			return parent.X == node
		case *ast.RangeStmt:
			return parent.Key == node || parent.Value == node
		}

		return false
	}

	return false
}

// cgoStructIndexRoot reports whether the selection chain sel roots at a site: in `&s[i].arr[j]` the array is a field of
// the element's box, so its element's address is taken through that box's field (convUnaryExpr), never by a prefix.
func cgoStructIndexRoot(sel *ast.SelectorExpr) bool {
	root := sel.X

	for {
		if inner, ok := root.(*ast.SelectorExpr); ok {
			root = inner.X
		} else if inner, ok := root.(*ast.ParenExpr); ok {
			root = inner.X
		} else {
			break
		}
	}

	index, ok := root.(*ast.IndexExpr)

	return ok && packageCgoStructIndexSites[index] != 0
}

// cgoStructIndexArrayMember renders the box of an array member selected on a site, `Ꮡ(s, i).of(T.Ꮡarr)`, for a slice
// of it: golib's pointer-to-array slice reads the box's native window first, so over C memory the slice is a window on
// the C bytes and Go's writes through it land there, and over Go memory it slices the element's own array. ok is false
// for any other selection (a nested or promoted member, an inline array), which keeps the field route.
func (v *Visitor) cgoStructIndexArrayMember(sel *ast.SelectorExpr) (string, bool) {
	index, ok := ast.Unparen(sel.X).(*ast.IndexExpr)

	if !ok || packageCgoStructIndexSites[index] != cgoStructIndexField || v.isInlineArrayExpr(sel) {
		return "", false
	}

	selection := v.info.Selections[sel]

	if selection == nil || selection.Kind() != types.FieldVal || len(selection.Index()) != 1 {
		return "", false
	}

	if _, isArray := types.Unalias(selection.Type()).(*types.Array); !isArray {
		return "", false
	}

	return fmt.Sprintf("%s.of(%s)", v.convExpr(sel.X, nil), v.fieldAccessBoxAccessor(v.info.TypeOf(sel.X), sel.Sel, sel.X)), true
}

// cgoStructIndexBase names the kind of an index base the box route spells: "slice", "array", "pointer" (to an array),
// or "" for any other type (a map, a string, a type parameter).
func cgoStructIndexBase(t types.Type) string {
	if t == nil {
		return ""
	}

	switch base := t.Underlying().(type) {
	case *types.Slice:
		return "slice"
	case *types.Array:
		return "array"
	case *types.Pointer:
		if _, ok := base.Elem().Underlying().(*types.Array); ok {
			return "pointer"
		}
	}

	return ""
}

// cgoStructIndexEmission renders a site through the element's box, or reports false to keep the ordinary emission.
func (v *Visitor) cgoStructIndexEmission(indexExpr *ast.IndexExpr) (string, bool) {
	use := packageCgoStructIndexSites[indexExpr]

	if use == 0 {
		return "", false
	}

	box, ok := v.cgoStructElementBox(indexExpr)

	if !ok {
		return "", false
	}

	switch use {
	case cgoStructIndexRead:
		return box + ".GoValue()", true
	case cgoStructIndexStore:
		return box + ".Value", true
	}

	// The field is read off the box, so the element type's field properties are generated (fieldAccess.go).
	v.recordFieldAccessType(v.info.TypeOf(indexExpr))

	return box, true
}

// cgoStructElementBox spells the box of the element indexExpr names (see the table above).
func (v *Visitor) cgoStructElementBox(indexExpr *ast.IndexExpr) (string, bool) {
	// `(*A)(p)[i]` written where it is indexed: the element door.
	if door, ok := v.arrayPointerIndexDoor(indexExpr, "Element"); ok {
		return door, true
	}

	element := convertToCSTypeName(v.getScopeCheckedTypeName(v.info.TypeOf(indexExpr)))

	switch cgoStructIndexBase(v.info.TypeOf(indexExpr.X)) {
	case "slice", "array":
		return fmt.Sprintf("%s(%s, %s)", AddressPrefix, v.convExpr(indexExpr.X, nil), v.fullValueIndexOperand(indexExpr.Index)), true
	case "pointer":
		// The base in POINTER context, so it is the box (a deref-aliased pointer parameter's Ꮡp), as convUnaryExpr's
		// `&p[i]` arm renders it.
		boxIdentContext := DefaultIdentContext()
		boxIdentContext.isPointer = true

		return fmt.Sprintf("%s.at<%s>(%s)", v.parenthesizeConversionBase(indexExpr.X, v.convExpr(indexExpr.X, []ExprContext{boxIdentContext})), element, v.convArrayIndex(indexExpr.Index)), true
	}

	return "", false
}
