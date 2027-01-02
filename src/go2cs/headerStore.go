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
	"strings"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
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
// The address of a slice header's length or capacity, `p := &h.Len`, is a pointer to that word of the slice variable
// (golib's SliceWordBox), so a store through it is one to the slice. A store through the address of any other field reaches
// no box and is not committed; golib's header box panics by name at its next access, and says nothing if there is none. The
// conversion warns where that address is taken, and at a field store no property serves (GO2CS2029, reportLostHeaderStores).
// Generic code stores through a *T as through any such pointer, `*p = v` (mayBeViewedTypeParam).
//
// An interface's header is two unsafe.Pointers, a shape other structs have too (the runtime's listNode links one), so the
// shape alone does not decide it: the struct must be one that this package, or the one that declares it, reads memory as
// (isInterfaceHeaderView).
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

// isTypedHeaderView reports whether t is a struct laid out as a slice's or a string's header whose Data is a pointer to an
// element, `struct{ Data *byte; Len, Cap int }`, that the package being converted, or the one that declares t, reads memory
// as (isViewedType). Many a struct starts with a pointer and two ints, so the shape alone does not decide it.
func isTypedHeaderView(t types.Type) bool {
	if t == nil {
		return false
	}

	st, isStruct := t.Underlying().(*types.Struct)

	if !isStruct || st.NumFields() < 2 || st.NumFields() > 3 {
		return false
	}

	// A node of a list, `struct{ next *node; v int }`, has the layout too, and no slice's elements are its own header.
	if pointer, isPointer := types.Unalias(st.Field(0).Type()).(*types.Pointer); !isPointer || types.Identical(pointer.Elem(), t) {
		return false
	}

	for i := 1; i < st.NumFields(); i++ {
		if !isBasicKind(st.Field(i).Type(), types.Int) {
			return false
		}
	}

	return isViewedType(t)
}

// isSharedShapeHeaderView reports whether t is a header whose shape other structs have too, so that go2cs-gen gives it no
// committing setter, and the statement that stores one of its fields is followed by the commit.
func isSharedShapeHeaderView(t types.Type) bool {
	return isInterfaceHeaderView(t) || isTypedHeaderView(t) || isOneWordView(t)
}

// isOneWordView reports whether t is a struct of one field, a pointer or a func, that the package being converted, or the
// one that declares t, reads memory as: `(*struct{ f func() })(unsafe.Pointer(&word)).f`, over a variable that holds the
// func's or the pointer's number (golib's PointerWordViews.cs).
func isOneWordView(t types.Type) bool {
	if t == nil {
		return false
	}

	st, isStruct := t.Underlying().(*types.Struct)

	if !isStruct || st.NumFields() != 1 {
		return false
	}

	field := st.Field(0).Type()
	_, isFunc := field.Underlying().(*types.Signature)
	_, isSlice := field.Underlying().(*types.Slice)

	return (isFunc || !isSlice && isPointerWordPointee(field)) && isViewedType(t)
}

// isInterfaceHeaderView reports whether t is a struct laid out as an interface's header (isInterfaceHeaderStruct), named
// or not, that the package being converted, or the one that declares t, reinterprets memory as somewhere:
// `(*eface)(unsafe.Pointer(&i))`, or `(*eface)(unsafe.Pointer(p))` with p a *any or an unsafe.Pointer that was handed in.
// What the memory holds cannot always be read off the source, and on a pointer that is no view of an interface the commit is
// a call that does nothing.
func isInterfaceHeaderView(t types.Type) bool {
	return t != nil && isInterfaceHeaderStruct(t) && isViewedType(t)
}

// genericOrigin answers the generic type t instantiates, or t itself.
func genericOrigin(t types.Type) types.Type {
	if named, isNamed := types.Unalias(t).(*types.Named); isNamed {
		return named.Origin()
	}

	return t
}

// isCommittedHeaderStruct reports whether a store through a pointer to t must commit: t is a slice's or string's header,
// or a struct an interface is viewed through (isInterfaceHeaderView).
func isCommittedHeaderStruct(t types.Type) bool {
	return isSliceOrStringHeaderStruct(t) || isSharedShapeHeaderView(t)
}

// interfaceHeaderTarget is a store target of an assignment that is a field of an interface's header.
type interfaceHeaderTarget struct {
	selector *ast.SelectorExpr
	store    *headerFieldStore

	// ahead says that the header's pointer is evaluated into a variable ahead of the statement: the commit names the
	// pointer again, so it must be a plain variable, and one that the statement does not assign.
	ahead bool
}

// interfaceHeaderTargets answers the targets among an assignment's that are fields of an interface's header and are
// committed after it. It answers none where another target may be the interface itself (overwritesViewed).
func (v *Visitor) interfaceHeaderTargets(targets []ast.Expr) (headers []interfaceHeaderTarget) {
	if v.overwritesViewed(targets) {
		return nil
	}

	for _, target := range targets {
		selector, store := headerFieldThroughPointer(target, v.info)

		if selector == nil || !isSharedShapeHeaderView(store.header) || !v.headerEmbedsServe(store) {
			continue
		}

		ident, isIdent := store.pointer.(*ast.Ident)
		assigned := isIdent && slices.ContainsFunc(targets, func(other ast.Expr) bool {
			name, isName := ast.Unparen(other).(*ast.Ident)
			return isName && v.info.ObjectOf(name) == v.info.ObjectOf(ident)
		})

		headers = append(headers, interfaceHeaderTarget{selector, store, !isIdent || assigned || len(store.embeds) > 0})
	}

	return headers
}

