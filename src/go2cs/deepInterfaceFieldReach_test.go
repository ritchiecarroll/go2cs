// deepInterfaceFieldReach_test.go - Gbtc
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

// checkTwoPackages type-checks a package lib and a package app that imports it.
func checkTwoPackages(t *testing.T, libSource, appSource string) (lib, app *types.Package) {
	t.Helper()

	fset := token.NewFileSet()

	check := func(path, source string, imports types.Importer) *types.Package {
		file, err := parser.ParseFile(fset, path+".go", source, 0)

		if err != nil {
			t.Fatal(err)
		}

		pkg, err := (&types.Config{Importer: imports}).Check(path, fset, []*ast.File{file}, nil)

		if err != nil {
			t.Fatal(err)
		}

		return pkg
	}

	lib = check("lib", libSource, importer.Default())
	app = check("app", appSource, importerFunc(func(string) (*types.Package, error) { return lib, nil }))

	return lib, app
}

// An interface embedded below a struct embed is reached as a member of the struct by the field's name. Where the name
// selects something else, or nothing, Go promotes the methods all the same, and each is called on the struct's own embed.
func TestDeepInterfaceHasHopsWhereItsFieldNameDoesNotReachIt(t *testing.T) {
	_, app := checkTwoPackages(t, `package lib

type Pair interface { First() string; Second() string }
type hidden struct{ Pair }
type Box struct{ hidden }
type Direct struct{ Pair }
type Failure struct{ error }
type Sealed interface{ Name() string; sealed() }
type SealBox struct{ Sealed }
type hiddenSeal struct{ Sealed }
type HiddenSealBox struct{ hiddenSeal }
type HiddenField struct { hiddenSeal; Sealed int }
type Mark interface{ mark() }
type base struct{ error }
type hiddenDefined base
type Open = hiddenDefined
type hiddenStruct struct{ error }
type OpenStruct = hiddenStruct
type Defined base
type Renamed Direct
`, `package app

import "lib"

type Pair interface{ Third() string }

type wrap struct{ lib.Pair }
type other struct{ Pair }

type reached struct{ wrap }
type reachedThroughHidden struct{ lib.Box }
type reachedByPointer struct{ *reached }
type near struct { *wrap; lib.Pair }
type reachedAfterADeeperOne struct{ *near }

type Getter[T any] interface { Get() T; Name() string }
type getWrap[T any] struct{ Getter[T] }
type reachedGeneric struct{ getWrap[int] }
type alias = lib.Pair
type aliasWrap struct{ alias }
type reachedByAlias struct{ aliasWrap }

type byField struct { wrap; Pair string }
type byFieldBesideAPointer struct { Pair int; *lib.Direct }
func (byFieldBesideAPointer) First() string { return "" }
type byMethod struct{ wrap }
func (byMethod) Pair() string { return "" }
type byTwoFields struct { wrap; other }
type byForeignField struct{ lib.Failure }
type sameName struct{ lib.Pair }
type Sealed struct{ lib.Sealed }
type byUnexportedMethod struct{ Sealed }
type throughTheirs struct { *lib.SealBox; Sealed int }
type throughTheirHidden struct { lib.HiddenSealBox; Sealed int }
type hiddenByTheirField struct{ lib.HiddenField }
type ambiguous struct { wrap; sameName }
type deeperWrap struct{ wrap }
type nearerAlias struct { deeperWrap; aliasWrap }
type Holder struct{ Pair3 }
type Pair3 struct{ lib.Pair }
type Doc struct { Holder; Pair int }

type Mark struct{ lib.Mark }
type byMember struct{ Mark }
type byMemberBelow struct{ byMember }
type byMemberPointer struct{ *Mark }
type byHiddenDefined struct{ lib.Open }
type byHiddenDefinedPointer struct{ *lib.Open }
type byHiddenStruct struct{ lib.OpenStruct }
type byDefined struct{ lib.Defined }

type direct struct{ lib.Direct }
type Other = lib.Direct
type twoNamesByAlias struct { *Other; direct }
type twoNamesByDefinition struct { lib.Renamed; direct }
`)

	for name, want := range map[string]string{
		"reached": "Pair", "reachedThroughHidden": "Pair", "reachedByPointer": "Pair", "reachedAfterADeeperOne": "Pair",
		"reachedGeneric": "Getter", "reachedByAlias": "alias",
		"byField": "wrap wrap", "byFieldBesideAPointer": "Direct.Value", "byMethod": "wrap wrap", "byTwoFields": "wrap wrap other",
		"byForeignField": "Failure", "Doc": "Holder Holder",
		// lib's sealed is called on the interface, and Name on the struct's own embed, which has it.
		"byUnexportedMethod": "Sealed Sealed.ΔSealed", "throughTheirs": "SealBox.Value SealBox.Value.Sealed",
		"throughTheirHidden": "HiddenSealBox HiddenSealBox.Sealed", "hiddenByTheirField": "HiddenField",
		"ambiguous": "", "nearerAlias": "alias",
		// All of lib.Mark's methods are hidden: the record goes by the struct Mark, which embeds it, and a pointer to it by the interface.
		"byMember": "Mark", "byMemberBelow": "Mark", "byMemberPointer": "Mark.Value.ΔMark",
		// The entries of another package's unexported defined type are internal to it, and no forwarder can call them.
		"byHiddenDefined": "", "byHiddenDefinedPointer": "", "byHiddenStruct": "OpenStruct", "byDefined": "Defined",
		// One field, come to by two names of its struct, is one interface.
		"twoNamesByAlias": "Pair", "twoNamesByDefinition": "Pair",
	} {
		var got []string

		for _, deep := range deepPromotedInterfaces(app.Scope().Lookup(name).Type(), app) {
			if deep.hops == nil {
				got = append(got, deep.fieldName)
			}

			for _, hop := range deep.hops {
				got = append(got, embedPathAccess(hop, app.Scope().Lookup(name).Type(), name))
			}
		}

		if strings.Join(got, " ") != want {
			t.Errorf("%s: reached through %q, want %q", name, got, want)
		}
	}
}

