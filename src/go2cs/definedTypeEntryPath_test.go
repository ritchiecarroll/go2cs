// definedTypeEntryPath_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/types"
	"strings"
	"testing"
)

// A defined type over a struct of this package that embeds another package's struct over an interface nobody else can
// name (`type D w`, `w struct{ lib.X }`, lib's `X struct{ hid }` or `X struct{ error }`): the entry called the method on
// w, which has no member for it, so the bare declaration did not build (CS1929). 1.26.11.1 wrote no entry and built it.
// The entry walks to X, where go2cs-gen writes the member. Every other entry is as it was: the walk by names alone, the
// base's own forwarder where the base is the struct of the other package or the hidden field is a struct. The base has no
// forwarder through a generic type that it embeds itself, so there is no entry then.
func TestADefinedTypesEntryWalksToTheStructThatHasTheMember(t *testing.T) {
	lib, app := checkTwoPackages(t, `package lib

type hid interface { Hid() string }
type X struct{ hid }
type Failure struct{ error }
type middle struct{ hid }
type Box struct{ middle }
type Deep struct{ X }
type Namer interface { Name() string }
type inner struct{ Namer }
type Shown struct{ inner }
type common struct{}
func (common) Get() int { return 1 }
type Common struct{ common }
type Open struct{ Namer }
type gen[T any] struct{ val T }
func (gen[T]) Get() int { return 2 }
type Gen[T any] struct{ common; val T }
type OverHiddenGeneric struct{ gen[int] }
type OverGeneric struct{ *Gen[int] }
type middleGeneric struct{ gen[int] }
type OverMiddleGeneric struct{ middleGeneric }
type Plain struct{}
func (Plain) Get() int { return 3 }
type Shows[T any] struct{ Plain; val T }
type OverShows struct{ Shows[int] }
`, `package app

import "lib"

type overX struct{ lib.X }
type DX overX
type overPointer struct{ *lib.X }
type DPointer overPointer
type overFailure struct{ lib.Failure }
type DFailure overFailure
type overBox struct{ lib.Box }
type DBox overBox
type overDeep struct{ lib.Deep }
type DDeep overDeep
type twice struct{ overX }
type DTwice twice
type DDirect lib.X
type DDeepDirect lib.Deep
type overShown struct{ lib.Shown }
type DShown overShown
type overCommon struct{ lib.Common }
type DCommon overCommon
type overOpen struct{ lib.Open }
type DOpen overOpen
type DHiddenGeneric lib.OverHiddenGeneric
type DGeneric lib.OverGeneric
type DMiddleGeneric lib.OverMiddleGeneric
type DShows lib.OverShows
`)

	named := func(pkg *types.Package, name string) *types.Named {
		return pkg.Scope().Lookup(name).Type().(*types.Named)
	}

	for _, arm := range []struct {
		defined string
		base    *types.Named
		method  string
		want    string // the fields walked, or "base" for the base's own forwarder
	}{
		{"DX", named(app, "overX"), "Hid", "X"},
		{"DPointer", named(app, "overPointer"), "Hid", "X"},
		{"DFailure", named(app, "overFailure"), "Error", "Failure"},
		{"DBox", named(app, "overBox"), "Hid", "Box"},
		{"DDeep", named(app, "overDeep"), "Hid", "Deep.X"},
		{"DTwice", named(app, "twice"), "Hid", "overX.X"},
		{"DDirect", named(lib, "X"), "Hid", "base"},
		{"DDeepDirect", named(lib, "Deep"), "Hid", "base"},
		{"DShown", named(app, "overShown"), "Name", "base"},
		{"DCommon", named(app, "overCommon"), "Get", "base"},
		{"DOpen", named(app, "overOpen"), "Name", "Open.Namer"},
		{"DHiddenGeneric", named(lib, "OverHiddenGeneric"), "Get", "none"},
		{"DGeneric", named(lib, "OverGeneric"), "Get", "none"},
		{"DMiddleGeneric", named(lib, "OverMiddleGeneric"), "Get", "base"},
		{"DShows", named(lib, "OverShows"), "Get", "Shows.Plain"},
	} {
		defined := named(app, arm.defined)
		selection := types.NewMethodSet(types.NewPointer(defined)).Lookup(lib, arm.method)

		if selection == nil {
			t.Fatalf("%s has no %s", arm.defined, arm.method)
		}

		path, hasEntry := definedTypeEntryPath(defined, arm.base, selection.Obj().(*types.Func))
		got := "none"

		if hasEntry {
			var names []string

			for _, field := range path {
				names = append(names, field.Name())
			}

			if got = strings.Join(names, "."); got == "" {
				got = "base"
			}
		}

		if got != arm.want {
			t.Errorf("%s.%s: the entry goes by %q, want %q", arm.defined, arm.method, got, arm.want)
		}
	}
}
