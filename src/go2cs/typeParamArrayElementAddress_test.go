// typeParamArrayElementAddress_test.go - Gbtc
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

// TestTypeParamArrayElementAddressAliases guards the address of an element through a type parameter whose type is a
// pointer to an array, with one core pointer type (`[P ~*[3]int]`) or erased (`[P *[3]int]`): `&p[i]` aliases the
// element through the box, `(p?.Box).at<E>(i)` or the box's own `.at<E>(i)`, as a plain `*[3]int` does, and so does
// the base of `&p[i].x`. Boxing a copy of the element (`Ꮡ(p.Value[1])`, `Ꮡ(p[1])`) lost every write through it.
// Behavioral TypeParamPointerCoreConv runs the shapes against Go.
func TestTypeParamArrayElementAddressAliases(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/elemaddr\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type cell struct{ x int }

func tilde[P ~*[2]cell](p P, i int) int {
	q := &p[i]
	r := &p[1].x
	*r = 7
	return q.x
}

func exact[P *[2]cell](p P, i int) int {
	q := &p[i]
	r := &p[1].x
	*r = 7
	return q.x
}

func main() {
	a, b := [2]cell{}, [2]cell{}
	_ = tilde(&a, 0) + exact(&b, 1)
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

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "elemaddr", "main.cs")), "\r\n", "\n")

	for _, want := range []string{
		"    var q = (p?.Box).at<cell>(i);\n",    // the core pointer's element address
		"    var r = (p?.Box).at<cell>(1).Ꮡx;\n", // and the base of a field address in it
		"    var q = p.at<cell>(i);\n",           // the erased parameter's
		"    var r = p.at<cell>(1).Ꮡx;\n",        // and its field address's base
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("an element address through a pointer-to-array type parameter changed: want %q in main.cs:\n%s", want, mainCs)
		}
	}
}
