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

// STORES THROUGH A SLICE'S OR STRING'S HEADER
//
// Go code builds a slice or a string by writing its header through a reinterpreted pointer, a word at a time or whole:
//
//	h := (*reflect.SliceHeader)(unsafe.Pointer(&b))
//	h.Len = n
//	*(*sliceHeader)(ptr) = *(*sliceHeader)(val)
//
// golib views the slice or string variable as that header through a header box (SliceHeaderBox, StringHeaderBox), which
// keeps the header's words beside the variable and COMMITS them when a store tells it to (ж<T>.OnHeaderStore). Only two
// emissions tell it: the generated field property, whose setter does (go2cs-gen's FieldAccessGenerator), and golib's
// HeaderStore. Every other spelling, `h.Value.Len = n`, `h.Value = o`, a store through a parameter's `ref` alias, writes
// the box's copy and says nothing, so the variable kept its old value with no error (json-iterator's Unmarshal of a
// []byte field answered an empty slice and a nil error).
//
// So every such store takes one of the two forms, decided by the pointee's SHAPE (isSliceOrStringHeaderStruct) however
// the pointer was reached, because the box may be made in another function or package. On a box that is not a header
// box each is the plain store. The pieces:
//   - a field store takes the property (markHeaderFieldStores, headerFieldStoreTarget);
//   - a whole store takes HeaderStore (sliceOrStringHeaderStore), and in a parallel assignment follows the statement
//     (visitAssignStmt);
//   - a pointer parameter or receiver stored through is a pointer-typed local, not a `ref` alias
//     (headerStoredThroughParam);
//   - the pointer is rendered as a ж<H> (headerPointer): a DEFINED pointer type's wrapper struct is cast to its box,
//     and a field promoted through an embedded *H names the embedded pointer.
//
// A store through a FIELD'S ADDRESS (`p := &h.Len; *p = n`) reaches no box and is not committed; golib's header box
// panics by name at its next access, and says nothing if there is none. The conversion warns where the address is taken,
// and at a field store no property serves (GO2CS2029, reportLostHeaderStores).
//
// The other way, a slice or a string stored through a pointer converted from a header of the program's own,
// `p := (*[]byte)(unsafe.Pointer(&h)); *p = b`, stays with p: golib's HeaderValueBox follows the header, and is not
// followed by it. The conversion warns where p is stored through or passed on (GO2CS2029, headerValueStore.go).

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

// sliceOrStringHeaderStore renders `*h = o`, h a pointer to a header struct, as golib's committing store. A header read
// through another pointer, `*h = *g`, takes both pointers: a header whose Data is a NUMBER (reflect.SliceHeader) names
// memory only while the box it was read from lives, so golib keeps that box alive across the commit. An o of another
// type, an unnamed struct assignable to H, converts at the call, which then spells its type argument.
func (v *Visitor) sliceOrStringHeaderStore(lhs ast.Expr, rhs ast.Expr) (string, bool) {
	box, isHeader := v.sliceOrStringHeaderBox(lhs)

	if !isHeader {
		return "", false
	}

	typeArg := v.headerStoreTypeArg(v.info.TypeOf(lhs), v.info.TypeOf(rhs))

	if star, isStar := ast.Unparen(rhs).(*ast.StarExpr); isStar && typeArg == "" && !v.exprIsReceiverOrDerefdPointerParam(ast.Unparen(star.X)) {
		return fmt.Sprintf("%s.Copy(%s, %s);", headerStoreClass, box, v.headerPointer(ast.Unparen(star.X))), true
	}

	return fmt.Sprintf("%s.Store%s(%s, %s);", headerStoreClass, typeArg, box, v.convExpr(rhs, nil)), true
}

// headerStoreTypeArg spells HeaderStore.Store's type argument where C# cannot infer it: the stored value's type is not
// the header's own.
func (v *Visitor) headerStoreTypeArg(header types.Type, value types.Type) string {
	if value == nil || types.Identical(value, header) {
		return ""
	}

	return fmt.Sprintf("<%s>", v.getCSharpTypeName(header))
}

