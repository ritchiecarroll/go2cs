// unionWithAny_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// A union with an unrestricted term (`[T any | string]`) admits every type, so no question about its type set may be
// answered from the terms beside it. Read as string-only, hugo's `LookupEqualFold[T any | string]` took
// `where T : IByteSeq<T, byte>` and refused the `any` it is called with (CS0311).
func TestAUnionWithAnyRestrictsNothing(t *testing.T) {
	const source = `package p

type anyOrString interface{ any | string }

type nested interface{ anyOrString }

type text interface{ ~string }

func inline[T any | string](T)                  {}
func last[T string | any](T)                    {}
func empty[T interface{} | ~string](T)          {}
func named[T anyOrString](T)                    {}
func through[T nested](T)                       {}
func inUnion[T nested | string](T)              {}
func number[T any | int](T)                     {}
func list[T any | []int](T)                     {}
func table[T map[string]int | any](T)           {}
func flag[T any | bool](T)                      {}
func bytes[T string | []byte | any](T)          {}
func embedded[T interface{ any; string }](T)    {}
func besides[T interface{ any | int; string }](T) {}
func plain[T string](T)                         {}
func throughText[T text | string](T)            {}
func bare[T any](T)                             {}
`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", source, 0)

	if err != nil {
		t.Fatal(err)
	}

	pkg, err := (&types.Config{}).Check("p", fset, []*ast.File{file}, nil)

	if err != nil {
		t.Fatal(err)
	}

	// The number of terms that restrict each parameter; the last five are the controls that still have one.
	want := map[string]int{
		"inline": 0, "last": 0, "empty": 0, "named": 0, "through": 0, "inUnion": 0, "number": 0, "list": 0, "table": 0,
		"flag": 0, "bytes": 0, "bare": 0, "embedded": 1, "besides": 1, "plain": 1, "throughText": 2,
	}

	for name, terms := range want {
		tp := pkg.Scope().Lookup(name).Type().(*types.Signature).TypeParams().At(0)

		if got := typeParamTermTypes(tp); len(got) != terms {
			t.Errorf("%s[T %s]: %d restricting terms %v, want %d", name, tp.Constraint(), len(got), got, terms)
		}

		if got := typeParamIsString(tp); got != (terms > 0) {
			t.Errorf("%s[T %s]: string-only = %v, want %v", name, tp.Constraint(), got, terms > 0)
		}

		if terms == 0 && (typeParamIsInteger(tp) || typeParamIsNumeric(tp) || typeParamIsStringByteUnion(tp) || typeParamSliceCore(tp) != nil || typeParamMapCore(tp) != nil) {
			t.Errorf("%s[T %s]: an unrestricted type parameter answers as a restricted one", name, tp.Constraint())
		}
	}
}
