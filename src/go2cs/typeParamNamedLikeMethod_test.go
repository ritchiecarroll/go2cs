// typeParamNamedLikeMethod_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import "testing"

func TestRenameTypeParamsNamedLikeMethods(t *testing.T) {
	names := map[string]bool{"T": true, "@in": true}

	for _, test := range []struct{ declaration, want string }{
		{"partial interface I<T> {\n    T T();\n}", "partial interface I<ΔT> {\n    ΔT T();\n}"},
		{"(T, error) T(T T, ꓸꓸꓸT more);", "(ΔT, error) T(ΔT ΔT, ꓸꓸꓸT more);"}, // a variadic type is a name of its own
		{"slice<T> All(map<K, ж<T>> m, Func<T, TT> f);", "slice<ΔT> All(map<K, ж<ΔT>> m, Func<ΔT, TT> f);"},
		{"interface I<T> : J<T>, T<int>, T.Other<T>, go.T\n    where T : fmt.Stringer {", "interface I<ΔT> : J<ΔT>, T<int>, T.Other<ΔT>, go.T\n    where ΔT : fmt.Stringer {"},
		{"[GoType(\"T\")] T /*chan<- T*/ M(); // returns T\nT N();", "[GoType(\"T\")] ΔT /*chan<- T*/ M(); // returns T\nΔT N();"},
		{"public static T T(T self) => self.T();", "public static ΔT T(ΔT self) => self.T();"},
		{"interface I<@in> { @in @in(@in x); }", "interface I<Δin> { Δin @in(Δin x); }"},
		{"[A(\"\\\"T\")] T T(); /* T", "[A(\"\\\"T\")] ΔT T(); /* T"},
	} {
		if got := renameTypeParams(test.declaration, names); got != test.want {
			t.Errorf("renameTypeParams(%q)\n got %q\nwant %q", test.declaration, got, test.want)
		}
	}

	if got := renameTypeParams("interface I<T> { T M(); }", nil); got != "interface I<T> { T M(); }" {
		t.Errorf("a declaration without such a parameter changed: %q", got)
	}
}
