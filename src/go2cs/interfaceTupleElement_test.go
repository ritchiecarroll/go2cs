// interfaceTupleElement_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/types"
	"testing"

	"github.com/ritchiecarroll/hashset"
)

const interfaceTupleElementLibFixture = `package lib

type LongSealer interface{ Overhead() int }

type ShortSealer interface {
	LongSealer
	KeyPhase() bool
}
`

const interfaceTupleElementMainFixture = `package tupleiface

import "example/tupleiface/lib"

type sealer interface{ lib.LongSealer }

type sameSealer = sealer

func Slot[T lib.LongSealer]() (t T) { return }
`

// TestInterfaceTupleElementAgreesWithTheConversion pins the question the tuple path asks for an INTERFACE
// element (interfaceElementTakesAdapter) to the answer the single-value conversion gives, pair by pair, and
// pins that asking it records nothing. The tuple path used to answer "no" for every interface element, so a
// foreign interface stored through `(s, err) = f()` into a local interface embedding it was left bare where
// `s = l` converts through the generated adapter (CS0266, the InterfaceTupleElement row). A predicate that
// recorded the pair it asked about would leave a [GoImplement] record behind for an element the site then
// leaves bare, which is why the answer must come without the conversion.
func TestInterfaceTupleElementAgreesWithTheConversion(t *testing.T) {
	isolateConverterPathGlobals(t)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":     "module example/tupleiface\n\ngo 1.23\n",
		"main.go":    interfaceTupleElementMainFixture,
		"lib/lib.go": interfaceTupleElementLibFixture,
	})

	production := loadProductionForDir(t, dir)
	resetPackageState(production)

	visitor := &Visitor{info: production.TypesInfo, pkg: production.Types}
	local := production.Types.Scope()
	libScope := production.Types.Imports()[0].Scope()

	typeOf := func(scope *types.Scope, name string) types.Type {
		t.Helper()

		object := scope.Lookup(name)

		if object == nil {
			t.Fatalf("fixture type %s was not found", name)
		}

		return object.Type()
	}

	long, short := typeOf(libScope, "LongSealer"), typeOf(libScope, "ShortSealer")
	sealer, same := typeOf(local, "sealer"), typeOf(local, "sameSealer")
	slotParam := typeOf(local, "Slot").(*types.Signature).TypeParams().At(0)

	cases := []struct {
		name             string
		declared, actual types.Type
		want             bool
	}{
		{"foreign interface into a local interface that embeds it", sealer, long, true},
		{"interface into one of its own embeds", long, short, false},
		{"local interface into the foreign interface it embeds", long, sealer, false},
		{"interface into an alias of itself", same, sealer, false},
		{"interface into a type-parameter slot", slotParam, long, false},
	}

	for _, c := range cases {
		interfaceImplementations = map[string]hashset.HashSet[string]{}
		adapterClassImplementations = hashset.HashSet[string]{}

		if got := visitor.interfaceElementTakesAdapter(c.declared, c.actual); got != c.want {
			t.Errorf("%s: interfaceElementTakesAdapter = %v, want %v", c.name, got, c.want)
		}

		if len(interfaceImplementations) != 0 || !adapterClassImplementations.IsEmpty() {
			t.Errorf("%s: asking recorded %v (adapter classes %v), want nothing", c.name, interfaceImplementations, adapterClassImplementations)
		}

		const probe = "src"
		converted := visitor.convertToInterfaceType(c.declared, c.actual, probe) != probe

		if converted != c.want {
			t.Errorf("%s: the single-value conversion wraps = %v, want %v; the tuple path must agree with it", c.name, converted, c.want)
		}
	}
}