// overwritesViewed reports whether an assignment with a field of an interface's header among its targets has another
// target that may be that interface, `e.rtype, i = t, other`, or its whole header. The commit after the statement would
// write the header over it, so such a statement is not committed, and warned about (reportLostHeaderStores). A local whose
// address nothing takes is no such target: no header is a view of it.
func (v *Visitor) overwritesViewed(targets []ast.Expr) bool {
	isHeaderField := func(target ast.Expr) bool {
		selector, store := headerFieldThroughPointer(target, v.info)
		return selector != nil && isSharedShapeHeaderView(store.header)
	}

	return slices.ContainsFunc(targets, isHeaderField) && slices.ContainsFunc(targets, func(target ast.Expr) bool {
		if isHeaderField(target) || types.ExprString(target) == "_" {
			return false
		}

		if ident, isIdent := ast.Unparen(target).(*ast.Ident); isIdent && !v.varAddressTaken(v.info.ObjectOf(ident)) {
			return false
		}

		// A map's element has no address.
		if index, isIndex := ast.Unparen(target).(*ast.IndexExpr); isIndex {
			if _, isMap := underlyingOf(v.info.TypeOf(index.X)).(*types.Map); isMap {
				return false
			}
		}

		targetType := v.info.TypeOf(target)
		return targetType != nil && (isSharedShapeHeaderView(targetType) || holdsViewed(targetType))
	})
}

// holdsViewed reports whether t is an interface, a slice or a string, or an array or a struct with one in it.
func holdsViewed(t types.Type) bool {
	switch under := t.Underlying().(type) {
	case *types.Interface, *types.Slice:
		return true
	case *types.Basic:
		return under.Kind() == types.String
	case *types.Array:
		return holdsViewed(under.Elem())
	case *types.Struct:
		for i := range under.NumFields() {
			if holdsViewed(under.Field(i).Type()) {
				return true
			}
		}
	}

	return false
}

// interfaceHeaderFieldCommits answers the statements that commit an assignment's stores to fields of an interface's
// header, `e.rtype = r`, one per header pointer: they follow the assignment, whose own emission is unchanged. A pointer
// that the commit cannot name again (`(*eface)(unsafe.Pointer(&i)).data = d`) is given to hoist, which evaluates it into a
// variable ahead of the statement, and the target's selector then reads that (convSelectorExpr).
func (v *Visitor) interfaceHeaderFieldCommits(headers []interfaceHeaderTarget, hoist func(name string, value string)) []string {
	var commits []string

	for _, header := range headers {
		box := ""

		if !header.ahead {
			box = v.headerPointer(header.store.pointer)
		} else {
			box = v.getTempVarName("header")
			hoist(box, v.headerFieldStorePointer(header.store))

			if v.headerFieldStoreBoxes == nil {
				v.headerFieldStoreBoxes = map[*ast.SelectorExpr]string{}
			}

			v.headerFieldStoreBoxes[header.selector] = box
		}

		if commit := fmt.Sprintf("%s.Commit(%s);", headerStoreClass, box); !slices.Contains(commits, commit) {
			commits = append(commits, commit)
		}
	}

	return commits
}

// isCommittedPointee reports whether a whole store through a pointer to t is written back by golib: t is a slice's or
// string's header, a struct an interface is viewed through (isInterfaceHeaderView), a pointer word this
// package views through an unsafe.Pointer (isPointerWordPointee), or a func it views another func as (isViewedFunc).
func isCommittedPointee(t types.Type) bool {
	return isCommittedHeaderStruct(t) || isViewedPointerWord(t) || isViewedFunc(t) || mayBeViewedTypeParam(t)
}

// isViewedFunc reports whether t is a func type that a variable of another func type is read as:
// `p := (*func(int) uintptr)(unsafe.Pointer(&f)); *p = g` (golib's FuncViewBox).
func isViewedFunc(t types.Type) bool {
	if t == nil {
		return false
	}

	_, isFunc := t.Underlying().(*types.Signature)
	return isFunc && isViewedType(t)
}

// isViewedInterfaceWords reports whether t is the [2]unsafe.Pointer this package views an interface as (golib's
// InterfaceWordsBox). A whole store of one is the array's own Assign, which tells the box, and not headerStore's.
func isViewedInterfaceWords(t types.Type) bool {
	array, isArray := types.Unalias(t).(*types.Array)
	return isArray && array.Len() == 2 && isBasicKind(array.Elem(), types.UnsafePointer) && isViewedType(t)
}