// go2cs-gen refuses the record of an interface where a method of it has a second provider and another package's struct,
// whose embeds it cannot see, is on the way to one of the two (GO2CS0003).
func TestSecondProviderBeyondPackageIsSeen(t *testing.T) {
	lib, app := checkTwoPackages(t, `package lib

type Named interface{ Name() string }
type Option struct{ Named }
type Outer struct{ Option }
type Text string
func (Text) Name() string { return "" }
`, `package app

import "lib"

type option struct{ lib.Named }
type low struct{ lib.Option }
type own struct{ lib.Text }
type own2 struct{ own }

type twoDepths struct { *lib.Option; low }
type bothBeyond struct { *lib.Outer; lib.Option }
type anotherMethod struct { lib.Option; own2 }

type one struct{ lib.Option }
type oneBelow struct{ *low }
type inPackage struct { option; own2 }
`)

	named := lib.Scope().Lookup("Named").Type().Underlying().(*types.Interface)

	for name, want := range map[string]bool{
		"twoDepths": true, "bothBeyond": true, "anotherMethod": true,
		"one": false, "oneBelow": false,
	} {
		if got := hasSecondProviderBeyondPackage(app.Scope().Lookup(name).Type(), []*types.Func{named.Method(0)}, app); got != want {
			t.Errorf("%s: %v, want %v", name, got, want)
		}
	}
}

const interfaceNamedAsItsStructFixture = `package main

import "fmt"

type inner struct{ fmt.Stringer }

type Stringer struct{ *inner }

type pair interface { First() string; Second() string }

type wrap struct{ pair }

type half struct{}

func (half) First() string { return "" }

func Run() {
	type local struct { wrap; half }
	_ = local{}
}

func main() {}
`

// A struct named as the interface below it has no member of that name (CS0542), and a function's own type is internal
// (CS0051 for a public forwarder of it).
func TestDeepForwardersNameTheRenamedFieldAndTheLocalAccess(t *testing.T) {
	isolateConverterPathGlobals(t)
	withDynamicTypeRegistry(t, func() {
		mainCs := convertFunnelFixture(t, "example.com/deepnames", "deepnames", interfaceNamedAsItsStructFixture)

		if !strings.Contains(mainCs, "Stringer recvᴛ) => recvᴛ.ΔStringer.String();") {
			t.Errorf("Stringer has no forwarder over the renamed member:\n%s", mainCs)
		}

		if !strings.Contains(mainCs, "internal static @string Second(this Run_local recvᴛ) => recvᴛ.pair.Second();") {
			t.Errorf("the forwarder of the function's own type is not internal:\n%s", mainCs)
		}
	})
}
