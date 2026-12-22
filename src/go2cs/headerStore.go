// headerStore.go - Gbtc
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
	"slices"

	"golang.org/x/tools/go/packages"
)

// STORES THROUGH A SLICE'S, STRING'S OR INTERFACE'S HEADER
//
// Go code builds a slice, a string or an interface by writing its header through a reinterpreted pointer, a word at a
// time or whole:
//
//	h := (*reflect.SliceHeader)(unsafe.Pointer(&b))
//	h.Len = n
//	*(*sliceHeader)(ptr) = *(*sliceHeader)(val)
//	e := (*eface)(unsafe.Pointer(&i))
//	e.rtype = r
//
// golib views the variable as that header through a header box (SliceHeaderBox, StringHeaderBox, InterfaceHeaderBox),
// which keeps the header's words beside the variable and COMMITS them when a store tells it to (ж<T>.OnHeaderStore). Only
// two emissions tell it: the generated field property of a slice's or string's header, whose setter does (go2cs-gen's
// FieldAccessGenerator), and golib's HeaderStore. Every other spelling, `h.Value.Len = n`, `h.Value = o`, a store through a parameter's `ref` alias, writes
// the box's copy and says nothing, so the variable kept its old value with no error (json-iterator's Unmarshal of a
// []byte field answered an empty slice and a nil error).
//
// So every such store takes one of the two forms, decided by the pointee's SHAPE (isSliceOrStringHeaderStruct) however
// the pointer was reached, because the box may be made in another function or package. On a box that is not a header
// box each is the plain store. The pieces:
//   - a field store takes the property (markHeaderFieldStores, headerFieldStoreTarget);
//   - a whole store takes HeaderStore (headerStore), and in a parallel assignment follows the statement
//     (visitAssignStmt);
//   - an INTERFACE's header field store is followed by HeaderStore.Commit (interfaceHeaderFieldCommits);
//   - a pointer parameter or receiver stored through is a pointer-typed local, not a `ref` alias
//     (headerStoredThroughParam).
//
// A store through a FIELD'S ADDRESS (`p := &h.Len; *p = n`) reaches no box and is not committed; golib's header box
// panics by name at its next access.
//
// An interface's header is two unsafe.Pointers, a shape other structs have too (the runtime's listNode links one), so the
// shape alone does not decide it: the struct must be one its package views an interface through (isInterfaceHeaderView).

// headerStoreClass is golib's store through a header reinterpretation, which commits the header.
const headerStoreClass = "global::go.golib.HeaderStore"

// isSliceOrStringHeaderStruct reports whether t is a struct laid out as Go's slice or string header: an unsafe.Pointer or
// uintptr field, then one or two int or uint fields, and nothing else. It is the shape golib's SliceHeaderBox and
// StringHeaderBox view a slice or a string as, and the one whose field setters go2cs-gen makes commit (IsHeaderShaped).
func isSliceOrStringHeaderStruct(t types.Type) bool {
	if t == nil {
		return false
	}

	st, isStruct := t.Underlying().(*types.Struct)

	if !isStruct || st.NumFields() < 2 || st.NumFields() > 3 {
		return false
	}

	for i := range st.NumFields() {
		basic, isBasic := types.Unalias(st.Field(i).Type()).(*types.Basic)

		if !isBasic {
			return false
		}

		isWord := basic.Kind() == types.UnsafePointer || basic.Kind() == types.Uintptr
		isLength := basic.Kind() == types.Int || basic.Kind() == types.Uint

		if i == 0 && !isWord || i > 0 && !isLength {
			return false
		}
	}

	return true
}

// The struct types the package being converted views an interface variable through, built once per loaded package.
var (
	interfaceHeaderViewsOf *packages.Package
	interfaceHeaderViews   map[*types.TypeName]bool
)

// isInterfaceHeaderView reports whether t is a named struct laid out as an interface's header (isInterfaceHeaderStruct)
// that the package being converted reinterprets an interface variable as somewhere, `(*eface)(unsafe.Pointer(&i))` with i
// an interface.
func isInterfaceHeaderView(t types.Type) bool {
	if t == nil {
		return false
	}

	named, isNamed := types.Unalias(t).(*types.Named)

	if !isNamed || !isInterfaceHeaderStruct(named) {
		return false
	}

	packageLock.Lock()
	defer packageLock.Unlock()

	loaded := currentLoadedPackage

	if loaded == nil || loaded.TypesInfo == nil {
		return false
	}

	if interfaceHeaderViewsOf != loaded {
		interfaceHeaderViewsOf = loaded
		interfaceHeaderViews = map[*types.TypeName]bool{}

		for _, file := range loaded.Syntax {
			ast.Inspect(file, func(node ast.Node) bool {
				if call, isCall := node.(*ast.CallExpr); isCall {
					if view := interfaceViewTarget(call, loaded.TypesInfo); view != nil {
						interfaceHeaderViews[view] = true
					}
				}

				return true
			})
		}
	}

	return interfaceHeaderViews[named.Origin().Obj()]
}