// mayBeViewedTypeParam reports whether t is a type parameter that a view can be handed to generic code as: `func set[T any](p
// *T, v T) { *p = v }` stores through a **int32 over a *Enum, or through a header's pointer. One whose type set holds numbers,
// strings and bools alone cannot be: no view has such a pointee.
func mayBeViewedTypeParam(t types.Type) bool {
	if t == nil {
		return false
	}

	typeParam, isTypeParam := types.Unalias(t).(*types.TypeParam)

	if !isTypeParam {
		return false
	}

	iface, isIface := typeParam.Constraint().Underlying().(*types.Interface)

	return !isIface || typeSetMayHold(iface, 0, func(term types.Type) bool {
		basic, isBasic := term.(*types.Basic)
		return !isBasic || basic.Kind() == types.UnsafePointer
	})
}

func isViewedPointerWord(t types.Type) bool {
	return isPointerWordPointee(t) && isViewedType(t)
}

// isViewedWordSlice reports whether t is a slice of unsafe.Pointer words that this package converts an unsafe.Pointer to a
// pointer to.
func isViewedWordSlice(t types.Type) bool {
	if t == nil {
		return false
	}

	_, isSlice := types.Unalias(t).(*types.Slice)
	return isSlice && isViewedPointerWord(t)
}

// isPointerWordPointee reports whether t is a type a pointer VARIABLE of another type is read as: protobuf's
//
//	vp := (**int32)(p)                          // over a field of type *Enum, `type Enum int32`
//	*vp = new(int32)
//	*(**T)(unsafe.Pointer(&up)) = &x            // over a variable of type unsafe.Pointer
//	*(**T)(unsafe.Pointer(&u)) = &x             // over a variable of type uintptr, which holds a pointer's number
//	*(*[]pointer)(p) = append(*(*[]pointer)(p), v)   // over a field of type []*Msg, `type pointer struct{ p unsafe.Pointer }`
//
// The variable holds an object of its own type, so golib answers a view that is told of a store (PointerWordViews.cs). t is
// a pointer, a type defined over one, or a slice of unsafe.Pointer or of a struct that is one.
func isPointerWordPointee(t types.Type) bool {
	switch t := types.Unalias(t).(type) {
	case *types.Pointer:
		return !isBasicKind(t.Elem(), types.UnsafePointer)
	case *types.Named:
		pointer, isPointer := t.Underlying().(*types.Pointer)
		return isPointer && !isBasicKind(pointer.Elem(), types.UnsafePointer)
	case *types.Slice:
		return isOneUnsafePointer(t.Elem())
	}

	return false
}

// isOneUnsafePointer reports whether t is unsafe.Pointer, or a struct of one field that is.
func isOneUnsafePointer(t types.Type) bool {
	for {
		switch under := t.Underlying().(type) {
		case *types.Basic:
			return under.Kind() == types.UnsafePointer
		case *types.Struct:
			if under.NumFields() != 1 {
				return false
			}

			t = under.Field(0).Type()
		default:
			return false
		}
	}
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

	if star, isStar := ast.Unparen(rhs).(*ast.StarExpr); isStar && isCommittedHeaderStruct(v.info.TypeOf(lhs)) && typeArg == "" && !v.exprIsReceiverOrDerefdPointerParam(ast.Unparen(star.X)) {
		return fmt.Sprintf("%s.Copy(%s, %s);", headerStoreClass, box, v.headerPointer(ast.Unparen(star.X))), true
	}

	if values := v.appendedInPlace(lhs, rhs); len(values) > 0 {
		return fmt.Sprintf("%s.AppendSlot(%s, %s);", headerStoreClass, box, strings.Join(values, ", ")), true
	}

	// A pointer parameter that is read through a `ref` alias is stored as its box.
	identContext := DefaultIdentContext()
	source := types.Unalias(v.info.TypeOf(rhs))
	_, isPointer := source.Underlying().(*types.Pointer)
	identContext.isPointer = isPointer || v.typeIsErasedPointerCore(source)

	return v.headerStoreCall(v.info.TypeOf(lhs), source, box, v.convExpr(ast.Unparen(rhs), []ExprContext{identContext})) + ";", true
}

// headerStoreValue is headerStore for a value of type source that is rendered already, a range's or a select's.
func (v *Visitor) headerStoreValue(lhs ast.Expr, source types.Type, value string) (string, bool) {
	box, isHeader := v.headerStoreBox(lhs)

	if !isHeader {
		return "", false
	}

	return v.headerStoreCall(v.info.TypeOf(lhs), source, box, value) + ";", true
}

// headerStoreCall renders the call that stores value, of type source, through box, a pointer to a header.
func (v *Visitor) headerStoreCall(header, source types.Type, box, value string) string {
	return fmt.Sprintf("%s%s(%s, %s)", v.headerStoreMethod(header), v.headerStoreTypeArg(header, source), box, value)
}

// headerFieldCommitAfter is the statement, led by its space, that commits a range's or a select's store to a field of an
// interface's header, or "" for any other target and for a header the statement cannot name again, whose next access panics.
func (v *Visitor) headerFieldCommitAfter(target ast.Expr) string {
	if headers := v.interfaceHeaderTargets([]ast.Expr{target}); len(headers) == 1 && !headers[0].ahead {
		return " " + v.interfaceHeaderFieldCommits(headers, nil)[0]
	}

	return ""
}

