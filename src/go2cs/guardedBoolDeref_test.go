// guardedBoolDeref_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the right operand of && and || when it is a dereferenced *bool parameter (guardedBoolDeref, operandOrder.go). C#
// reads a bare ref local there whatever the left operand is, so `p != nil && *p` faulted on a nil p. The behavioral
// project GuardedNilPointerParamDeref runs the same shapes against go.

package main

import (
	"strings"
	"testing"
)

func TestGuardedBoolDerefIsNotABareName(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, `package main

func and(p *bool) bool { return p != nil && *p }

func or(p *bool) bool { return p == nil || (*p) }

func flagged(ok bool, p *bool) bool { return ok && *p }

func keyword(object *bool) bool { return object != nil && *object }

func not(p *bool) bool { return p != nil && !*p }

func left(ok bool, p *bool) bool { return *p && ok }

func value(ok, b bool) bool { return ok && b }

func main() {
	yes := true
	println(and(nil), or(nil), flagged(false, nil), keyword(nil), not(nil), left(true, &yes), value(true, yes))
}
`)

	for _, want := range []string{
		"return Ꮡp != nil && p == true;",
		"return Ꮡp == nil || p == true;",
		"return ok && p == true;",
		"!= nil && @object == true;",
		// Not a bare name on the right, or a value that is never nil: as it was.
		"return Ꮡp != nil && !p;",
		"return p && ok;",
		"return ok && b;",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("missing %q in:\n%s", want, cs)
		}
	}
}