// interfaceViewTarget answers H of a conversion `(*H)(unsafe.Pointer(&x))`, x an interface; nil for any other call.
func interfaceViewTarget(call *ast.CallExpr, info *types.Info) *types.TypeName {
	isConversion := func(call *ast.CallExpr) bool {
		target, hasType := info.Types[call.Fun]
		return hasType && target.IsType() && len(call.Args) == 1
	}

	if !isConversion(call) {
		return nil
	}

	pointer, isPointer := types.Unalias(info.TypeOf(call.Fun)).(*types.Pointer)

	if !isPointer {
		return nil
	}

	named, isNamed := types.Unalias(pointer.Elem()).(*types.Named)

	if !isNamed {
		return nil
	}

	word, isCall := ast.Unparen(call.Args[0]).(*ast.CallExpr)

	if !isCall || !isConversion(word) || !isBasicKind(info.TypeOf(word.Fun), types.UnsafePointer) {
		return nil
	}

	address, isAddress := ast.Unparen(word.Args[0]).(*ast.UnaryExpr)

	if !isAddress || address.Op != token.AND || !types.IsInterface(info.TypeOf(address.X)) {
		return nil
	}

	return named.Origin().Obj()
}

// isCommittedHeaderStruct reports whether a store through a pointer to t must commit: t is a slice's or string's header,
// or a struct this package views an interface through.
func isCommittedHeaderStruct(t types.Type) bool {
	return isSliceOrStringHeaderStruct(t) || isInterfaceHeaderView(t)
}

// interfaceHeaderFieldCommits answers the statements that commit an assignment's stores to fields of an interface's
// header, `e.rtype = r`, one per header pointer: they follow the assignment, whose own emission is unchanged. Each
// target's pointer must be a plain variable, since the commit names it again; a pointer that is any other expression
// (`(*eface)(unsafe.Pointer(&i)).data = d`) is evaluated once into a variable ahead of the statement, which the target's
// selector then reads (headerFieldStoreTarget). hoist is that place, or nil where a statement cannot come first.
func (v *Visitor) interfaceHeaderFieldCommits(targets []ast.Expr, hoist func(name string, value string)) []string {
	var commits []string

	for _, target := range targets {
		selector, pointer := headerFieldThroughPointer(target, v.info)

		if selector == nil || !isInterfaceHeaderView(v.info.TypeOf(pointer).Underlying().(*types.Pointer).Elem()) {
			continue
		}

		var box string

		if _, isIdent := pointer.(*ast.Ident); isIdent {
			box = v.convExpr(pointer, nil)
		} else {
			if hoist == nil {
				continue
			}

			box = v.getTempVarName("header")
			hoist(box, v.convExpr(pointer, nil))

			if v.headerFieldStoreBoxes == nil {
				v.headerFieldStoreBoxes = map[*ast.SelectorExpr]string{}
			}

			v.headerFieldStoreBoxes[selector] = box
		}

		if commit := fmt.Sprintf("%s.Commit(%s);", headerStoreClass, box); !slices.Contains(commits, commit) {
			commits = append(commits, commit)
		}
	}

	return commits
}

// headerStore renders `*h = o`, h a pointer to a header struct, as golib's committing store. A header read
// through another pointer, `*h = *g`, takes both pointers: a header whose Data is a NUMBER (reflect.SliceHeader) names
// memory only while the box it was read from lives, so golib keeps that box alive across the commit.
func (v *Visitor) headerStore(lhs ast.Expr, rhs ast.Expr) (string, bool) {
	box, isHeader := v.headerStoreBox(lhs)

	if !isHeader || !types.Identical(v.info.TypeOf(rhs), v.info.TypeOf(lhs)) {
		return "", false
	}

	if star, isStar := ast.Unparen(rhs).(*ast.StarExpr); isStar && !v.exprIsReceiverOrDerefdPointerParam(ast.Unparen(star.X)) {
		return fmt.Sprintf("%s.Copy(%s, %s);", headerStoreClass, box, v.convExpr(ast.Unparen(star.X), nil)), true
	}

	return fmt.Sprintf("%s.Store(%s, %s);", headerStoreClass, box, v.convExpr(rhs, nil)), true
}

