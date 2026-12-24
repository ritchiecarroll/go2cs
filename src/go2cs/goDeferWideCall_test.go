// goDeferWideCall_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import "testing"

func TestGoDeferTupleCallNamesTheItems(t *testing.T) {
	for _, test := range []struct {
		call     string
		snapshot bool
		want     string
	}{
		{"F(ᴛ1, ᴛ2, ᴛ17)", false, "F(ᴛ1.Item1, ᴛ1.Item2, ᴛ1.Item17)"},
		{"ᴛ0.M(ᴛ1, ref ᴛ12.DerefOrNull(), ᴛ16.ꓸꓸꓸ)", true, "ᴛ1.Item1.M(ᴛ1.Item2, ref ᴛ1.Item13.DerefOrNull(), ᴛ1.Item17.ꓸꓸꓸ)"},
		{"ᴛ0(ᴛ1)", true, "ᴛ1.Item1(ᴛ1.Item2)"},
		{"xᴛ1.M(v1ᴛ2, ᴛ1)", false, "xᴛ1.M(v1ᴛ2, ᴛ1.Item1)"},
	} {
		if got := goDeferTupleCall(test.call, test.snapshot); got != test.want {
			t.Errorf("goDeferTupleCall(%q, %v) = %q, want %q", test.call, test.snapshot, got, test.want)
		}
	}
}
