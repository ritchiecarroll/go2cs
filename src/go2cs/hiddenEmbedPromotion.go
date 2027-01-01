// hiddenEmbedPromotion.go - Gbtc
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

// A method promoted through an embedded INTERFACE is reached in two emissions that name the embedded field: a call
// hops through it, `(~x).decoderI.Decode(o)` (convSelectorExpr), and a method value through a pointer walks to it,
// `x.Value.decoderI.Decode` (promotedInterfacePath). An UNEXPORTED field of ANOTHER package is internal to that
// package's assembly, so from here neither binds (CS0122): github.com/ugorji/go/codec's `Decoder struct{ decoderI }`,
// whose Decode gin's msgpack binding calls (atlas class #9). Go reaches the promoted method all the same, and so does
// C#: go2cs-gen implements the embedded interface on the struct, with a public member per method that forwards to the
// field (the struct's promoted [GoImplement] record, which visitStructType writes for every embedded interface the
// struct satisfies). So the emission stops at the struct and names the method there. A method value binds over the
// struct VALUE, whose copy carries the interface value Go saves.
//
// The hidden field need not be the interface itself. In `Handle struct{ decHolder }` with `decHolder struct{ decoderI }`
// the first hop is already internal, and naming any field past it fails the same way. go2cs-gen gives Handle a member
// for every method promoted through decHolder, so the emission stops at the FIRST hidden field and names the method on
// the struct it stops at.

// embedFieldHiddenFromHere reports whether an embedded field is unexported and declared in another package than the
// one being converted.
func (v *Visitor) embedFieldHiddenFromHere(field *types.Var) bool {
	return embedHiddenFrom(field, v.pkg)
}

// embedHiddenFrom reports whether an embedded field is unexported and declared in another package than from.
func embedHiddenFrom(field *types.Var, from *types.Package) bool {
	return field != nil && !field.Exported() && field.Pkg() != nil && from != nil && field.Pkg().Path() != from.Path()
}

// firstForeignUnexportedHop is the index of the first embed on path that is unexported and declared in a package other
// than from, or -1.
func firstForeignUnexportedHop(from *types.Package, path []*types.Var) int {
	for i, field := range path {
		if !field.Exported() && field.Pkg() != nil && field.Pkg() != from {
			return i
		}
	}

	return -1
}

// pathBeforeHiddenEmbed cuts an embed path at its first field that is hidden from here, so a walk ends at the last
// struct whose members bind.
func (v *Visitor) pathBeforeHiddenEmbed(path []*types.Var) []*types.Var {
	for i, field := range path {
		if v.embedFieldHiddenFromHere(field) {
			return path[:i]
		}
	}

	return path
}

// hiddenPointerEmbedReceiver renders the struct a call stops at above a hidden POINTER embed, whose forwarders take the
// struct by `ref` or by its box. A value Go cannot address (`lib.NewOuter().IncO()`, a map element) is no ref (CS1510), and
// goes in a box of its own: the method's receiver is what the copied pointer points at, so no write is lost.
func (v *Visitor) hiddenPointerEmbedReceiver(x ast.Expr) string {
	receiver := v.convExpr(x, nil)

	if _, isPtr := types.Unalias(v.info.TypeOf(x)).Underlying().(*types.Pointer); isPtr || v.info.Types[x].Addressable() {
		return receiver
	}

	return fmt.Sprintf("%s(%s)", AddressPrefix, receiver)
}

// selectionEndsInHiddenInterface reports whether a promoted method belongs to an embedded interface, at whatever
// depth, whose own field is hidden from here. Only then does nothing on the struct's pointer bind it, and the call
// names the member go2cs-gen gives the struct. An EXPORTED interface below a hidden struct embed
// (`Wrapper{inner{shapes.Addrer}}`) binds on the pointer as it stands, through the struct's method-set entry
// (behavioral SameNameDeepGen and SameNameDeepInterfaceEmbed).
func (v *Visitor) selectionEndsInHiddenInterface(sel *types.Selection) bool {
	if sig := methodValueSignature(sel); sig == nil || !types.IsInterface(sig.Recv().Type()) {
		return false
	}

	var last *types.Var

	owner := sel.Recv()

	for _, idx := range sel.Index()[:len(sel.Index())-1] {
		structType, ok := types.Unalias(promotionDeref(owner)).Underlying().(*types.Struct)

		if !ok || idx >= structType.NumFields() {
			return false
		}

		last = structType.Field(idx)
		owner = last.Type()
	}

	return v.embedFieldHiddenFromHere(last)
}

