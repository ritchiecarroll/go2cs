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

// TestTwoInstancesToOneClosedGenericInterfacePinned pins the Known issue "Two instantiations of one generic type,
// converted to one instantiation of a generic interface, do not build": another package's `TBox[int]` and `TBox[bool]`,
// each converted by pointer to `Tagged[string]`, whose method does not mention its parameter. Neither pair takes the
// open route (the interface is generic, and its argument is not the type's own), so each is recorded CLOSED, and the
// pointer adapter go2cs-gen writes for a closed record is named from the type and the interface without their type
// arguments: both casts name one class, which is defined twice (CS0102/CS0111/CS8646). An internal test's cast of a
// production generic records and names its pair the same way. A cure changes the casts.
func TestTwoInstancesToOneClosedGenericInterfacePinned(t *testing.T) {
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

	if got := strings.Count(main, "new lib_TBoxжTagged(Ꮡ("); got != 2 {
		t.Errorf("both casts should name the one closed adapter, lib_TBoxжTagged; found %d in:\n%s", got, main)
	}

	info := readGenerated(t, filepath.Join(appOut, "package_info.cs"))

	for _, instance := range []string{"TBox<nint>", "TBox<bool>"} {
		recorded := false

		for _, line := range strings.Split(info, "\n") {
			if strings.Contains(line, "[assembly: GoImplement<") && strings.Contains(line, instance) && strings.Contains(line, "Tagged<@string>>(Pointer = true)") {
				recorded = true
			}
		}

		if !recorded {
			t.Errorf("the pair of %s is not recorded closed in:\n%s", instance, info)
		}
	}
}
