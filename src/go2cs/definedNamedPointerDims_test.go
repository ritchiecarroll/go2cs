// definedNamedPointerDims_test.go - Gbtc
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

// TestDefinedTypeOverNamedPointerToArrayCarriesNoDims PINS a disclosed gap at today's emission, so that a cure
// flips it: a defined type over a named pointer-to-array type (`type P *[4]int; type P2 P`) is emitted as the
// same pointer struct as P, but without the array dims stamp P carries (`/*[4]*/`). Reflection then refuses the
// length of a nil P2's pointee by name where Go answers 4 (docs/KnownIssues.md, "Reflection refuses the length
// of an unnamed array type built without a value"). No std package, test file or atlas module declares such a
// type (census 0, 2026-12-08), which is why it is disclosed rather than cured.
//
// When this test fails because P2 now carries `/*[4]*/`, the gap is cured: remove the KnownIssues bullet and
// turn this pin into an assertion that both lines carry the stamp.
func TestDefinedTypeOverNamedPointerToArrayCarriesNoDims(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/dnpdims\n\ngo 1.23\n")

	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type P *[4]int

type P2 P

func main() {
	var q P2
	fmt.Println(q == nil)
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "dnpdims", "main.cs"))

	lines := map[string]string{}

	for _, line := range strings.Split(strings.ReplaceAll(mainCs, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)

		for _, name := range []string{"P", "P2"} {
			if strings.HasSuffix(line, "partial struct "+name+" /*ж<array<nint>>*/;") {
				lines[name] = line
			}
		}
	}

	// Control: the named pointer-to-array itself carries the stamp, so the arm below reads the stamping
	// route's own output and cannot pass because no declaration was stamped at all.
	if want := "/*[4]*/ partial struct P /*ж<array<nint>>*/;"; lines["P"] != want {
		t.Fatalf("control: want %q in main.cs, got %q:\n%s", want, lines["P"], mainCs)
	}

	// The pin: P2 is P's pointer struct with no dims stamp.
	if want := "partial struct P2 /*ж<array<nint>>*/;"; lines["P2"] != want {
		t.Errorf("pinned gap moved: want %q in main.cs, got %q. If P2 now carries /*[4]*/, the gap is cured: "+
			"remove its bullet from docs/KnownIssues.md and update this test.\n%s", want, lines["P2"], mainCs)
	}
}
