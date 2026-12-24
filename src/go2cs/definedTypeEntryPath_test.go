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
type getter[T any] interface { Get() T }
type OverGetter struct{ getter[int] }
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
type DGetter lib.OverGetter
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
		{"DGetter", named(lib, "OverGetter"), "Get", "base"},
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

// The member go2cs-gen writes, or does not write, for a method that a struct's embeds promote. It reads the source of the
// struct's own package, and what a type of another package has itself. No type has one through a generic struct that it
// embeds itself. The nine forms are what 838 generated programs of up to four embeds showed (2026-12-24); before, only the
// base's own embed was asked, and `type D lib.HidesOver` did not build (CS1929).
func TestAStructHasThePromotedMemberItsGeneratorWrites(t *testing.T) {
	_, app := checkTwoPackages(t, `package lib

type G[T any] struct{ val T }
func (G[T]) Pair() string { return "" }
type Over struct{ *G[string] }
type OverOver struct{ Over }
type Plain struct{}
func (Plain) Pair() string { return "" }
type M[T any] struct{ Plain }
type OverM struct{ M[int] }
type Pairer[T any] interface { Pair() string }
type OverPairer struct{ Pairer[int] }
`, `package app

import "lib"

type Direct struct{ lib.G[int] }
type hidesG struct{ lib.G[int] }
type HidesG struct{ hidesG }
type OverDirect struct{ lib.Over }
type hidesOver struct{ lib.Over }
type HidesOver struct{ hidesOver }
type HidesOverPointer struct{ *hidesOver }
type HidesOverOver struct{ lib.OverOver }
type hidesM struct{ lib.M[int] }
type HidesM struct{ hidesM }
type hidesOverM struct{ lib.OverM }
type HidesOverM struct{ hidesOverM }
type hidesPairer struct{ lib.OverPairer }
type HidesPairer struct{ hidesPairer }
`)

	for name, want := range map[string]bool{
		"Direct": false, "HidesG": true, "OverDirect": false, "HidesOver": false, "HidesOverPointer": false,
		"HidesOverOver": true, "HidesM": true, "HidesOverM": false, "HidesPairer": true,
	} {
		base := app.Scope().Lookup(name).Type().(*types.Named)
		index := types.NewMethodSet(types.NewPointer(base)).Lookup(app, "Pair").Index()

		var path []*types.Var
		owner := types.Type(base)

		for _, field := range index[:len(index)-1] {
			path = append(path, promotionNamed(owner).Underlying().(*types.Struct).Field(field))
			owner = path[len(path)-1].Type()
		}

		if got := hasPromotedMember(base, path); got != want {
			t.Errorf("%s: has a member for Pair is %v, want %v", name, got, want)
		}
	}
}
