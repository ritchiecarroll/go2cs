// genericSourceAdapter_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The OPEN predicate of an interface-sourced adapter whose source is an instantiation of a generic
// interface (genericSourceAdapterIsOpen, interfaceConversion.go). An open conversion writes one
// definition record over the source's own type parameters, typeof(S<>) to typeof(T<>) or to a
// non-generic T, and the generator emits one generic adapter class; a closed one keeps a class per
// conversion. The behavioral row ValueAdapterIfaceSourceGeneric compiles both halves; these arms hold
// the predicate's cases, including the closed ones a wrong predicate would open into a class that
// does not compile.

package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

const genericSourceAdapterFixture = `package fixture

type Getter[T any] interface {
	Get() T
	Name() string
}

type Nower[T any] interface{ Get() T }

type Namer interface{ Name() string }

type IntGetter interface{ Get() int }

type Wrapped[T any] interface{ Get() T }

type Pair[K, V any] interface {
	Key() K
	Value() V
}

type Keyed[K, V any] interface{ Key() K }

type Plain interface{ Name() string }

var (
	open      Nower[int]
	plain     Namer
	closedInt IntGetter
	nonIdent  Wrapped[[]int]
	pairOpen  Keyed[int, string]
	permuted  Keyed[string, int]

	getterInt Getter[int]
	pairIS    Pair[int, string]
	plainSrc  Plain
)
`

func TestGenericSourceAdapterOpenness(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "fixture.go", genericSourceAdapterFixture, 0)

	if err != nil {
		t.Fatal(err)
	}

	config := types.Config{Importer: importer.Default()}
	pkg, err := config.Check("fixture", fset, []*ast.File{file}, nil)

	if err != nil {
		t.Fatal(err)
	}

	typeOf := func(name string) types.Type {
		return pkg.Scope().Lookup(name).Type()
	}

	cases := []struct {
		name, source, target, targetName string
		wantRecord                       string
		wantOpen                         bool
	}{
		{"generic target, same arguments", "getterInt", "open", "Nower<nint>", "typeof(Nower<>)", true},
		{"non-generic target the open source implements", "getterInt", "plain", "Namer", "Namer", true},
		{"two parameters in order", "pairIS", "pairOpen", "Keyed<nint, @string>", "typeof(Keyed<,>)", true},
		{"non-generic target only the closed instance implements", "getterInt", "closedInt", "IntGetter", "", false},
		{"target argument is not the source argument", "getterInt", "nonIdent", "Wrapped<slice<nint>>", "", false},
		{"permuted arguments", "pairIS", "permuted", "Keyed<@string, nint>", "", false},
		{"non-generic source", "plainSrc", "plain", "Namer", "", false},
	}

	for _, c := range cases {
		record, open := genericSourceAdapterIsOpen(typeOf(c.source), typeOf(c.target), c.targetName, nil, nil)

		if open != c.wantOpen || record != c.wantRecord {
			t.Errorf("%s: genericSourceAdapterIsOpen(%s, %s) = (%q, %v), want (%q, %v)",
				c.name, c.source, c.target, record, open, c.wantRecord, c.wantOpen)
		}
	}
}
