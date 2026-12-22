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
//     (headerStoredThroughParam);
//   - the pointer is rendered as a ж<H> (headerPointer): a DEFINED pointer type's wrapper struct is cast to its box,
//     and a field promoted through an embedded *H names the embedded pointer.
//
// A store through a FIELD'S ADDRESS (`p := &h.Len; *p = n`) reaches no box and is not committed; golib's header box
// panics by name at its next access, and says nothing if there is none. The conversion warns where the address is taken,
// and at a field store no property serves (GO2CS2029, reportLostHeaderStores).
//
// An interface's header is two unsafe.Pointers, a shape other structs have too (the runtime's listNode links one), so the
// shape alone does not decide it: the struct must be one its package views an interface through (isInterfaceHeaderView).
//
// The other way, a slice or a string stored through a pointer converted from a header of the program's own,
// `p := (*[]byte)(unsafe.Pointer(&h)); *p = b`, stays with p: golib's HeaderValueBox follows the header, and is not
// followed by it. The conversion warns at the store (GO2CS2029, reportLostHeaderValueStores).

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
	interfaceHeaderViews   []types.Type
)

// isInterfaceHeaderView reports whether t is a struct laid out as an interface's header (isInterfaceHeaderStruct), named
// or not, that the package being converted reinterprets an interface variable as somewhere,
// `(*eface)(unsafe.Pointer(&i))` with i an interface.
func isInterfaceHeaderView(t types.Type) bool {
	if t == nil {
		return false
	}

	if !isInterfaceHeaderStruct(t) {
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
		interfaceHeaderViews = nil

		for _, file := range loaded.Syntax {
			ast.Inspect(file, func(node ast.Node) bool {
				if call, isCall := node.(*ast.CallExpr); isCall {
					if view := interfaceViewTarget(call, loaded.TypesInfo); view != nil {
						interfaceHeaderViews = append(interfaceHeaderViews, view)
					}
				}

				return true
			})
		}
	}

	return slices.ContainsFunc(interfaceHeaderViews, func(view types.Type) bool {
		return types.Identical(view, genericOrigin(t))
	})
}

// genericOrigin answers the generic type t instantiates, or t itself.
func genericOrigin(t types.Type) types.Type {
	if named, isNamed := types.Unalias(t).(*types.Named); isNamed {
		return named.Origin()
	}

	return t
}

