// hiddenEmbedPromotion.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import "go/types"

// A method promoted through an embedded INTERFACE is reached in two emissions that name the embedded field: a call
// hops through it, `(~x).decoderI.Decode(o)` (convSelectorExpr), and a method value through a pointer walks to it,
// `x.Value.decoderI.Decode` (pointerPromotedInterfacePath). An UNEXPORTED field of ANOTHER package is internal to that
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
	return field != nil && !field.Exported() && field.Pkg() != nil && v.pkg != nil && field.Pkg().Path() != v.pkg.Path()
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
