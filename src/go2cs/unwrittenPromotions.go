// unwrittenPromotions.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The exported methods a struct promotes that neither a record nor go2cs-gen gives it, so that an assertion, fmt and reflect
// miss them where Go has them:
//
//	package lib
//	type wer interface{ W() string }
//	type K struct{ wer }                            // promotes W, and so does every struct that embeds a K
//	type Far struct{ Near }                         // Near struct{ Decoder }
//
//	package main
//	type T struct{ lib.K }                          // 1. the record would name lib's unexported wer
//	type S struct{ lib.Far; mine }                  // 2. mine struct{ lib.V }, and V declares Decode
//
//	package lib
//	type Write struct{ writer }                     // 3. writer is an interface with a method Write
//
// The first comes from an interface that this package cannot name. The second is nearer than the Decode of lib.Far, but that
// one is a member of lib.Far in C# and says no depth, so go2cs-gen cannot tell and writes neither. Go's own answer is here:
// the struct gets a forwarder that calls the method on its embed, which names no interface. The third has the method in an
// assertion, but no C# member can have the name of its struct, so another package cannot call it by name.

package main

import "go/types"

// unwrittenPromotion is such a method, and the struct's own embed that has it.
type unwrittenPromotion struct {
	method        *types.Func
	embed         *types.Var
	valueReceiver bool
}

// unwrittenPromotions returns those of structType, which current declares, in the order of their names.
func unwrittenPromotions(structType types.Type, current *types.Package) []unwrittenPromotion {
	st, ok := structType.Underlying().(*types.Struct)

	if !ok {
		return nil
	}

	var found []unwrittenPromotion

	values := types.NewMethodSet(structType)
	methods := types.NewMethodSet(types.NewPointer(structType))

	for i := range methods.Len() {
		selection := methods.At(i)
		method := selection.Obj().(*types.Func)
		index := selection.Index()

		if !method.Exported() || len(index) < 2 {
			continue
		}

		embed := st.Field(index[0])

		// The struct's own embedded interface is visitStructType's business, but for a method of the struct's name.
		wanted := !embed.Exported() && namedLikeStruct(structType, method.Name()) && types.IsInterface(method.Type().(*types.Signature).Recv().Type())

		if !wanted && !types.IsInterface(embed.Type()) {
			wanted = throughHiddenInterface(st, index, current) || besideUnrankedInterfaceMethod(structType, method, index, current)
		}

		if !wanted {
			continue
		}

		found = append(found, unwrittenPromotion{method, embed, values.Lookup(method.Pkg(), method.Name()) != nil})
	}

	return found
}

// namedLikeStruct reports whether a method has the name of the struct that promotes it. C# has no such member: go2cs-gen implements the
// interface's method explicitly, and a call by name needs a forwarder where the embedded field is hidden from the caller.
func namedLikeStruct(structType types.Type, method string) bool {
	named, ok := types.Unalias(structType).(*types.Named)

	return ok && named.Obj().Name() == method
}

// promotesByForwarder reports whether owner, a struct of any package, has method, which it promotes from the interface in the field
// provider, as a forwarder of its own and not as a member.
func promotesByForwarder(owner *types.Named, provider *types.Var, method string) bool {
	return namedLikeStruct(owner, method) || !namedTypeVisibleFrom(provider.Type(), owner.Obj().Pkg())
}

// throughHiddenInterface reports whether the method at index of a struct comes from an embedded interface that current cannot
// name.
func throughHiddenInterface(st *types.Struct, index []int, current *types.Package) bool {
	for _, i := range index[:len(index)-2] {
		next, ok := derefStructUnderlying(st.Field(i).Type())

		if !ok {
			return false
		}

		st = next
	}

	provider := st.Field(index[len(index)-2])

	return types.IsInterface(provider.Type()) && !namedTypeVisibleFrom(provider.Type(), current)
}
