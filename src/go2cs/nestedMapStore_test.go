// nestedMapStore_test.go - Gbtc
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

// TestWriteToAnElementOfANestedMap pins the emission of a write whose map is itself an element of a map. The outer
// index is a value, and an indexer setter on it is CS1612, so the write takes golib's MapRef, also where the outer
// map is a type parameter's core type; an inner map of a type parameter's type is indexed as it stands. A plain store keeps its Set call, without a semicolon of its own in a for
// clause (CS1003), and a map held in a variable, a field or a slice element is
// indexed as it stands, as is a slice held in a map. The behavioral program NestedMapStore runs them.
func TestWriteToAnElementOfANestedMap(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/nestedmapstore\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type counts map[string]int
type box struct{ m map[string]int }

func outer[M ~map[string]map[string]int](m M) { m["x"]["o"]-- }
func inner[M ~map[string]int](m map[string]M) { m["x"]["i"]++ }
func pair() (int, bool)                       { return 1, true }

func main() {
	m := map[string]map[string]int{"x": {}}
	m["x"]["a"]++
	m["x"]["b"] += 2
	(m["x"])["c"]++
	var ok bool
	m["x"]["d"], ok = pair()
	m["x"]["e"] = 3
	for m["x"]["f"] = 0; m["x"]["f"] < 2; m["x"]["f"]++ {
	}
	for i := 0; i < 2; m["x"]["p"] = i {
		i++
	}
	d := map[int]counts{1: {}}
	d[1]["g"]++
	s := []map[string]int{{}}
	s[0]["h"]++
	b := box{s[0]}
	b.m["j"]++
	s[0]["k"] = m["x"]["a"]
	n := map[string][]int{"x": {1}}
	n["x"][0]++
	outer(m)
	inner(m)
	fmt.Println(m, d, s, b, n, ok)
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "nestedmapstore", "main.cs"))

	for _, want := range []string{
		`builtin.MapRef(m["x"])["a"]++;`,
		`builtin.MapRef(m["x"])["b"] += 2;`,
		`["c"]++;`,
		`(builtin.MapRef(m["x"])["d"], ok) = pair();`,
		`m["x"].Set("e", 3);`,
		`i < 2; m["x"].Set("p", i)) {`,
		`for (m["x"].Set("f", 0); m["x"]["f"] < 2; builtin.MapRef(m["x"])["f"]++) {`,
		`builtin.MapRef(d[1])["g"]++;`,
		`    s[0]["h"]++;`,
		`    b.m["j"]++;`,
		`    n["x"][0]++;`,
		`s[0].Set("k", m["x"]["a"]);`,
		`builtin.MapRef(m["x"u8])["o"]--;`,
		` m["x"]["i"u8]++;`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a write to an element of a nested map: missing %q", want)
		}
	}

	if t.Failed() {
		t.Log(cs)
	}
}