// sliceOrStringHeaderBox renders the pointer h of a whole-header store target `*h`; ok is false for any other target. An
// h whose type is a type parameter, `P ~*H`, is not one: its C# type infers no box, so the store keeps its emission. A
// header that is a field of a viewed struct, `o.h = v`, is stored through its address, `&o.h` (viewedStructHeader).
func (v *Visitor) sliceOrStringHeaderBox(lhs ast.Expr) (string, bool) {
	if field := ast.Unparen(lhs); v.viewedStructHeader(field) {
		return v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: field}, DefaultUnaryExprContext()), true
	}

	star, isStar := ast.Unparen(lhs).(*ast.StarExpr)

	if !isStar || !isSliceOrStringHeaderStruct(v.info.TypeOf(star)) {
		return "", false
	}

	if _, isTypeParam := types.Unalias(v.info.TypeOf(star.X)).(*types.TypeParam); isTypeParam {
		return "", false
	}

	return v.headerPointer(ast.Unparen(star.X)), true
}

// headerPointer renders a pointer to a header struct as its box, a ж<H>. A defined pointer type, `type P *H`, is a
// generated struct around that box, which has no field property and infers no type argument, so it is cast to the box.
func (v *Visitor) headerPointer(pointer ast.Expr) string {
	rendered := v.convExpr(pointer, nil)

	if _, isDefined := types.Unalias(v.info.TypeOf(pointer)).(*types.Named); isDefined {
		return fmt.Sprintf("((%s)%s)", v.getCSharpTypeName(v.info.TypeOf(pointer).Underlying()), rendered)
	}

	return rendered
}

// headerFieldStore is a store target that is a header struct's own field, reached through a pointer to the header:
// the expression pointer, or the pointer the embedded fields of its struct lead to, `w.Len` with w a struct{ *H }. With
// isField set, pointer is the header itself, a field of a viewed struct, and the store goes through its address; with
// isPromoted set too, the header is embedded there and has no expression, so the store is only warned of.
type headerFieldStore struct {
	pointer    ast.Expr
	embeds     []*types.Var
	header     types.Type
	isField    bool
	isPromoted bool
}

// headerFieldStoreOf answers the header field store a target is: headerFieldThroughPointer's, or `o.h.F` with h a header
// field of a viewed struct.
func (v *Visitor) headerFieldStoreOf(target ast.Expr) (*ast.SelectorExpr, *headerFieldStore) {
	if selector, store := headerFieldThroughPointer(target, v.info); selector != nil {
		return selector, store
	}

	selector, isSelector := ast.Unparen(target).(*ast.SelectorExpr)

	if !isSelector {
		return nil, nil
	}

	if header := ast.Unparen(selector.X); v.viewedStructHeader(header) {
		return selector, &headerFieldStore{pointer: header, header: v.info.TypeOf(header), isField: true}
	}

	if header := v.inViewedStruct(selector, true); isSliceOrStringHeaderStruct(header) {
		return selector, &headerFieldStore{pointer: selector, header: header, isField: true, isPromoted: true}
	}

	return nil, nil
}

// viewedStructHeader reports whether field is a slice or string header inside a struct laid over other memory, `o.h` with
// o an *outer some unsafe.Pointer is converted to. The struct laid over may hold a slice or a string there, which a plain
// store to o.h does not reach: golib answers `&o.h` with the header view of it, which commits each store. A struct reached
// through a pointer parameter or a receiver declared as a C# ref keeps its emission, and the view refuses by name where
// that ref is made.
func (v *Visitor) viewedStructHeader(field ast.Expr) bool {
	selector, isSelector := field.(*ast.SelectorExpr)

	return isSelector && isSliceOrStringHeaderStruct(v.info.TypeOf(field)) && v.inViewedStruct(selector, false) != nil
}

