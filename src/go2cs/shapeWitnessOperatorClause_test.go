// shapeWitnessOperatorClause_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestShapeWitnessCarriesItsInterfacesOperatorClauses pins that the generic witness of an interface over a type set,
// `Keyer[K cmp.Ordered]`, repeats the clause of the interface's own declaration. The witness names Keyer<K>, which C#
// refuses for an unconstrained K (CS0314). An interface over `comparable` has no such clause. The behavioral program
// WitnessOperatorClause runs a store built on one.
func TestShapeWitnessCarriesItsInterfacesOperatorClauses(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/witclause\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

import "cmp"

type Keyer[K cmp.Ordered] interface{ Key() K }

type Store[K cmp.Ordered, V Keyer[K]] struct{ items map[K]V }

func (s Store[K, V]) First(v V) K { return v.Key() }

type Tagger[K comparable] interface{ Tag() K }

type Tags[K comparable, V Tagger[K]] struct{ items map[K]V }

func (s Tags[K, V]) First(v V) K { return v.Tag() }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/witclause/lib"
)

type user string

func (u user) Key() string { return string(u) }

func (u user) Tag() int { return len(u) }

func main() {
	fmt.Println(lib.Store[string, user]{}.First("a"), lib.Tags[int, user]{}.First("b"))
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "witclause", "main.cs"))

	for _, want := range []string{
		`new lib.Store<@string, user, `,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("the generic witness of an interface over a type set: missing %q", want)
		}
	}

	info := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "witclause", "lib", "package_info.cs"))

	for _, want := range []string{
		"where T : Keyer<K> where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new() {",
		"where T : Tagger<K> { public static K Tag(",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("the generic witness of an interface over a type set: missing %q in\n%s", want, info)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}
