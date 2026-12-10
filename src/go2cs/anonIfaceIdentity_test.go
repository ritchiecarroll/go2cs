// anonIfaceIdentity_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// W1: an anonymous interface this package spells, IDENTICAL to one a direct import lifted publicly, names the import's
// lift and declares none of its own (importedIdenticalInterfaceLift), however it is spelled: a method list, an
// embedding of a named interface with the same method set, or other parameter names. And W8: a value of that foreign
// anonymous lift adapts to a local interface through the adapter go2cs-gen names, prefixed with the lift's package.
// Scope pins: an interface with an unexported method is never identical across packages, and one whose methods name an
// anonymous type is not reused; both keep their own lifts.

const anonIdentityLib = `package lib

type Finder interface {
	FindByName(name string) (int, error)
}

type Options struct {
	Resolver interface {
		FindByName(name string) (int, error)
	}
	Hidden interface{ hidden() }
	Shaped interface{ Shape() struct{ X int } }
}

type Table struct{}

func (Table) FindByName(name string) (int, error) { return len(name), nil }

func Use(o Options) int { n, _ := o.Resolver.FindByName("ab"); return n }

func Get(o Options) interface {
	FindByName(name string) (int, error)
} {
	return o.Resolver
}
`

const anonIdentityMain = `package main

import (
	"fmt"

	"example.com/app/lib"
)

type byName interface {
	FindByName(name string) (int, error)
}

type listed struct {
	r interface {
		FindByName(name string) (int, error)
	}
}

type embedded struct {
	R interface{ lib.Finder }
}

type renamed struct {
	r interface {
		FindByName(key string) (int, error)
	}
}

type hiddenKeep struct{ h interface{ hidden() } }

type shapedKeep struct {
	s interface{ Shape() struct{ X int } }
}

func main() {
	l := listed{r: lib.Table{}}
	e := embedded{R: lib.Table{}}
	r := renamed{r: lib.Table{}}
	fmt.Println(lib.Use(lib.Options{Resolver: l.r}), lib.Use(lib.Options{Resolver: e.R}), lib.Use(lib.Options{Resolver: r.r}))
	var b byName = l.r
	var g byName = lib.Get(lib.Options{Resolver: lib.Table{}})
	n, _ := b.FindByName("xyz")
	fmt.Println(n, g == nil, hiddenKeep{}.h == nil, shapedKeep{}.s == nil)
}
`

func TestAnonymousInterfaceReusesImportedIdenticalLift(t *testing.T) {
	drainLiftGates(t)
	out := convertInlineModuleWith(t, "app", map[string]string{"lib/lib.go": anonIdentityLib, "main.go": anonIdentityMain}, "")

	lib := readGeneratedPackage(t, filepath.Join(out, "lib"))

	if !strings.Contains(lib, "interface Options_Resolver") {
		t.Fatalf("PRECONDITION: lib does not lift Options.Resolver as Options_Resolver, so there is nothing to reuse:\n%s", lib)
	}

	main := readGeneratedPackage(t, out)
	const reused = "lib_package.Options_Resolver"

	for _, own := range []string{"interface listed_r", "interface embedded_R", "interface renamed_r"} {
		if strings.Contains(main, own) {
			t.Errorf("main declares its own %q for an interface identical to lib's Options_Resolver; it must name lib's lift", own)
		}
	}

	if got := strings.Count(main, reused+" r;") + strings.Count(main, reused+" R;"); got != 3 {
		t.Errorf("want the three fields (method list, embedding, renamed parameter) typed %s, found %d:\n%s", reused, got, main)
	}

	// Two sources of lib's anonymous lift: lib.Get's result, foreign at base too (so this half is W8 alone), and l.r,
	// foreign once main reuses the lift.
	if got := strings.Count(main, "lib_Options_ResolverᴠbyName.ᐧFrom("); got != 2 || strings.Contains(main, " Options_ResolverᴠbyName.ᐧFrom(") {
		t.Errorf("want both values of lib's anonymous lift adapted to byName through the prefixed lib_Options_ResolverᴠbyName "+
			"(W8), found %d:\n%s", got, main)
	}

	for _, own := range []string{"interface hiddenKeep_h", "interface shapedKeep_s"} {
		if !strings.Contains(main, own) {
			t.Errorf("main lost its own %q: an unexported-method interface is never identical across packages, and one whose "+
				"methods name an anonymous type is not reused:\n%s", own, main)
		}
	}

	if err := unresolvedDynamicTypeError(); err != nil {
		t.Errorf("a site was left as raw Go text: %v", err)
	}
}
