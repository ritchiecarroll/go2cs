// definedTypeTiedPromotions.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/types"
	"sort"
	"strings"
)

// tiedPromotionAttrs renders a `[GoAmbiguousPromotion("Decode", 1)] ` mark for each method name that two embedded fields
// of the struct identType is defined over (`type Over Two`, `type Two struct{ A; B }`) tie for, with the depth of the tie.
//
// Go promotes such a name to Over from neither field, and where another struct embeds Over the tie still hides a deeper
// method and ties with one as deep. go2cs-gen marks a struct it generates, reading the embeds itself; a defined type is a
// wrapper around the struct, so its ties were said nowhere, and `struct{ lib.Holds; lib.Over }` promoted Holds' Decode:
// an assertion on it was true and called a method Go says it does not have. A name Over promotes has an entry instead
// (emitDefinedTypePromotedForwarders), and one it declares is neither.
func (v *Visitor) tiedPromotionAttrs(identType types.Type) string {
	named, ok := types.Unalias(identType).(*types.Named)

	if !ok {
		return ""
	}

	candidates := map[string]*types.Func{}
	collectEmbeddedMethods(named, v.pkg, candidates, map[types.Type]bool{})

	names := make([]string, 0, len(candidates))

	for name := range candidates {
		names = append(names, name)
	}

	sort.Strings(names)

	var attrs strings.Builder

	for _, name := range names {
		// A lookup that finds no object and has an index found the name more than once at that index's depth.
		if obj, index, _ := types.LookupFieldOrMethod(named, true, v.pkg, name); obj == nil && len(index) > 1 {
			fmt.Fprintf(&attrs, "[GoAmbiguousPromotion(%q, %d)] ", strings.TrimPrefix(getMethodName(candidates[name], name), "@"), len(index)-1)
		}
	}

	return attrs.String()
}

// collectEmbeddedMethods adds to methods, by name, the methods of every type embedded at any level below t that a
// selector in pkg can name: an unexported method of another package is none.
func collectEmbeddedMethods(t types.Type, pkg *types.Package, methods map[string]*types.Func, seen map[types.Type]bool) {
	structType, ok := t.Underlying().(*types.Struct)

	if !ok || seen[t] {
		return
	}

	seen[t] = true

	add := func(method *types.Func) {
		if method.Exported() || method.Pkg() == pkg {
			methods[method.Name()] = method
		}
	}

	for field := range structType.Fields() {
		if !field.Embedded() {
			continue
		}

		embed := types.Unalias(field.Type())

		if pointer, isPointer := embed.(*types.Pointer); isPointer {
			embed = types.Unalias(pointer.Elem())
		}

		if iface, isInterface := embed.Underlying().(*types.Interface); isInterface {
			for method := range iface.Methods() {
				add(method)
			}

			continue
		}

		if named, isNamed := embed.(*types.Named); isNamed {
			for method := range named.Methods() {
				add(method)
			}
		}

		collectEmbeddedMethods(embed, pkg, methods, seen)
	}
}
