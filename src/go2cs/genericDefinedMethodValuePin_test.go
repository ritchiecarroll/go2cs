// genericDefinedMethodValuePin_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestGenericDefinedMethodValueKnownIssuePinned pins what the converter writes today for a METHOD VALUE of a method a
// generic defined type promotes (`type G[T any] gbase[T]`, gbase embedding a struct whose Set has a pointer
// receiver): `Ꮡg.Set`, a member the box does not have (CS1061), because no promoted method-set entries are emitted for
// a generic defined type (definedTypePromotedForwarders.go, "Not covered"). docs/KnownIssues.md discloses it. The call
// `g.Set(1)` beside it converts and runs. The pin exists so a change to this emission, the fix included, fails here and
// points at the entry, which must then be updated or retired.
func TestGenericDefinedMethodValueKnownIssuePinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/genmethodvalue\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type gbase[T any] struct {
	inner
	t T
}

type gdefined[T any] gbase[T]

func main() {
	var g gdefined[string]
	g.Set(1)
	gf := g.Set
	gf(2)
	fmt.Println(g.v)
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

	main := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "genmethodvalue", "main.cs"))

	const entry = "docs/KnownIssues.md#a-method-value-of-a-method-a-generic-defined-type-promotes-does-not-build"

	for _, arm := range []struct {
		name, want string
	}{
		{"the call binds through the embed", "Ꮡg.of(gdefined<@string>.Ꮡinner).Set(1);"},
		{"the method value names a member the box does not have", "var gf = Ꮡg.Set;"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	if strings.Contains(main, "GoPromoted") {
		t.Errorf("a promoted method-set entry is emitted for the generic defined type")
	}

	// The entry the pin points at exists under that anchor.
	docs, err := os.ReadFile(filepath.Join("..", "..", "docs", "KnownIssues.md"))

	if err != nil {
		t.Fatalf("read docs/KnownIssues.md: %v", err)
	}

	if anchor := entry[strings.Index(entry, "#")+1:]; !strings.Contains(string(docs), "{#"+anchor+"}") {
		t.Errorf("docs/KnownIssues.md has no {#%s} anchor", anchor)
	}

	if t.Failed() {
		t.Logf("this emission is disclosed at %s; if it changed, update or retire that entry with this test\nmain.cs:\n%s",
			entry, main)
	}
}