// promotionStructPath returns the embedded fields a promoted method's selection walks, its last hop included: every
// index but the method's own. Nil when a hop is not a struct field.
func promotionStructPath(sel *types.Selection) []*types.Var {
	if sel == nil || len(sel.Index()) < 2 {
		return nil
	}

	path := make([]*types.Var, 0, len(sel.Index())-1)
	owner := sel.Recv()

	for _, idx := range sel.Index()[:len(sel.Index())-1] {
		structType, ok := types.Unalias(promotionDeref(owner)).Underlying().(*types.Struct)

		if !ok || idx >= structType.NumFields() {
			return nil
		}

		field := structType.Field(idx)
		path = append(path, field)
		owner = field.Type()
	}

	return path
}

// hiddenInterfaceCutMember renders the callee of a call of a method promoted from an interface whose own field is hidden
// from here, selected past an EXPORTED embed of another package that hides a field below it (`type Outer struct{
// lib.Handle }` over lib's `Handle{ holder }`, `holder{ decoderI }`): the walk stops at the struct above the first hidden
// field and names the member go2cs-gen gives it there, `o.Value.Handle.Decode`. Not ok when the FIRST hop is hidden (the
// interface-hop arm in convSelectorExpr takes it) and when nothing on the path is hidden.
func (v *Visitor) hiddenInterfaceCutMember(selectorExpr *ast.SelectorExpr) (string, bool) {
	sel := v.info.Selections[selectorExpr]

	if sel == nil || sel.Kind() != types.MethodVal || !v.selectionEndsInHiddenInterface(sel) {
		return "", false
	}

	path := promotionStructPath(sel)

	if len(path) < 2 || v.embedFieldHiddenFromHere(path[0]) {
		return "", false
	}

	cut := v.pathBeforeHiddenEmbed(path)

	if len(cut) == len(path) {
		return "", false
	}

	xType := v.info.TypeOf(selectorExpr.X)
	_, xIsPtr := types.Unalias(xType).Underlying().(*types.Pointer)
	receiver := crossPackagePromotionHop(v.convExpr(selectorExpr.X, nil), xIsPtr && !v.exprIsDerefAliasedPointer(selectorExpr.X), xType, cut)

	return fmt.Sprintf("%s.%s", receiver, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))), true
}

// definedTypeEntryValue renders a method value whose walk stops, before a field hidden from here, at a type defined over
// another struct (`f := dh.Decode` with `type DH lib.Handle`): what binds there is DH's method set entry, an extension,
// and an extension of a value type makes no method group (CS1113). The receiver goes to a lambda that returns the
// forwarding one, so it is evaluated and copied once, where Go saves it. Empty for any other struct, whose member is its own.
func (v *Visitor) definedTypeEntryValue(sel *types.Selection, path []*types.Var, receiver, member string) string {
	stop := sel.Recv()

	if len(path) > 0 {
		stop = path[len(path)-1].Type()
	}

	named := promotionNamed(stop)
	method, isFunc := sel.Obj().(*types.Func)
	sig, isSig := sel.Type().(*types.Signature)

	if named == nil || !isFunc || !isSig || !v.definedTypeHasPromotedEntry(named, method) {
		return ""
	}

	paramDecls, paramUses := v.methodValueLambdaParams(sig)

	return fmt.Sprintf("((Func<%s, %s>)(recvᴛ => %s(%s) => recvᴛ.%s(%s)))(%s)",
		v.getCSharpTypeName(named), v.getCSharpTypeName(sig), v.methodSelectionWrapperMark(sel), paramDecls, member, paramUses, receiver)
}

// interfacePromotionPath returns the embedded fields a method EXPRESSION walks to the embedded interface whose method it
// selects, the interface field last (`S.Name` with `type S struct{ namer }`: namer); nil for any other selection.
func interfacePromotionPath(sel *types.Selection) []*types.Var {
	if sel == nil || sel.Kind() != types.MethodExpr || len(sel.Index()) < 2 {
		return nil
	}

	fn, ok := sel.Obj().(*types.Func)

	if !ok {
		return nil
	}

	if sig, ok := fn.Type().(*types.Signature); !ok || sig.Recv() == nil || !types.IsInterface(sig.Recv().Type()) {
		return nil
	}

	var path []*types.Var

	owner := sel.Recv()

	for _, idx := range sel.Index()[:len(sel.Index())-1] {
		structType, ok := types.Unalias(promotionDeref(owner)).Underlying().(*types.Struct)

		if !ok || idx >= structType.NumFields() || !structType.Field(idx).Embedded() {
			return nil
		}

		path = append(path, structType.Field(idx))
		owner = structType.Field(idx).Type()
	}

	return path
}