// appendedInPlace renders the values of `*p = append(*p, values)`, p a pointer to a slice of unsafe.Pointer words that calls
// nothing, so that golib appends to the variable p views instead of reading and storing all of it: protobuf appends each
// message it decodes so. It answers nothing for any other store.
func (v *Visitor) appendedInPlace(lhs ast.Expr, rhs ast.Expr) []string {
	call, isCall := ast.Unparen(rhs).(*ast.CallExpr)

	if !isCall || call.Ellipsis.IsValid() || len(call.Args) < 2 || !v.info.Types[call.Fun].IsBuiltin() || types.ExprString(call.Fun) != "append" ||
		!isViewedWordSlice(v.info.TypeOf(lhs)) || types.ExprString(ast.Unparen(call.Args[0])) != types.ExprString(ast.Unparen(lhs)) {
		return nil
	}

	callsOther := false

	ast.Inspect(lhs, func(node ast.Node) bool {
		if inner, isCall := node.(*ast.CallExpr); isCall && !v.info.Types[inner.Fun].IsType() {
			callsOther = true
		}

		return !callsOther
	})

	if callsOther {
		return nil
	}

	element := types.Unalias(v.info.TypeOf(lhs)).(*types.Slice).Elem()
	var values []string

	for _, arg := range call.Args[1:] {
		if !types.Identical(v.info.TypeOf(arg), element) {
			return nil
		}

		values = append(values, v.convExpr(arg, nil))
	}

	return values
}

// headerStoreMethod names golib's committing store for a value of type t: a pointer or a slice may be nil, which the box's
// Value refuses to name, and a type parameter's value may also be an array, which is stored in place.
func (v *Visitor) headerStoreMethod(t types.Type) string {
	if _, isTypeParam := types.Unalias(t).(*types.TypeParam); isTypeParam {
		return v.golibCall(typeParamValueAssign)
	} else if isPointerWordPointee(t) || isViewedFunc(t) || isOneWordView(t) {
		return headerStoreClass + ".StoreSlot"
	}

	return headerStoreClass + ".Store"
}

// headerStoreTypeArg spells HeaderStore.Store's type argument where C# cannot infer it: the stored value's type is not
// the header's own.
func (v *Visitor) headerStoreTypeArg(header types.Type, value types.Type) string {
	if value == nil || types.Identical(value, header) {
		return ""
	}

	return fmt.Sprintf("<%s>", v.getCSharpTypeName(header))
}

// headerStoreBox renders the pointer h of a whole-header store target `*h`; ok is false for any other target. A
// header that is a field of a viewed struct, `o.h = v`, is stored through its address, `&o.h` (viewedStructHeader).
func (v *Visitor) headerStoreBox(lhs ast.Expr) (string, bool) {
	if field := ast.Unparen(lhs); v.viewedStructHeader(field) {
		return v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: field}, DefaultUnaryExprContext()), true
	}

	if !v.isHeaderStoreTarget(lhs) {
		return "", false
	}

	return v.headerPointer(ast.Unparen(ast.Unparen(lhs).(*ast.StarExpr).X)), true
}

// isHeaderStoreTarget reports whether headerStoreBox has a pointer for the target, and renders nothing.
func (v *Visitor) isHeaderStoreTarget(lhs ast.Expr) bool {
	if v.viewedStructHeader(ast.Unparen(lhs)) {
		return true
	}

	star, isStar := ast.Unparen(lhs).(*ast.StarExpr)

	if !isStar || !isCommittedPointee(v.info.TypeOf(star)) {
		return false
	}

	isTypeParam := mayBeViewedTypeParam(v.info.TypeOf(star))

	// A parameter that is lowered to a C# ref is only ever handed a variable's address (isViewHanded).
	ident, isIdent := ast.Unparen(star.X).(*ast.Ident)

	return !isTypeParam || !isIdent || !v.paramIsRefLoweredObj(v.info.ObjectOf(ident))
}

// headerPointer renders a pointer to a header struct as its box, a ж<H>. A defined pointer type, `type P *H`, is a
// generated struct around that box, which has no field property and infers no type argument, so it is cast to the box. A
// type parameter, `P ~*H`, hands out its box, `(p?.Box)`; the parentheses keep C# from skipping a store through a nil p.
func (v *Visitor) headerPointer(pointer ast.Expr) string {
	rendered := v.convExpr(pointer, nil)

	if strings.HasSuffix(rendered, "?.Box") {
		return "(" + rendered + ")"
	}

	if typeParam, isTypeParam := types.Unalias(v.info.TypeOf(pointer)).(*types.TypeParam); isTypeParam {
		if _, isPointer := typeParamCorePointer(typeParam); isPointer && !v.typeIsErasedPointerCore(typeParam) {
			return corePointerBox(rendered)
		}
	}

	if _, isDefined := types.Unalias(v.info.TypeOf(pointer)).(*types.Named); isDefined {
		return fmt.Sprintf("((%s)%s)", v.getCSharpTypeName(v.info.TypeOf(pointer).Underlying()), rendered)
	}

	return rendered
}