// headerStoreBox renders the pointer h of a whole-header store target `*h`; ok is false for any other target.
func (v *Visitor) headerStoreBox(lhs ast.Expr) (string, bool) {
	star, isStar := ast.Unparen(lhs).(*ast.StarExpr)

	if !isStar || !isCommittedHeaderStruct(v.info.TypeOf(star)) {
		return "", false
	}

	return v.convExpr(ast.Unparen(star.X), nil), true
}

// headerFieldThroughPointer answers the pointer p of a target `p.F` or `(*p).F` that is a header struct's own field.
func headerFieldThroughPointer(target ast.Expr, info *types.Info) (*ast.SelectorExpr, ast.Expr) {
	selector, isSelector := ast.Unparen(target).(*ast.SelectorExpr)

	if !isSelector {
		return nil, nil
	}

	if selection := info.Selections[selector]; selection == nil || selection.Kind() != types.FieldVal {
		return nil, nil
	}

	pointer := ast.Unparen(selector.X)

	if star, isStar := pointer.(*ast.StarExpr); isStar {
		pointer = ast.Unparen(star.X)
	}

	pointerType := info.TypeOf(pointer)

	if pointerType == nil {
		return nil, nil
	}

	if ptr, isPointer := pointerType.Underlying().(*types.Pointer); !isPointer || !isCommittedHeaderStruct(ptr.Elem()) {
		return nil, nil
	}

	return selector, pointer
}

// markHeaderFieldStores records each store target that is a field of a header struct reached through a pointer, so that
// however the statement is emitted (single, tuple, compound, `++`), the one place a target selector is converted,
// convSelectorExpr, names the generated property. A struct go2cs-gen gives no property keeps its emission: an unnamed
// one, one a hand-owned file declares, and a type this package defines over another named type (isLocalStructWrapper).
func (v *Visitor) markHeaderFieldStores(targets ...ast.Expr) {
	for _, target := range targets {
		selector, pointer := headerFieldThroughPointer(target, v.info)

		if selector == nil {
			continue
		}

		// An interface's header keeps its field properties and is committed after the statement.
		if !isSliceOrStringHeaderStruct(v.info.TypeOf(pointer).Underlying().(*types.Pointer).Elem()) {
			continue
		}

		pointee := v.info.TypeOf(pointer).Underlying().(*types.Pointer).Elem()
		named, isNamed := types.Unalias(pointee).(*types.Named)

		if !isNamed || isHandOwnedType(named) || isLocalStructWrapper(named) || named.Obj().Pkg() == nil ||
			slices.Contains(nonConvertedStdLibPackages, named.Obj().Pkg().Path()) ||
			fieldAccessCollisions[removeLeadingSanitizationMarker(getCoreSanitizedIdentifier(selector.Sel.Name))] {
			continue
		}

		if v.headerFieldStores == nil {
			v.headerFieldStores = map[*ast.SelectorExpr]ast.Expr{}
		}

		v.headerFieldStores[selector] = pointer
	}
}

// headerFieldStoreTarget renders a marked store target as the generated property, `h.Len`, and records its struct type.
func (v *Visitor) headerFieldStoreTarget(selectorExpr *ast.SelectorExpr, pointer ast.Expr) string {
	v.recordFieldAccessType(v.info.TypeOf(pointer).Underlying().(*types.Pointer).Elem())
	return fmt.Sprintf("%s.%s", v.convExpr(pointer, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
}

// headerStoredThroughParam reports whether body stores through the pointer parameter (or receiver) obj into a slice's,
// string's or interface's header: `*h = o`, `h.Len = n`, `h.Len++`. The usual pointer-parameter form, the entry alias `ref var h =
// ref Ꮡh.DerefOrNull()` or a bare C# `ref`, writes the box's copy. Such a parameter is declared as the pointer-typed
// local addressTakenPointerParams describes, so its body stores as it would through any local pointer.
func headerStoredThroughParam(body *ast.BlockStmt, obj types.Object, info *types.Info) bool {
	pointer, isPointer := types.Unalias(obj.Type()).(*types.Pointer)

	if !isPointer || !isCommittedHeaderStruct(pointer.Elem()) {
		return false
	}

	throughParam := func(target ast.Expr) bool {
		var through ast.Expr

		if star, isStar := ast.Unparen(target).(*ast.StarExpr); isStar {
			through = ast.Unparen(star.X)
		} else {
			_, through = headerFieldThroughPointer(target, info)
		}

		ident, isIdent := through.(*ast.Ident)
		return isIdent && info.Uses[ident] == obj
	}

	stored := false

	ast.Inspect(body, func(node ast.Node) bool {
		switch stmt := node.(type) {
		case *ast.AssignStmt:
			stored = stored || slices.ContainsFunc(stmt.Lhs, throughParam)
		case *ast.IncDecStmt:
			stored = stored || throughParam(stmt.X)
		}

		return !stored
	})

	return stored
}