// inViewedStruct answers the type of the field selector names where it lies in a viewed struct, by value all the way, or
// nil. With promoted set, it asks of the embedded struct selector's field is promoted from, `o.Len` with outer a
// struct{ hdr }.
func (v *Visitor) inViewedStruct(selector *ast.SelectorExpr, promoted bool) types.Type {
	var named types.Type
	field := ast.Expr(selector)

	for {
		star, isStar := ast.Unparen(field).(*ast.StarExpr)

		if isStar && named != nil && !v.exprIsReceiverOrDerefdPointerParam(ast.Unparen(star.X)) && isViewedType(v.info.TypeOf(star)) {
			return named
		}

		step, isSelector := ast.Unparen(field).(*ast.SelectorExpr)

		if !isSelector {
			return nil
		}

		selection := v.info.Selections[step]

		if selection == nil || selection.Kind() != types.FieldVal {
			return nil
		}

		path := selection.Index()

		if named == nil && promoted {
			if len(path) == 1 {
				return nil
			}

			path = path[:len(path)-1]
		}

		var viewed types.Type
		walked := selection.Recv()

		for _, index := range path {
			if ptr, isPointer := walked.Underlying().(*types.Pointer); isPointer {
				walked = ptr.Elem()
				viewed = walked
			}

			st, isStruct := walked.Underlying().(*types.Struct)

			if !isStruct {
				return nil
			}

			walked = st.Field(index).Type()
		}

		if named == nil {
			named = walked
		}

		if viewed != nil {
			if v.exprIsReceiverOrDerefdPointerParam(ast.Unparen(step.X)) || !isViewedType(viewed) {
				return nil
			}

			return named
		}

		field = step.X
	}
}

// headerFieldThroughPointer answers the header field store a target `p.F`, `(*p).F` or promoted `w.F` is.
func headerFieldThroughPointer(target ast.Expr, info *types.Info) (*ast.SelectorExpr, *headerFieldStore) {
	selector, isSelector := ast.Unparen(target).(*ast.SelectorExpr)

	if !isSelector {
		return nil, nil
	}

	selection := info.Selections[selector]

	if selection == nil || selection.Kind() != types.FieldVal {
		return nil, nil
	}

	pointer := ast.Unparen(selector.X)

	// `(*p).F` is p's field; `(*pp).F`, pp a **H, selects through the pointer *pp.
	if star, isStar := pointer.(*ast.StarExpr); isStar && headerPointee(info.TypeOf(star)) == nil {
		pointer = ast.Unparen(star.X)
	}

	path := selection.Index()

	if len(path) == 1 {
		if header := headerPointee(info.TypeOf(pointer)); header != nil {
			return selector, &headerFieldStore{pointer: pointer, header: header}
		}

		return nil, nil
	}

	var embeds []*types.Var
	owner := info.TypeOf(pointer)

	for _, index := range path[:len(path)-1] {
		if owner == nil {
			return nil, nil
		}

		if ptr, isPointer := owner.Underlying().(*types.Pointer); isPointer {
			owner = ptr.Elem()
		}

		st, isStruct := owner.Underlying().(*types.Struct)

		if !isStruct {
			return nil, nil
		}

		embeds = append(embeds, st.Field(index))
		owner = st.Field(index).Type()
	}

	if header := headerPointee(owner); header != nil {
		return selector, &headerFieldStore{pointer: pointer, embeds: embeds, header: header}
	}

	return nil, nil
}

// headerPointee answers the header struct t points at, or nil.
func headerPointee(t types.Type) types.Type {
	if t == nil {
		return nil
	}

	if ptr, isPointer := t.Underlying().(*types.Pointer); isPointer && isSliceOrStringHeaderStruct(ptr.Elem()) {
		return ptr.Elem()
	}

	return nil
}

// markHeaderFieldStores records each store target that is a field of a header struct reached through a pointer, so that
// however the statement is emitted (single, tuple, compound, `++`), the one place a target selector is converted,
// convSelectorExpr, names the generated property. A struct go2cs-gen gives no property keeps its emission: one a
// hand-owned file declares, and a type this package defines over another named type (isLocalStructWrapper); so does a
// field promoted through an embed this package cannot name.
func (v *Visitor) markHeaderFieldStores(targets ...ast.Expr) {
	for _, target := range targets {
		selector, store := v.headerFieldStoreOf(target)

		if selector == nil || !v.headerPropertyServes(selector, store) {
			continue
		}

		if v.headerFieldStores == nil {
			v.headerFieldStores = map[*ast.SelectorExpr]*headerFieldStore{}
		}

		v.headerFieldStores[selector] = store
	}
}