// headerFieldStore is a store target that is a header struct's own field, reached through a pointer to the header:
// the expression pointer, or the pointer the embedded fields of its struct lead to, `w.Len` with w a struct{ *H }. With
// isField set, pointer is the header itself, a field of a viewed struct, and the store goes through its address; with
// isPromoted set too, the header is embedded there and has no expression: pointer is then the pointer to that struct and
// embeds the embedded field, `o.of(outer.Ꮡhdr).Len`, or, where the header is embedded deeper, the store is only warned of.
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
		store := &headerFieldStore{pointer: selector, header: header, isField: true, isPromoted: true}

		if pointer, embed := v.headerEmbeddedInPointee(selector); embed != nil {
			store.pointer, store.embeds = pointer, []*types.Var{embed}
		}

		return selector, store
	}

	return nil, nil
}

// headerEmbeddedInPointee answers, for a field `o.F` or `(*o).F` promoted from a struct that o's pointee embeds by value,
// o and that embedded field; a nil field for any other selector.
func (v *Visitor) headerEmbeddedInPointee(selector *ast.SelectorExpr) (ast.Expr, *types.Var) {
	pointer := ast.Unparen(selector.X)

	if star, isStar := pointer.(*ast.StarExpr); isStar {
		pointer = ast.Unparen(star.X)
	}

	outer, isPointer := v.info.TypeOf(pointer).Underlying().(*types.Pointer)
	path := v.info.Selections[selector].Index()

	if !isPointer || len(path) != 2 {
		return nil, nil
	}

	st, isStruct := outer.Elem().Underlying().(*types.Struct)

	if !isStruct {
		return nil, nil
	}

	embed := st.Field(path[0])

	if _, embedsPointer := embed.Type().Underlying().(*types.Pointer); embedsPointer {
		return nil, nil
	}

	return pointer, embed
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

	ptr, isPointer := t.Underlying().(*types.Pointer)

	if typeParam, isTypeParam := types.Unalias(t).(*types.TypeParam); isTypeParam {
		ptr, isPointer = typeParamCorePointer(typeParam)
	}

	if isPointer && isCommittedHeaderStruct(ptr.Elem()) {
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
	if store.isPromoted && len(store.embeds) == 0 || fieldAccessCollisions[removeLeadingSanitizationMarker(getCoreSanitizedIdentifier(selector.Sel.Name))] {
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

// A viewFile is a source file as a load reads it: its name, its size and the number of its declarations.
type viewFile struct {
	name         string
	size         int
	declarations int
}

// The declarations that convert an unsafe.Pointer to a pointer, by index, of each file that typesViewedIn has read for
// viewFilesTarget. Each package of a module is loaded with everything it imports, so the same files of the standard library
// are asked about once for each package converted, and few of their declarations convert one. Which do is the same in every
// load of one target; the types are each load's own.
var (
	viewFilesTarget string
	viewFiles       = map[viewFile][]int{}
)

// keepViewFilesOf forgets the files read for another target: a type that a file names can be declared elsewhere there.
func keepViewFilesOf(target string) {
	packageLock.Lock()
	defer packageLock.Unlock()

	if viewFilesTarget != target {
		viewFilesTarget = target
		clear(viewFiles)
	}
}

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

		return slices.ContainsFunc(viewed, func(viewed types.Type) bool {
			return types.Identical(viewed, t) || isNamed && named.TypeArgs().Len() > 0 && genericOrigin(viewed) == named.Origin()
		})
	}

	if viewedIn(loaded) {
		return true
	}

	return isNamed && named.Obj().Pkg() != nil && named.Obj().Pkg() != loaded.Types && viewedIn(loadedPackageInGraph(loaded, named.Obj().Pkg()))
}

// typesViewedIn answers the types pkg's source converts an unsafe.Pointer to a pointer to. The caller holds packageLock.
func typesViewedIn(pkg *packages.Package) []types.Type {
	var viewed []types.Type

	for _, file := range pkg.Syntax {
		var source viewFile

		if pkg.Fset != nil {
			if read := pkg.Fset.File(file.FileStart); read != nil {
				source = viewFile{read.Name(), read.Size(), len(file.Decls)}
			}
		}

		converting, isKnown := viewFiles[source]

		if isKnown {
			for _, i := range converting {
				viewed = append(viewed, typesViewedBy(file.Decls[i], pkg.TypesInfo)...)
			}

			continue
		}

		for i, decl := range file.Decls {
			if views := typesViewedBy(decl, pkg.TypesInfo); len(views) > 0 {
				viewed = append(viewed, views...)
				converting = append(converting, i)
			}
		}

		if source.name != "" {
			viewFiles[source] = converting
		}
	}

	return viewed
}

// typesViewedBy answers the types a declaration converts an unsafe.Pointer to a pointer to.
func typesViewedBy(decl ast.Decl, info *types.Info) []types.Type {
	var viewed []types.Type

	ast.Inspect(decl, func(node ast.Node) bool {
		call, isCall := node.(*ast.CallExpr)

		if !isCall || len(call.Args) != 1 || !info.Types[call.Fun].IsType() {
			return true
		}

		source := info.TypeOf(call.Args[0])

		if source == nil {
			return true
		}

		basic, isBasic := source.Underlying().(*types.Basic)

		if ptr, isPointer := info.TypeOf(call.Fun).Underlying().(*types.Pointer); isPointer && isBasic && basic.Kind() == types.UnsafePointer {
			viewed = append(viewed, ptr.Elem())
		}

		return true
	})

	return viewed
}

// hasTypeParamPointee reports whether parameter i of signature is a pointer to, or a slice of, a type parameter, or a type
// parameter itself: `func set[T any](p *T, v T) { *p = v }` stores through p as through any pointer. A parameter of the type P
// under `P ~**int32` names its pointee, as a **int32 does.
func hasTypeParamPointee(signature *types.Signature, i int) bool {
	if signature.Params().Len() == 0 {
		return false
	}

	declared := paramAt(signature, i)

	if typeParam, isTypeParam := types.Unalias(declared).(*types.TypeParam); isTypeParam {
		if pointer, isPointer := typeParamCorePointer(typeParam); isPointer {
			declared = pointer
		}
	}

	return reachesTypeParam(declared)
}

// paramAt answers the type of the parameter that takes argument i of a call: the last one's, a slice, for a variadic one's.
func paramAt(signature *types.Signature, i int) types.Type {
	params := signature.Params()
	return params.At(min(i, params.Len()-1)).Type()
}

// isAddressExpr reports whether value is an address taken there and then, `&x`.
func isAddressExpr(value ast.Expr) bool {
	unary, isUnary := ast.Unparen(value).(*ast.UnaryExpr)

	return isUnary && unary.Op == token.AND
}

// isSliceHeaderCount reports whether field, the type of a field of header, is that of a slice header's length or capacity as
// golib points at them in the slice variable: an int.
func isSliceHeaderCount(header types.Type, field types.Type) bool {
	st, isStruct := header.Underlying().(*types.Struct)

	return isStruct && isSliceOrStringHeaderStruct(header) && st.NumFields() == 3 && types.Identical(field, types.Typ[types.Int])
}

// reachesTypeParam reports whether t is a type parameter, or a pointer to or a slice of one, at any depth.
func reachesTypeParam(t types.Type) bool {
	for {
		switch elem := types.Unalias(t).(type) {
		case *types.TypeParam:
			return true
		case *types.Pointer:
			t = elem.Elem()
		case *types.Slice:
			t = elem.Elem()
		default:
			return false
		}
	}
}

// genericStoresCommit reports whether generic code tells golib of its stores through a pointer declared as declared: a *T, a
// P under `P ~*T` with T a type parameter (mayBeViewedTypeParam), or an element of a slice of these.
func genericStoresCommit(declared types.Type) bool {
	for {
		slice, isSlice := types.Unalias(declared).(*types.Slice)

		if !isSlice {
			break
		}

		declared = slice.Elem()
	}

	pointer, isPointer := types.Unalias(declared).(*types.Pointer)

	if typeParam, isTypeParam := types.Unalias(declared).(*types.TypeParam); isTypeParam {
		pointer, isPointer = typeParamCorePointer(typeParam)
	}

	return isPointer && mayBeViewedTypeParam(pointer.Elem())
}

// genericElements answers, for a composite literal of a generic type, the values whose place in the type is declared with a
// type parameter and may store through it unseen (genericStoresCommit): vs in list[*int32]{vs}, `type list[T any] struct{ s []T }`.
func (v *Visitor) genericElements(literal *ast.CompositeLit) []ast.Expr {
	named, isNamed := types.Unalias(v.info.TypeOf(literal)).(*types.Named)

	if !isNamed || named.TypeArgs().Len() == 0 {
		return nil
	}

	var values []ast.Expr

	for i, element := range literal.Elts {
		value, key := element, ast.Expr(nil)

		if pair, isPair := element.(*ast.KeyValueExpr); isPair {
			value, key = pair.Value, pair.Key
		}

		switch under := named.Origin().Underlying().(type) {
		case *types.Struct:
			for f := range under.NumFields() {
				ident, isIdent := key.(*ast.Ident)

				if (key == nil && f == i || isIdent && ident.Name == under.Field(f).Name()) && reachesTypeParam(under.Field(f).Type()) && !genericStoresCommit(under.Field(f).Type()) {
					values = append(values, value)
				}
			}
		case interface{ Elem() types.Type }:
			if reachesTypeParam(under.Elem()) && !genericStoresCommit(under.Elem()) {
				values = append(values, value)
			}
		}
	}

	return values
}

// isOwnFuncValue reports whether fun is a func literal, or a local variable that file gives nothing but func literals and
// functions of this package that are not generic.
func (v *Visitor) isOwnFuncValue(file *ast.File, fun ast.Expr) bool {
	isOwn := func(value ast.Expr) bool {
		switch value := ast.Unparen(value).(type) {
		case *ast.FuncLit:
			return true
		case *ast.Ident:
			fn, isFunc := v.info.ObjectOf(value).(*types.Func)
			return isFunc && fn.Pkg() == v.pkg && fn.Signature().TypeParams().Len() == 0
		}

		return false
	}

	ident, isIdent := ast.Unparen(fun).(*ast.Ident)

	if !isIdent {
		return isOwn(fun)
	}

	variable, isVar := v.info.ObjectOf(ident).(*types.Var)

	if !isVar || variable.Parent() == nil || variable.Parent() == v.pkg.Scope() {
		return false
	}

	given, allOwn := false, true

	give := func(names []ast.Expr, values []ast.Expr) {
		for i, name := range names {
			if ident, isIdent := ast.Unparen(name).(*ast.Ident); isIdent && v.info.ObjectOf(ident) == variable && len(values) > 0 {
				given = true
				allOwn = allOwn && len(values) == len(names) && isOwn(values[i])
			}
		}
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			give(node.Lhs, node.Rhs)
		case *ast.ValueSpec:
			names := make([]ast.Expr, len(node.Names))

			for i := range node.Names {
				names[i] = node.Names[i]
			}

			give(names, node.Values)
		case *ast.UnaryExpr:
			// Its address is taken: it may be given anything.
			if ident, isIdent := ast.Unparen(node.X).(*ast.Ident); isIdent && node.Op == token.AND && v.info.ObjectOf(ident) == variable {
				allOwn = false
			}
		}

		return true
	})

	return given && allOwn
}

