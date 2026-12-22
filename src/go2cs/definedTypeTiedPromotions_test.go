// definedTypeTiedPromotions_test.go - Gbtc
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

// A type defined over a struct is marked with each method name the struct's embeds tie for, at the tie's depth, and with
// none it promotes or declares.
func TestTiedPromotionAttrs(t *testing.T) {
	const source = `package p

type A struct{}
func (A) M()  {}
func (A) m()  {}
func (*A) P() {}
func (A) OnlyA() {}

type B struct{}
func (B) M() {}
func (B) m() {}
func (B) P() {}

type I interface{ M() }

type two struct { A; B }
type Two two
type Again Two
type Declares two
func (Declares) M() {}

type iface struct { *A; I }
type Iface iface

type below struct { two }
type Below below

type one struct { A; below }
type One one

type gen[T any] struct { A; B; v T }
type Gen gen[int]
type GenDefined[T any] gen[T]

type field struct { A; hasM }
type hasM struct { M int }
type Field field

type cycle struct { *cycle; A; B }
type Cycle cycle

type Int int
`
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "p.go", source, 0)

	if err != nil {
		t.Fatal(err)
	}

	pkg, err := (&types.Config{}).Check("p", fileSet, []*ast.File{file}, nil)

	if err != nil {
		t.Fatal(err)
	}

	mark := func(name string, depth string) string {
		return `[GoAmbiguousPromotion("` + name + `", ` + depth + `)] `
	}
	tied := mark("M", "1") + mark("P", "1") + mark("m", "1")
	v := &Visitor{pkg: pkg}

	for name, want := range map[string]string{
		"Two":        tied,
		"Again":      tied,
		"Declares":   mark("P", "1") + mark("m", "1"),
		"Iface":      mark("M", "1"),
		"Below":      mark("M", "2") + mark("P", "2") + mark("m", "2"),
		"One":        "",
		"Gen":        tied,
		"GenDefined": tied,
		"Field":      mark("M", "1"),
		"Cycle":      tied,
		"Int":        "",
	} {
		if got := v.tiedPromotionAttrs(pkg.Scope().Lookup(name).Type()); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}
