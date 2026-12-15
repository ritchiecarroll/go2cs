// renderNestedGenericArgs_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import "testing"

// TestRenderNestedForeignGenericArguments pins renderCSFullTypeName on a generic argument that is itself another
// package's generic, instantiated at a type whose Go string holds a package path. The function re-enters on each
// argument after rewriting the outer list to `<`/`>`, so the argument's own list has to be found by `<` as well as by
// `[`; found by `[` alone, its package path was left unconverted (`go.a/lib_package.Box<…>`, a syntax error). A channel arrow
// `<-` is never a list start. The control rows rendered correctly before the cure and must not move.
func TestRenderNestedForeignGenericArguments(t *testing.T) {
	cases := []struct {
		name, goType, want string
	}{
		{"NestedAtPath", "a/lib_package.Pair[int, a/lib_package.Box[*main_package/pod]]",
			"go.a.lib_package.Pair<nint, go.a.lib_package.Box<go.ж<go.main_package.pod>>>"},
		{"WitnessArgument", "a/cache_package.Funcs[*main_package/pod, a/cache_package.ObjectΔshapeDyn[*main_package/pod]]",
			"go.a.cache_package.Funcs<go.ж<go.main_package.pod>, go.a.cache_package.ObjectΔshapeDyn<go.ж<go.main_package.pod>>>"},
		{"NestedInChannel", "a/lib_package.Pair[int, <-chan a/lib_package.Box[*main_package/pod]]",
			"go.a.lib_package.Pair<nint, go./*<-*/channel<go.a.lib_package.Box<go.ж<go.main_package.pod>>>>"},
		{"NestedInFuncResult", "func(a/lib_package.Box[int]) a/lib_package.Pair[int, a/lib_package.Box[*main_package/pod]]",
			"System.Func<go.a.lib_package.Box<nint>, go.a.lib_package.Pair<nint, go.a.lib_package.Box<go.ж<go.main_package.pod>>>>"},
		{"NestedInSlicePointer", "a/lib_package.Pair[int, *[]a/lib_package.Box[*main_package/pod]]",
			"go.a.lib_package.Pair<nint, go.ж<go.slice<go.a.lib_package.Box<go.ж<go.main_package.pod>>>>>"},
		{"ControlArrayOfPointer", "a/lib_package.Pair[int, [4]*main_package/pod]",
			"go.a.lib_package.Pair<nint, go.array<go.ж<go.main_package.pod>>>"},
		{"ControlNestedAtBasic", "a/lib_package.Pair[*main_package/pod, a/lib_package.Box[int]]",
			"go.a.lib_package.Pair<go.ж<go.main_package.pod>, go.a.lib_package.Box<nint>>"},
		{"ControlReceiveChannel", "a/lib_package.Box[<-chan a/lib_package.Box[int]]",
			"go.a.lib_package.Box<go./*<-*/channel<go.a.lib_package.Box<nint>>>"},
		{"ControlSendChannel", "a/lib_package.Box[chan<- a/lib_package.Box[int]]",
			"go.a.lib_package.Box<go.channel/*<-*/<go.a.lib_package.Box<nint>>>"},
		{"ControlSlice", "[]a/lib_package.Box[*main_package/pod]",
			"go.slice<go.a.lib_package.Box<go.ж<go.main_package.pod>>>"},
		{"ControlMap", "map[string]a/lib_package.Box[*main_package/pod]",
			"go.map<go.@string, go.a.lib_package.Box<go.ж<go.main_package.pod>>>"},
	}

	for _, c := range cases {
		if got := renderCSFullTypeName(c.goType, true); got != c.want {
			t.Errorf("%s: renderCSFullTypeName(%q)\n got  %s\n want %s", c.name, c.goType, got, c.want)
		}
	}
}
