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
// A hidden embed deeper in the path, a struct reached through an unexported foreign embed, is a separate class and
// keeps its emission.

// embedFieldHiddenFromHere reports whether an embedded field is unexported and declared in another package than the
// one being converted.
func (v *Visitor) embedFieldHiddenFromHere(field *types.Var) bool {
	return field != nil && !field.Exported() && field.Pkg() != nil && v.pkg != nil && field.Pkg().Path() != v.pkg.Path()
}
