// convInterfaceType.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/types"
)

func (v *Visitor) convInterfaceType(interfaceType *ast.InterfaceType, context IdentContext) string {
	var name string
	var identType types.Type

	t := v.getType(interfaceType, false)

	// The empty interface is `any` however it is written. A declaration of its own would be another type than the `any`
	// every other rendering gives it, so `x.(Set[interface{}])` would answer false for a Set[any].
	if iface, ok := t.(*types.Interface); ok && iface.Empty() {
		return v.getCSharpTypeName(t)
	}

	if liftedName, ok := v.liftedNameFor(t); ok {
		return liftedName
	}

	if context.ident == nil {
		name = "type"
	} else {
		if len(context.ident.Name) > 0 {
			name = context.ident.Name
		}

		identType = v.getIdentType(context.ident)
	}

	name = v.visitInterfaceType(interfaceType, identType, name, nil, true, nil)

	// The declaration's name is bare; a use of a lift that closes over type parameters names them (`embedLocal_type<T>`).
	if liftedName, ok := v.liftedNameFor(t); ok {
		return liftedName
	}

	return name
}
