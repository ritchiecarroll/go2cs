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
	"testing"
)

// An interface embedded below a struct embed is reached as a member of the struct by the field's name. Where the name
// selects something else, or nothing, a record or a forwarder over it does not build: 1.26.11.1 wrote neither.
func TestDeepInterfaceIsReturnedOnlyWhereItsFieldNameReachesIt(t *testing.T) {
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

	lib := check("lib", `package lib

type Pair interface { First() string; Second() string }
type hidden struct{ Pair }
type Box struct{ hidden }
type Direct struct{ Pair }
type Failure struct{ error }
`, importer.Default())

	app := check("app", `package app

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
`, importerFunc(func(string) (*types.Package, error) { return lib, nil }))

	for name, want := range map[string]int{
		"reached": 1, "reachedThroughHidden": 1, "reachedByPointer": 1, "reachedAfterADeeperOne": 1,
		"reachedGeneric": 1, "reachedByAlias": 1,
		"byField": 0, "byFieldBesideAPointer": 0, "byMethod": 0, "byTwoFields": 0, "byForeignField": 0,
	} {
		if found := deepPromotedInterfaces(app.Scope().Lookup(name).Type(), app); len(found) != want {
			t.Errorf("%s: %d deep interfaces, want %d", name, len(found), want)
		}
	}
}
