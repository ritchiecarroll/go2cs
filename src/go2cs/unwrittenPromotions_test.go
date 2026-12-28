// unwrittenPromotions_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

const unwrittenLib = `package lib

type decoder interface { Decode() string; seal() }
type Decoder interface{ Decode() string }
type Hidden struct{ decoder }
type Outer struct{ Hidden }
type Near struct{ Decoder }
type Far struct{ Near }
type V struct{}
func (V) Decode() string { return "" }
type P struct{}
func (*P) Decode() string { return "" }
`

const unwrittenMain = `package main

import "lib"

type own interface{ Decode() string }
type mine struct{ lib.V }
type mineP struct{ lib.P }

type Hidden struct{ lib.Hidden }          // Hidden.Decode
type Outer struct{ lib.Outer }            // Outer.Decode
type ToHidden struct{ *lib.Hidden }       // Hidden.Decode
type Over struct{ Hidden }                // Hidden.Decode
type Beside struct { lib.Far; mine }      // mine.Decode
type BesideP struct { lib.Far; mineP }    // mineP.Decode pointer
type OverBeside struct{ Beside }          // Beside.Decode

type Exported struct{ lib.Near }          // -
type Direct struct{ own }                 // -
type Value struct{ mine }                 // -
type Shallow struct { lib.Far; lib.V }    // -
type Tied struct { lib.Hidden; lib.Near } // -
type Declares struct{ lib.Hidden }        // -
func (Declares) Decode() string { return "" }
`

type unwrittenImporter map[string]*types.Package

func (i unwrittenImporter) Import(path string) (*types.Package, error) { return i[path], nil }

// Each struct's comment names the embed and the method it needs a forwarder for, or - for none: a record names the interface,
// go2cs-gen writes the forwarder, or Go promotes nothing.
func TestUnwrittenPromotions(t *testing.T) {
	fset := token.NewFileSet()
	imports := unwrittenImporter{}
	var main *ast.File

	for _, source := range []struct{ path, text string }{{"lib", unwrittenLib}, {"main", unwrittenMain}} {
		file, err := parser.ParseFile(fset, source.path+".go", source.text, parser.ParseComments)

		if err != nil {
			t.Fatal(err)
		}

		pkg, err := (&types.Config{Importer: imports}).Check(source.path, fset, []*ast.File{file}, nil)

		if err != nil {
			t.Fatal(err)
		}

		imports[source.path], main = pkg, file
	}

	asked := 0

	for line := range strings.Lines(unwrittenMain) {
		declaration, want, ok := strings.Cut(line, "//")
		name, _, _ := strings.Cut(strings.TrimPrefix(declaration, "type "), " ")

		if !ok {
			continue
		}

		asked++
		got := "-"

		for _, promotion := range unwrittenPromotions(imports["main"].Scope().Lookup(name).Type(), imports["main"]) {
			got = fmt.Sprintf("%s.%s", promotion.embed.Name(), promotion.method.Name())

			if !promotion.valueReceiver {
				got += " pointer"
			}
		}

		if want = strings.TrimSpace(want); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}

	if asked != 13 || main == nil {
		t.Fatalf("%d structs asked", asked)
	}
}