// headerPropertyServes reports whether a header field store can name the generated property (see markHeaderFieldStores).
func (v *Visitor) headerPropertyServes(selector *ast.SelectorExpr, store *headerFieldStore) bool {
	if store.isPromoted || fieldAccessCollisions[removeLeadingSanitizationMarker(getCoreSanitizedIdentifier(selector.Sel.Name))] {
		return false
	}

	if named, isNamed := types.Unalias(store.header).(*types.Named); isNamed && (isHandOwnedType(named) || isLocalStructWrapper(named) ||
		named.Obj().Pkg() == nil || slices.Contains(nonConvertedStdLibPackages, named.Obj().Pkg().Path())) {
		return false
	}

	return !slices.ContainsFunc(store.embeds, func(embed *types.Var) bool { return !embed.Exported() && embed.Pkg() != v.pkg })
}

// The types a package converts an unsafe.Pointer to a pointer to, for each package asked about during the conversion of one
// loaded package.
var (
	viewedTypesOf *packages.Package
	viewedTypes   map[*packages.Package][]types.Type
)

// isViewedHeader reports whether the package being converted, or the one that declares header, converts an unsafe.Pointer
// to a pointer to header, or header is one of reflect's two, which exist for that. Any other struct of the shape is a
// plain struct as far as those two packages show, and a store to it needs no commit.
func isViewedHeader(header types.Type) bool {
	named, isNamed := types.Unalias(header).(*types.Named)

	return isNamed && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "reflect" || isViewedType(header)
}

// isViewedType reports whether the package being converted, or the one that declares t, converts an unsafe.Pointer to a
// pointer to t.
func isViewedType(t types.Type) bool {
	named, isNamed := types.Unalias(t).(*types.Named)

	packageLock.Lock()
	defer packageLock.Unlock()

	loaded := currentLoadedPackage

	if loaded == nil {
		return false
	}

	if viewedTypesOf != loaded {
		viewedTypesOf = loaded
		viewedTypes = map[*packages.Package][]types.Type{}
	}

	viewedIn := func(pkg *packages.Package) bool {
		if pkg == nil || pkg.TypesInfo == nil {
			return false
		}

		viewed, isKnown := viewedTypes[pkg]

		if !isKnown {
			viewed = typesViewedIn(pkg)
			viewedTypes[pkg] = viewed
		}

		return slices.ContainsFunc(viewed, func(viewed types.Type) bool { return types.Identical(viewed, t) })
	}

	if viewedIn(loaded) {
		return true
	}

	return isNamed && named.Obj().Pkg() != nil && named.Obj().Pkg() != loaded.Types && viewedIn(loadedPackageInGraph(loaded, named.Obj().Pkg()))
}

// typesViewedIn answers the types pkg's source converts an unsafe.Pointer to a pointer to.
func typesViewedIn(pkg *packages.Package) []types.Type {
	var viewed []types.Type

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			call, isCall := node.(*ast.CallExpr)

			if !isCall || len(call.Args) != 1 || !pkg.TypesInfo.Types[call.Fun].IsType() {
				return true
			}

			source := pkg.TypesInfo.TypeOf(call.Args[0])

			if source == nil {
				return true
			}

			basic, isBasic := source.Underlying().(*types.Basic)

			if ptr, isPointer := pkg.TypesInfo.TypeOf(call.Fun).Underlying().(*types.Pointer); isPointer && isBasic && basic.Kind() == types.UnsafePointer {
				viewed = append(viewed, ptr.Elem())
			}

			return true
		})
	}

	return viewed
}