// interfaceViewTarget answers H of a conversion `(*H)(unsafe.Pointer(&x))`, x an interface; nil for any other call.
func interfaceViewTarget(call *ast.CallExpr, info *types.Info) types.Type {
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

	word, isCall := ast.Unparen(call.Args[0]).(*ast.CallExpr)

	if !isCall || !isConversion(word) || !isBasicKind(info.TypeOf(word.Fun), types.UnsafePointer) {
		return nil
	}

	address, isAddress := ast.Unparen(word.Args[0]).(*ast.UnaryExpr)

	if !isAddress || address.Op != token.AND || !types.IsInterface(info.TypeOf(address.X)) {
		return nil
	}

	return genericOrigin(pointer.Elem())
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
		selector, store := headerFieldThroughPointer(target, v.info)

		if selector == nil || !isInterfaceHeaderView(store.header) || !v.headerEmbedsServe(store) {
			continue
		}

		var box string

		if _, isIdent := store.pointer.(*ast.Ident); isIdent && len(store.embeds) == 0 {
			box = v.headerPointer(store.pointer)
		} else {
			if hoist == nil {
				continue
			}

			box = v.getTempVarName("header")
			hoist(box, v.headerFieldStorePointer(store))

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
// memory only while the box it was read from lives, so golib keeps that box alive across the commit. An o of another
// type, an unnamed struct assignable to H, converts at the call, which then spells its type argument.
func (v *Visitor) headerStore(lhs ast.Expr, rhs ast.Expr) (string, bool) {
	box, isHeader := v.headerStoreBox(lhs)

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

// headerStoreBox renders the pointer h of a whole-header store target `*h`; ok is false for any other target. An
// h whose type is a type parameter, `P ~*H`, is not one: its C# type infers no box, so the store keeps its emission. A
// header that is a field of a viewed struct, `o.h = v`, is stored through its address, `&o.h` (viewedStructHeader).
func (v *Visitor) headerStoreBox(lhs ast.Expr) (string, bool) {
	if field := ast.Unparen(lhs); v.viewedStructHeader(field) {
		return v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: field}, DefaultUnaryExprContext()), true
	}

	star, isStar := ast.Unparen(lhs).(*ast.StarExpr)

	if !isStar || !isCommittedHeaderStruct(v.info.TypeOf(star)) {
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

	if ptr, isPointer := t.Underlying().(*types.Pointer); isPointer && isCommittedHeaderStruct(ptr.Elem()) {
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

		if selector == nil {
			continue
		}

		// An interface's header keeps its field properties and is committed after the statement.
		if !isSliceOrStringHeaderStruct(store.header) || !v.headerPropertyServes(selector, store) {
			continue
		}

		if v.headerFieldStores == nil {
			v.headerFieldStores = map[*ast.SelectorExpr]*headerFieldStore{}
		}

		v.headerFieldStores[selector] = store
	}
}

// headerFieldStoreCommits reports whether the emission of a header field store reaches the variable: an interface's
// header is committed by the statement that follows, any other by the generated property.
func (v *Visitor) headerFieldStoreCommits(selector *ast.SelectorExpr, store *headerFieldStore) bool {
	if isSliceOrStringHeaderStruct(store.header) {
		return v.headerPropertyServes(selector, store)
	}

	return v.headerEmbedsServe(store)
}

// headerEmbedsServe reports whether this package can name each embedded field a promoted store's walk passes.
func (v *Visitor) headerEmbedsServe(store *headerFieldStore) bool {
	return !slices.ContainsFunc(store.embeds, func(embed *types.Var) bool { return !embed.Exported() && embed.Pkg() != v.pkg })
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

	return v.headerEmbedsServe(store)
}

// The types a package converts an unsafe.Pointer to a pointer to, for each package asked about during the conversion of one
// loaded package.
var (
	viewedTypesOf *packages.Package
	viewedTypes   map[*packages.Package][]types.Type
)

// isViewedHeader reports whether the package being converted, or the one that declares header, converts an unsafe.Pointer
// to a pointer to header (for an interface's, isInterfaceHeaderView), or header is one of reflect's two, which exist for
// that. Any other struct of the shape is a plain struct as far as those two packages show, and a store to it needs no commit.
func isViewedHeader(header types.Type) bool {
	named, isNamed := types.Unalias(header).(*types.Named)

	return isNamed && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "reflect" || isInterfaceHeaderView(header) || isViewedType(header)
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
// with no commit to follow: the field's address, a store no generated property serves, a whole header a range or a
// select's receive assigns, and a field of an interface's header a for clause assigns.
func (v *Visitor) reportLostHeaderStores(file *ast.File) {
	warn := func(target ast.Expr, what string) {
		reportWarningDiagnostic(v.fset.Position(target.Pos()).String(), diagnosticHeaderStoreLost, fmt.Sprintf(
			"%s%s does not reach the slice, string or interface its header is a view of: the converted header is a copy, written back "+
				"only by an assignment that names the field through the header pointer (h.Len = n) or stores the whole header "+
				"(*h = o); store that way instead. A read is not affected", what, types.ExprString(target)))
	}

	warnField := func(target ast.Expr, addressed bool) {
		selector, store := v.headerFieldStoreOf(target)

		if selector == nil || !addressed && v.headerFieldStoreCommits(selector, store) || !store.isField && !isViewedHeader(store.header) {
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
		case *ast.ForStmt:
			// An init or post clause has no room for the statement that commits an interface's header.
			for _, clause := range []ast.Stmt{node.Init, node.Post} {
				if assign, isAssign := clause.(*ast.AssignStmt); isAssign {
					for _, target := range assign.Lhs {
						if selector, store := headerFieldThroughPointer(target, v.info); selector != nil && isInterfaceHeaderView(store.header) {
							warn(selector, "a store in a for clause to ")
						}
					}
				}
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

// reportLostHeaderValueStores warns (GO2CS2029) at each place in file where a slice or a string is stored through a pointer
// converted, in the same file, from the address of a header the program built. Where the header is itself a view of a slice
// or string variable the store reaches that variable, so a pointer whose origin is not seen is not warned about.
func (v *Visitor) reportLostHeaderValueStores(file *ast.File) {
	var assigned map[types.Object][]ast.Expr

	// The values a local pointer variable is given, by its object.
	valuesOf := func(ident *ast.Ident) []ast.Expr {
		if assigned == nil {
			assigned = map[types.Object][]ast.Expr{}

			add := func(name ast.Expr, value ast.Expr) {
				if ident, isIdent := ast.Unparen(name).(*ast.Ident); isIdent {
					if obj := v.info.ObjectOf(ident); obj != nil {
						assigned[obj] = append(assigned[obj], value)
					}
				}
			}

			ast.Inspect(file, func(node ast.Node) bool {
				switch node := node.(type) {
				case *ast.AssignStmt:
					if len(node.Lhs) == len(node.Rhs) {
						for i := range node.Lhs {
							add(node.Lhs[i], node.Rhs[i])
						}
					}
				case *ast.ValueSpec:
					if len(node.Names) == len(node.Values) {
						for i := range node.Names {
							add(node.Names[i], node.Values[i])
						}
					}
				}

				return true
			})
		}

		return assigned[v.info.ObjectOf(ident)]
	}

	// The expression whose address pointer is, through conversions and local variables; nil where it is not seen.
	var addressed func(pointer ast.Expr, seen []types.Object) ast.Expr

	addressed = func(pointer ast.Expr, seen []types.Object) ast.Expr {
		switch pointer := ast.Unparen(pointer).(type) {
		case *ast.UnaryExpr:
			if pointer.Op == token.AND {
				return ast.Unparen(pointer.X)
			}
		case *ast.CallExpr:
			if len(pointer.Args) != 1 {
				return nil
			}

			if fun := v.info.Types[pointer.Fun]; fun.IsType() {
				return addressed(pointer.Args[0], seen)
			} else if fun.IsBuiltin() && types.ExprString(pointer.Fun) == "new" {
				return pointer.Args[0]
			}
		case *ast.Ident:
			obj := v.info.ObjectOf(pointer)

			if obj == nil || slices.Contains(seen, obj) {
				return nil
			}

			for _, value := range valuesOf(pointer) {
				if variable := addressed(value, append(seen, obj)); variable != nil {
					return variable
				}
			}
		}

		return nil
	}

	warnStore := func(targets ...ast.Expr) {
		for _, target := range targets {
			if target == nil {
				continue
			}

			star, isStar := ast.Unparen(target).(*ast.StarExpr)

			if !isStar || !isSliceOrString(v.info.TypeOf(star)) {
				continue
			}

			if header := addressed(star.X, nil); header != nil && isHeaderMemoryOf(v.info.TypeOf(header), v.info.TypeOf(star)) {
				reportWarningDiagnostic(v.fset.Position(target.Pos()).String(), diagnosticHeaderStoreLost, fmt.Sprintf(
					"a store to %s does not reach the header it points to, %s: the converted pointer reads the slice or string the "+
						"header's words name, and keeps one stored through it to itself. Store the header's own fields instead. A read, and "+
						"a store to an element, are not affected", types.ExprString(target), types.ExprString(header)))
			}
		}
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			warnStore(node.Lhs...)
		case *ast.RangeStmt:
			warnStore(node.Key, node.Value)
		}

		return true
	})
}

func isSliceOrString(t types.Type) bool {
	if t == nil {
		return false
	}

	if _, isSlice := t.Underlying().(*types.Slice); isSlice {
		return true
	}

	basic, isBasic := t.Underlying().(*types.Basic)

	return isBasic && basic.Kind() == types.String
}

// isHeaderMemoryOf reports whether golib reads a slice or string of type value out of a header of type t (HeaderValues):
// a uintptr, an unsafe.Pointer or a pointer and one or two integers of a word; a string and an integer, for a slice only;
// or an array of uintptr.
func isHeaderMemoryOf(t types.Type, value types.Type) bool {
	if t == nil {
		return false
	}

	isWord := func(t types.Type, kinds ...types.BasicKind) bool {
		basic, isBasic := types.Unalias(t).(*types.Basic)

		return isBasic && slices.Contains(kinds, basic.Kind())
	}

	if array, isArray := t.Underlying().(*types.Array); isArray {
		return isWord(array.Elem(), types.Uintptr)
	}

	st, isStruct := t.Underlying().(*types.Struct)

	if !isStruct || st.NumFields() < 2 || st.NumFields() > 3 {
		return false
	}

	for i := 1; i < st.NumFields(); i++ {
		if !isWord(st.Field(i).Type(), types.Int, types.Uint, types.Uintptr, types.Int64, types.Uint64) {
			return false
		}
	}

	first := types.Unalias(st.Field(0).Type())

	if isWord(first, types.String) {
		_, isSlice := value.Underlying().(*types.Slice)

		return isSlice && st.NumFields() == 2
	}

	_, isPointer := first.(*types.Pointer)

	return isPointer || isWord(first, types.UnsafePointer, types.Uintptr)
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
