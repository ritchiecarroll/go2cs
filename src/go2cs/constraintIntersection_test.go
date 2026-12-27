// constraintIntersection_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// TestConstraintTermsIntersect pins the terms constraintTermTypes answers where several lines of a constraint restrict one
// another. Before, the lines were one list: `interface{ ~complex128 | ~string; Cplx }` listed a string no type argument can
// be, so a constant compared with such a parameter was refused (GO2CS2018, retired) and its arithmetic had no operators.
// The row ConstraintIntersection runs the forms.
func TestConstraintTermsIntersect(t *testing.T) {
	const declarations = `package p

type Cplx interface{ ~complex64 | ~complex128 }
type Named complex128
type Label string
type Alias = Cplx
`

	cases := []struct {
		name, constraint, want string
	}{
		{"one line", `~int | ~string`, "int string"},
		{"two unions", `interface{ ~complex128 | ~string; ~complex64 | ~complex128 }`, "complex128"},
		{"a union and a named constraint", `interface{ ~complex128 | ~string; Cplx }`, "complex128"},
		{"the named constraint first", `interface{ Cplx; ~string | ~complex128 }`, "complex128"},
		{"through an alias", `interface{ ~complex64 | ~string; Alias }`, "complex64"},
		{"a defined type under a tilde", `interface{ Named | Label; Cplx }`, "Named"},
		{"the tilde on the other side", `interface{ Cplx; Named | Label }`, "Named"},
		{"exact types do not meet a defined one", `interface{ complex128 | string; Named | string }`, "string"},
		{"three lines", `interface{ ~int | ~string | ~bool; ~int | ~string; ~string | ~bool }`, "string"},
		{"nested", `interface{ interface{ ~int | ~string; ~int | ~bool } | ~float64 }`, "int float64"},
		{"composites", `interface{ ~[]int | ~string; ~[]int | ~map[int]int }`, "[]int"},
		{"comparable restricts no type", `interface{ comparable; ~int | ~string }`, "int string"},
		{"a method restricts no type", `interface{ ~int | ~string; String() string }`, "int string"},
		{"any in a union admits every type", `interface{ any | ~string; ~int | ~bool }`, "int bool"},
		{"any alone", `any`, ""},
		// No type argument meets it, so no call exists; no terms would read as every type.
		{"nothing in common", `interface{ ~int; ~string }`, "int string"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "p.go", declarations+"\nfunc f[T "+c.constraint+"](v T) {}\n", 0)

			if err != nil {
				t.Fatal(err)
			}

			pkg, err := (&types.Config{Importer: importer.Default()}).Check("p", fset, []*ast.File{file}, nil)

			if err != nil {
				t.Fatal(err)
			}

			var got []string

			for _, term := range typeParamTermTypes(pkg.Scope().Lookup("f").Type().(*types.Signature).TypeParams().At(0)) {
				got = append(got, types.TypeString(term, types.RelativeTo(pkg)))
			}

			if text := strings.Join(got, " "); text != c.want {
				t.Fatalf("terms %q, want %q", text, c.want)
			}
		})
	}
}
