// initOrderInvisibleCall_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the calls a package outside GOROOT keeps as field initializers although they are calls (orderInvisibleCall):
// errors.New and fmt.Errorf over constant arguments, the builtin make and new over constants and types, and the regexp
// constructors over a constant pattern that compiles (one that does not panics, so it keeps its place). A sentinel error (`var ErrX = errors.New("x")`) must stay a field,
// never move into the ordered ᴛᴛinit; any other call, or one of those over a non-constant argument, stays observable.
package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestOrderInvisibleCallsAreTheSentinelConstructorsOverConstants(t *testing.T) {
	const source = `package p

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const prefix = "p: "

var name = "x"
var errBase = errors.New("base")

func build() error { return nil }

var (
	sentinel   = errors.New("sentinel")
	folded     = errors.New(prefix + "folded")
	formatted  = fmt.Errorf("bad %s %d", "value", 3)
	fromVar    = errors.New(name)
	wrapping   = fmt.Errorf("wrap: %w", errBase)
	notListed  = strings.ToUpper("x")
	localCall  = build()
	parenthesized = (errors.New("p"))
	table = make(map[string]int)
	sized = make([]int, 4)
	sizedByVar = make([]int, len(name))
	boxed = new(int)
	pattern = regexp.MustCompile("a+")
	posix = regexp.MustCompilePOSIX("a|b")
	badPattern = regexp.MustCompile("(")
	patternByVar = regexp.MustCompile(name)
)
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", source, 0)

	if err != nil {
		t.Fatal(err)
	}

	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}}
	config := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := config.Check("p", fset, []*ast.File{file}, info)

	if err != nil {
		t.Fatal(err)
	}

	want := map[string]bool{
		"sentinel": false, "folded": false, "formatted": false, "parenthesized": false,
		"table": false, "sized": false, "boxed": false, "pattern": false, "posix": false,
		"fromVar": true, "wrapping": true, "notListed": true, "localCall": true, "sizedByVar": true,
		"badPattern": true, "patternByVar": true,
	}

	seen := 0

	for _, initializer := range info.InitOrder {
		name := initializer.Lhs[0].Name()
		observable, listed := want[name]

		if !listed {
			continue
		}

		seen++

		if got := observableInitializer(info, pkg.Scope(), initializer.Rhs); got != observable {
			t.Errorf("observableInitializer(%s) = %v, want %v", name, got, observable)
		}
	}

	if seen != len(want) {
		t.Fatalf("checked %d initializers, want %d", seen, len(want))
	}
}
