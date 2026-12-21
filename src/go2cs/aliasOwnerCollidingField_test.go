// aliasOwnerCollidingField_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/token"
	"go/types"
	"testing"
)

// A struct field named like its own struct is declared with the collision marker (CS0542), and every
// access must spell it the same way. zap's zaptest reaches ztest.Buffer (which embeds bytes.Buffer)
// through `type Buffer = ztest.Buffer`: the ALIAS owner must answer as the type it denotes, or the
// access drops the marker (CS0117, behavioral row AliasPromotedCollidingField).
func TestAliasOwnerAnswersForTheCollidingFieldOfTheTypeItDenotes(t *testing.T) {
	lib := types.NewPackage("example.com/lib", "lib")
	buffer := types.NewNamed(types.NewTypeName(token.NoPos, lib, "Buffer", nil), nil, nil)
	buffer.SetUnderlying(types.NewStruct([]*types.Var{
		types.NewField(token.NoPos, lib, "Buffer", types.Typ[types.Int], true),
	}, nil))
	lib.Scope().Insert(buffer.Obj())

	main := types.NewPackage("example.com/main", "main")
	alias := types.NewAlias(types.NewTypeName(token.NoPos, main, "Buffer", nil), buffer)

	if !fieldCollidesWithOwnerType("Buffer", buffer) {
		t.Fatalf("control: the named owner must report its colliding field")
	}

	if !fieldCollidesWithOwnerType("Buffer", alias) {
		t.Errorf("an alias of the owner must report the same colliding field")
	}

	if !fieldCollidesWithOwnerType("Buffer", types.NewPointer(alias)) {
		t.Errorf("a pointer to an alias of the owner must report the same colliding field")
	}
}