// reportLostHeaderStores warns (GO2CS2029) at each place in file where a field of a viewed header is written, or may be,
// with no commit to follow: the field's address, a store no generated property serves, and a whole header a range or a
// select's receive assigns.
func (v *Visitor) reportLostHeaderStores(file *ast.File) {
	warn := func(target ast.Expr, what string) {
		reportWarningDiagnostic(v.fset.Position(target.Pos()).String(), diagnosticHeaderStoreLost, fmt.Sprintf(
			"%s%s does not reach the slice or string its header is a view of: the converted header is a copy, written back "+
				"only by an assignment that names the field through the header pointer (h.Len = n) or stores the whole header "+
				"(*h = o); store that way instead. A read is not affected", what, types.ExprString(target)))
	}

	warnField := func(target ast.Expr, addressed bool) {
		selector, store := v.headerFieldStoreOf(target)

		if selector == nil || !addressed && v.headerPropertyServes(selector, store) || !store.isField && !isViewedHeader(store.header) {
			return
		}

		if addressed {
			warn(selector, "a store through &")
		} else {
			warn(selector, "a store to ")
		}
	}

	warnWhole := func(targets ...ast.Expr) {
		for _, target := range targets {
			if target == nil {
				continue
			}

			target = ast.Unparen(target)
			star, isStar := target.(*ast.StarExpr)

			if isStar && headerPointee(v.info.TypeOf(star.X)) != nil && isViewedHeader(v.info.TypeOf(star)) || v.viewedStructHeader(target) {
				warn(target, "a store by range or select to ")
			}
		}
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				warnField(node.X, true)
			}
		case *ast.AssignStmt:
			for _, target := range node.Lhs {
				warnField(target, false)
			}
		case *ast.RangeStmt:
			if node.Tok == token.ASSIGN {
				warnWhole(node.Key, node.Value)
			}
		case *ast.CommClause:
			if receive, isAssign := node.Comm.(*ast.AssignStmt); isAssign && receive.Tok == token.ASSIGN {
				warnWhole(receive.Lhs...)
			}
		case *ast.IncDecStmt:
			warnField(node.X, false)
		}

		return true
	})
}

// headerFieldStoreTarget renders a marked store target as the generated property, `h.Len`, and records its struct type.
func (v *Visitor) headerFieldStoreTarget(selectorExpr *ast.SelectorExpr, store *headerFieldStore) string {
	// Rendering the pointer may lift an unnamed header struct to the C# type the record then names.
	pointer := v.headerFieldStorePointer(store)

	v.recordFieldAccessType(store.header)

	return fmt.Sprintf("%s.%s", pointer, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
}

// headerFieldStorePointer renders the pointer to the header a field store goes through, `h`, or `w.sliceHeader` for a
// promoted field, each pointer on the walk but the last read through its Value.
func (v *Visitor) headerFieldStorePointer(store *headerFieldStore) string {
	if store.isField {
		return v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: store.pointer}, DefaultUnaryExprContext())
	}

	if len(store.embeds) == 0 {
		return v.headerPointer(store.pointer)
	}

	rendered := v.convExpr(store.pointer, nil)
	owner := v.info.TypeOf(store.pointer)

	// A pointer parameter or receiver is already the `ref` alias of what it points at.
	if ptr, isPointer := owner.Underlying().(*types.Pointer); isPointer && v.exprIsReceiverOrDerefdPointerParam(store.pointer) {
		owner = ptr.Elem()
	}

	for _, embed := range store.embeds {
		if ptr, isPointer := owner.Underlying().(*types.Pointer); isPointer {
			rendered += ".Value"
			owner = ptr.Elem()
		}

		name := getCoreSanitizedIdentifier(embed.Name())

		if fieldCollidesWithOwnerType(embed.Name(), owner) {
			name = typeCollidingFieldName(name)
		}

		rendered += "." + name
		owner = embed.Type()
	}

	return rendered
}

// headerStoredThroughParam reports whether body stores through the pointer parameter (or receiver) obj into a slice's
// or string's header: `*h = o`, `h.Len = n`, `h.Len++`. The usual pointer-parameter form, the entry alias `ref var h =
// ref Ꮡh.DerefOrNull()` or a bare C# `ref`, writes the box's copy. Such a parameter is declared as the pointer-typed
// local addressTakenPointerParams describes, so its body stores as it would through any local pointer.
func headerStoredThroughParam(body *ast.BlockStmt, obj types.Object, info *types.Info) bool {
	pointer, isPointer := types.Unalias(obj.Type()).(*types.Pointer)

	if !isPointer || !isSliceOrStringHeaderStruct(pointer.Elem()) {
		return false
	}

	throughParam := func(target ast.Expr) bool {
		var through ast.Expr

		if star, isStar := ast.Unparen(target).(*ast.StarExpr); isStar {
			through = ast.Unparen(star.X)
		} else if _, store := headerFieldThroughPointer(target, info); store != nil {
			through = store.pointer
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