// reportLostHeaderStores warns (GO2CS2029) at each place in file where a field of a viewed header is written, or may be,
// with no commit to follow: the field's address, a store no generated property serves, and a field of an interface's header
// a for clause assigns.
func (v *Visitor) reportLostHeaderStores(file *ast.File) {
	warn := func(target ast.Expr, what string) {
		viewed := "slice, string or interface"

		if selector, isSelector := ast.Unparen(target).(*ast.SelectorExpr); isSelector {
			if _, store := headerFieldThroughPointer(selector, v.info); store != nil && isOneWordView(store.header) {
				viewed = "number"
			}
		}

		reportWarningDiagnostic(v.fset.Position(target.Pos()).String(), diagnosticHeaderStoreLost, fmt.Sprintf(
			"%s%s does not reach the "+viewed+" its header is a view of: the converted header is a copy, written back "+
				"only by an assignment that names the field through the header pointer (h.Len = n) or stores the whole header "+
				"(*h = o); store that way instead. A read is not affected", what, types.ExprString(target)))
	}

	warnWord := func(target ast.Expr, what string) {
		reportWarningDiagnostic(v.fset.Position(target.Pos()).String(), diagnosticHeaderStoreLost, fmt.Sprintf(
			what+" was converted from the unsafe.Pointer of a variable of another type (a *Enum read as a *int32, a []*T read "+
				"as a []unsafe.Pointer): the converted value is a copy, written back only by an assignment that names the "+
				"pointer (*p = v). A read is not affected", types.ExprString(target)))
	}

	warnField := func(target ast.Expr, addressed bool) {
		selector, store := v.headerFieldStoreOf(target)

		if selector != nil && addressed && isSliceHeaderCount(store.header, v.info.TypeOf(selector)) {
			return
		}

		if selector == nil || !addressed && v.headerFieldStoreCommits(selector, store) || !store.isField && !isViewedHeader(store.header) {
			return
		}

		if addressed {
			warn(selector, "a store through &")
		} else {
			warn(selector, "a store to ")
		}
	}

	// A pointer or a slice that may be such a view, given to code whose stores through it golib is not told of. An address
	// taken there and then, &x, is no view.
	lostWhereGiven := func(value ast.Expr) string {
		if isAddressExpr(value) {
			return ""
		}

		if pointer, isPointer := types.Unalias(v.info.TypeOf(value)).(*types.Pointer); isPointer && isViewedPointerWord(pointer.Elem()) {
			return "a store that another package or a generic function makes through %s is lost where the pointer"
		} else if isViewedWordSlice(v.info.TypeOf(value)) {
			return "an element that another package or a generic function stores into %s is lost where the slice"
		}

		return ""
	}

	warnGiven := func(value ast.Expr) {
		if what := lostWhereGiven(value); what != "" {
			warnWord(value, what)
		}
	}

	// A call hands on a pointer that may be such a view: the callee's store through it is not told to golib, unless the
	// callee is this package's own, whose stores are.
	warnHandedOn := func(call *ast.CallExpr) {
		if fun := v.info.Types[call.Fun]; fun.IsType() || fun.IsBuiltin() {
			if fun.IsBuiltin() && types.ExprString(call.Fun) == "copy" && isViewedWordSlice(v.info.TypeOf(call.Args[0])) {
				warnWord(call.Args[0], "elements copied into %s are lost where the slice")
			}

			return
		}

		// isOwnFuncValue reads the whole file, so only a call with something to lose asks it.
		if !slices.ContainsFunc(call.Args, func(arg ast.Expr) bool { return lostWhereGiven(arg) != "" }) {
			return
		}

		callee := typeutil.StaticCallee(v.info, call)

		// golib tells the view of a store reflection makes.
		if callee != nil && callee.Pkg() != nil && callee.Pkg().Path() == "reflect" {
			return
		}

		isOwn := callee != nil && callee.Pkg() == v.pkg || callee == nil && v.isOwnFuncValue(file, call.Fun)

		for i, arg := range call.Args {
			if callee != nil && callee.Origin().Signature().Params().Len() > 0 && genericStoresCommit(paramAt(callee.Origin().Signature(), i)) {
				continue
			}

			// This package's own stores are told to golib, but for one a generic function makes through its type parameter.
			if isOwn && (callee == nil || !hasTypeParamPointee(callee.Origin().Signature(), i)) {
				continue
			}

			warnGiven(arg)
		}
	}

	// `h.p = vp`, p a field a generic struct declares with its type parameter.
	warnGenericField := func(targets []ast.Expr, values []ast.Expr) {
		for i, target := range targets {
			selector, isSelector := ast.Unparen(target).(*ast.SelectorExpr)

			if !isSelector || len(values) != len(targets) {
				continue
			}

			if field, isVar := v.info.ObjectOf(selector.Sel).(*types.Var); isVar && field.IsField() && reachesTypeParam(field.Origin().Type()) && !genericStoresCommit(field.Origin().Type()) {
				warnGiven(values[i])
			}
		}
	}

	warnElement := func(target ast.Expr) {
		if index, isIndex := ast.Unparen(target).(*ast.IndexExpr); isIndex && isViewedWordSlice(v.info.TypeOf(index.X)) {
			warnWord(target, "a store to %s is lost where the slice")
		}
	}

	warnOverwritten := func(assign *ast.AssignStmt) {
		defer func(decl *ast.FuncDecl) { v.currentFuncDecl = decl }(v.currentFuncDecl)
		v.currentFuncDecl = nil

		for _, decl := range file.Decls {
			if function, isFunc := decl.(*ast.FuncDecl); isFunc && function.Pos() <= assign.Pos() && assign.End() <= function.End() {
				v.currentFuncDecl = function
			}
		}

		if !v.overwritesViewed(assign.Lhs) {
			return
		}

		for _, target := range assign.Lhs {
			if selector, store := headerFieldThroughPointer(target, v.info); selector != nil && isSharedShapeHeaderView(store.header) {
				reportWarningDiagnostic(v.fset.Position(selector.Pos()).String(), diagnosticHeaderStoreLost, fmt.Sprintf(
					"a store to %s may be lost: the same statement assigns what may be the interface its header is a view of, and "+
						"writing the header back afterwards would undo that; store to the field in a statement of its own",
					types.ExprString(selector)))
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
				warnElement(target)
			}

			warnGenericField(node.Lhs, node.Rhs)
			warnOverwritten(node)
		case *ast.ForStmt:
			// An init or post clause has no room for the statement that commits an interface's header.
			for _, clause := range []ast.Stmt{node.Init, node.Post} {
				var targets []ast.Expr

				switch clause := clause.(type) {
				case *ast.AssignStmt:
					targets = clause.Lhs
				case *ast.IncDecStmt:
					targets = []ast.Expr{clause.X}
				}

				for _, target := range targets {
					if selector, store := headerFieldThroughPointer(target, v.info); selector != nil && isSharedShapeHeaderView(store.header) {
						warn(selector, "a store in a for clause to ")
					}
				}
			}
		case *ast.CompositeLit:
			for _, value := range v.genericElements(node) {
				warnGiven(value)
			}
		case *ast.CallExpr:
			warnHandedOn(node)
		case *ast.IncDecStmt:
			warnField(node.X, false)
		}

		return true
	})
}

// headerPropertyTarget renders a store target that is stored by the generated property (see markHeaderFieldStores).
func (v *Visitor) headerPropertyTarget(target ast.Expr) (string, bool) {
	v.markHeaderFieldStores(target)

	if selector, isSelector := ast.Unparen(target).(*ast.SelectorExpr); isSelector {
		if store, isMarked := v.headerFieldStores[selector]; isMarked {
			return v.headerFieldStoreTarget(selector, store), true
		}
	}

	return "", false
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
	if store.isPromoted {
		return v.crossPackagePointerPromotionHop(v.headerPointer(store.pointer), true, v.info.TypeOf(store.pointer).Underlying(), store.embeds)
	}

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

	if typeParam, isTypeParam := types.Unalias(obj.Type()).(*types.TypeParam); isTypeParam {
		pointer, isPointer = typeParamCorePointer(typeParam)
	}

	if !isPointer || !isCommittedPointee(pointer.Elem()) && !isViewedInterfaceWords(pointer.Elem()) {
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
		case *ast.RangeStmt:
			stored = stored || stmt.Key != nil && throughParam(stmt.Key) || stmt.Value != nil && throughParam(stmt.Value)
		}

		return !stored
	})

	return stored
}
