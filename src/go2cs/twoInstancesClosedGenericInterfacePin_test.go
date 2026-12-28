// twoInstancesClosedGenericInterfacePin_test.go - Gbtc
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

// TestTwoInstancesToOneClosedGenericInterface: another package's `TBox[int]` and `TBox[bool]`, each converted by pointer
// to `Tagged[string]`, whose method does not mention its parameter. The two take one adapter class, which is generic over
// the parameters of both (parameterizedInterfaceAdapter.go), and each cast names it at its own arguments. A closed record
// for each defined one class twice (CS0102/CS0111/CS8646).
func TestTwoInstancesToOneClosedGenericInterface(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/tagtwo\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

// Tagged never uses its parameter.
type Tagged[U any] interface{ Name() string }

type TBox[T any] struct{ V T }

func (b *TBox[T]) Name() string { return "TBox" }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/tagtwo/lib"
)

func main() {
	var a lib.Tagged[string] = &lib.TBox[int]{V: 1}
	var b lib.Tagged[string] = &lib.TBox[bool]{V: true}
	fmt.Println(a.Name(), b.Name())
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

	appOut := filepath.Join(options.go2csPath, "src", "example.com", "tagtwo")
	main := readGenerated(t, filepath.Join(appOut, "main.cs"))

	for _, cast := range []string{"new lib_TBoxжTagged<nint, @string>(Ꮡ(", "new lib_TBoxжTagged<bool, @string>(Ꮡ("} {
		if got := strings.Count(main, cast); got != 1 {
			t.Errorf("each cast should name the adapter at its own arguments, %s; found %d in:\n%s", cast, got, main)
		}
	}

	info := readGenerated(t, filepath.Join(appOut, "package_info.cs"))

	record := "[assembly: GoImplement(typeof(go.example.com.tagtwo.lib_package.TBox<>), typeof(go.example.com.tagtwo.lib_package.Tagged<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]"

	if got := strings.Count(info, "[assembly: GoImplement"); got != 1 || !strings.Contains(info, record) {
		t.Errorf("the pair should have the one record %s in:\n%s", record, info)
	}
}
