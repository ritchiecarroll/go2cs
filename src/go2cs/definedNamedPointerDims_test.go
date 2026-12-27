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

// TestDefinedTypeOverDefinedContainerCarriesItsDims: a type declared over a defined slice, map, channel or pointer
// carries the array dims comment of the type it is declared over (overNamedDimsComment). Go gives `type M2 M1` what
// `type M1 map[string][4]int` has; without the comment reflect.TypeFor[M2]() was not the type of an M2 value, and a nil
// M2's element had no length. A type over a defined array carries none: golib reads the length of the type its wrapper
// holds.
func TestDefinedTypeOverDefinedContainerCarriesItsDims(t *testing.T) {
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

type M map[string][4]int

type M2 M

type K map[[4]int]bool

type K2 K

type L [][4]int

type L2 L

type L3 L2

type C chan [4]int

type C2 C

type A [4]int

type A2 A

func main() {
	var q P2
	fmt.Println(q == nil, M2{}, K2{}, L3{}, C2(nil) == nil, A2{})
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
	mainCs = strings.ReplaceAll(mainCs, "\r\n", "\n")

	for name, comment := range map[string]string{"P": "/*[4]*/ ", "P2": "/*[4]*/ ", "M": "/*[4]*/ ", "M2": "/*[4]*/ ", "K": "/*key[4]*/ ", "K2": "/*key[4]*/ ",
		"L": "/*[4]*/ ", "L2": "/*[4]*/ ", "L3": "/*[4]*/ ", "C": "/*[4]*/ ", "C2": "/*[4]*/ ", "A": "", "A2": ""} {
		if want := "\n" + comment + "partial struct " + name + " /*"; !strings.Contains(mainCs, want) {
			t.Errorf("want a line that begins %q in main.cs:\n%s", want[1:], mainCs)
		}
	}
}
