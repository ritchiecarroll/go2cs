// genericLiftKnownIssuesPin_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Pins the five generic-lift shapes docs/KnownIssues.md discloses ("A few generic shapes declared inside a function
// do not build"). None of them builds today, so none is a behavioral row; each is pinned on the EMISSION instead, so a
// later change that moves one of them has to move its pin, and with it the Known-issues entry (owner rule of
// 2026-12-01: a shape that is only disclosed is pinned).
//
//  1. The rest of FOUND B: a generic type declared inside a generic function, naming one of the function's own type
//     parameters. Its lift does not declare that parameter, and its instantiation is written from the Go name,
//     `new L<nint>`. A local generic type that names only its own parameters builds (row LocalGenericTypes).
//  2. A local ALIAS of an anonymous struct over a generic function's type parameters is emitted as a
//     `global using`, which cannot bind the function's parameters.
//  3. Retired: P3's NIT 2, a local type whose field is named like a type parameter it reaches only through ANOTHER
//     local named type, which kept the field's Go name, now renames it; the row GenericLiftAndDeepEmbed carries it
//     (fieldThroughLocal in localembed.go).
//  4. P3's NIT 3: a lift reused through the signature registry takes the READING function's parameter order.
//  5. P3's FOUND of 2026-12-01: a struct lifted out of a generic function is a different C# type from the same
//     struct spelled closed, so passing one where the other is declared does not build.
//  6. The same two types behind a POINTER: a generic struct's field of an unnamed struct, addressed where the struct
//     is spelled closed. The struct itself converts (row GenericUnnamedStructFields, closed).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const genericLiftKnownIssuesFixture = `package main

import "fmt"

// 1. The rest of FOUND B.
func runL[T any](v T) {
	type L[K any] struct {
		k K
		t T
	}
	l := L[int]{1, v}
	fmt.Println(l.k, l.t)
}

// 2. A local alias of a generic anonymous struct.
func swapped[K comparable, V any](m map[K]V) int {
	type pair = struct {
		K K
		V V
	}
	var out []pair
	for k, v := range m {
		out = append(out, pair{k, v})
	}
	return len(out)
}

// 4. NIT 3.
func ga[K comparable, V any](k K, v V) []struct {
	K K
	V V
} {
	return []struct {
		K K
		V V
	}{{k, v}}
}

func gb[V any, K comparable](k K, v V) []struct {
	K K
	V V
} {
	return []struct {
		K K
		V V
	}{{k, v}}
}

// 5. P3's FOUND: the lifted struct and the same struct spelled closed.
func pairs[K comparable, V any](k K, v V) []struct {
	Key K
	Val V
} {
	return []struct {
		Key K
		Val V
	}{{k, v}}
}

func plain(e struct {
	Key string
	Val int
}) string {
	return fmt.Sprint(e.Key, e.Val)
}

// 6. A pointer to a generic struct's unnamed field.
type held[T any] struct{ F struct{ X T } }

func address(h *held[int]) *struct{ X int } { return &h.F }

func main() {
	fmt.Println(address(&held[int]{}).X)
	runL("s")
	fmt.Println(swapped(map[string]int{"a": 1}), ga("a", 1)[0].K, gb("b", 2)[0].V)
	r := pairs("a", 1)
	fmt.Println(plain(r[0]))
}
`

// TestGenericLiftKnownIssuesArePinned converts the fixture once and asserts each shape's defective emission. A
// failure here means a shape MOVED: if it now builds, give it a behavioral row and retire its Known-issues line;
// if it moved to another wrong form, re-pin it and correct the entry.
func TestGenericLiftKnownIssuesArePinned(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/genericliftpins\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), genericLiftKnownIssuesFixture)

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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "genericliftpins", "main.cs"))

	for _, pin := range []struct{ shape, emitted string }{
		{"1. a local generic type that names the function's parameter: the instantiation names the Go name", "var l = new L<nint>(1, v.ΔCopy());"},
		{"1. ... and the lift does not declare the parameter", "partial struct runL_L<K> "},
		// Pin 2 moved with the nested-path render (genericArgumentListStart): the path inside the alias is dotted now,
		// and the alias still names the function's parameters, which a global using cannot bind.
		{"2. a local alias of a generic anonymous struct is a global using", "global using swapped_pairᴛ1 = go.example.com.main_package.swapped_pair<go.K, go.V>;"},
		{"4. NIT 3: the reused lift takes the reading function's parameter order", "internal static slice<ga_R0<V, K>> gb<V, K>(K k, V v)"},
		// Pin 5 asserts the two declarations as well as the call: a cure keeps the call line and changes one of them.
		{"5. the lifted struct passed where the closed struct is declared", "fmt.Println(plain(r[0]));"},
		{"5. ... the lift is a type of its own", "internal static slice<pairs_R0<K, V>> pairs<K, V>(K k, V v)"},
		{"5. ... and the closed struct another", "internal static @string plain(plain_e e)"},
		{"6. a pointer to the generic lift returned as a pointer to the closed one", "internal static ж<address_R0> address(ж<held<nint>> h) { return h.ᏑF; }"},
		{"6. ... whose field is of the generic lift", "public held_F<T> F;"},
	} {
		if !strings.Contains(mainCs, pin.emitted) {
			t.Errorf("known-issue shape %s moved: the emission no longer carries %q.\nUpdate the pin and docs/KnownIssues.md together.\n%s", pin.shape, pin.emitted, mainCs)
		}
	}
}
