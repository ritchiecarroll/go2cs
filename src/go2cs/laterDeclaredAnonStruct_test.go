// laterDeclaredAnonStruct_test.go - Gbtc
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

// TestAnUnnamedStructDeclaredLaterImplementsAnInterface: a variable of an unnamed struct type becomes an interface in a
// file visited before the one that declares it, or above it in one file. The record that gives its C# type the interface
// was written only where the declaration came first, and the pointer adapter's name kept its marker.
func TestAnUnnamedStructDeclaredLaterImplementsAnInterface(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	const types = `
type namer interface{ Name() string }

type sizer interface{ Size() int }

type both interface {
	namer
	sizer
}

type item struct{ n int }

func (i item) Name() string { return "item" }
func (i item) Size() int    { return i.n }

var nop = struct {
	namer
	sizer
}{item{1}, item{2}}
`
	const uses = `
func value() both { return nop }

func pointer() both { return &nop }
`

	files := map[string]map[string]string{
		"first": {"a.go": types + uses},
		"below": {"a.go": uses + types},
		"other": {"a.go": uses, "b.go": types},
		// lib lifts its own unnamed struct, exported or with a field this package cannot name: no record here.
		"foreign": {"a.go": "\nimport \"example.com/later/lib\"\n\nfunc value() lib.Namer { return lib.Shown }\n\nfunc hidden() lib.Namer { return lib.Hidden }\n"},
	}

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/later\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type Namer interface{ Name() string }

type Item struct{}

func (Item) Name() string { return "lib" }

var Shown = struct{ Namer }{Item{}}

var Hidden = struct {
	Namer
	id int
}{Item{}, 1}
`)

	var imports strings.Builder

	for _, name := range []string{"below", "first", "foreign", "other"} {
		for file, body := range files[name] {
			writeModuleFile(t, filepath.Join(appDir, name, file), "package "+name+"\n"+body)
		}

		imports.WriteString("\t_ \"example.com/later/" + name + "\"\n")
	}

	writeModuleFile(t, filepath.Join(appDir, "main.go"), "package main\n\nimport (\n"+imports.String()+")\n\nfunc main() {}\n")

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

	out := filepath.Join(options.go2csPath, "src", "example.com", "later")

	for _, name := range []string{"first", "below", "other"} {
		packageInfo := readGenerated(t, filepath.Join(out, name, "package_info.cs"))

		for _, want := range []string{"[assembly: GoImplement<nopᴛ1, both>]", "[assembly: GoImplement<nopᴛ1, both>(Pointer = true)]"} {
			if !strings.Contains(packageInfo, want) {
				t.Errorf("%s: package_info.cs does not hold %s", name, want)
			}
		}

		if emitted := readGenerated(t, filepath.Join(out, name, "a.cs")); !strings.Contains(emitted, "new nopᴛ1жboth(Ꮡnop)") {
			t.Errorf("%s: the pointer's adapter is not named by the lifted type, in:\n%s", name, emitted)
		}
	}

	if packageInfo := readGenerated(t, filepath.Join(out, "foreign", "package_info.cs")); strings.Contains(packageInfo, "[assembly: GoImplement<") {
		t.Errorf("foreign: another package's unnamed struct is recorded as this package's, in:\n%s", packageInfo)
	}
}
