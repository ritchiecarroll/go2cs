// funcNamedMain_test.go - Gbtc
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

// TestFuncNamedMainUsesBindTheFunction pins that a use of a package function named Main has the name its declaration
// has, ΔMain. C# keeps Main for the program's entry point, so the bare name ran the program again, or did not build
// where the result was used (CS1503). A local named Main keeps its own name. The behavioral program FuncNamedMain
// runs them.
func TestFuncNamedMainUsesBindTheFunction(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/funcmain\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), "package lib\n\nfunc Main(s string) string { return s }\n\nfunc Twice() string { return Main(\"a\") + Main(\"b\") }\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/funcmain/lib"
)

func Main() int { return 3 }

func generic[T any](v T) T { return v }

func local() int {
	Main := 4
	return Main + 1
}

func main() {
	f := Main
	fmt.Println(Main(), f(), generic(Main)(), local(), lib.Main("q"), lib.Twice())
	defer Main()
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

	cs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "funcmain", "main.cs"))

	for _, want := range []string{
		`public static nint ΔMain()`,
		`var f = ΔMain;`,
		`fmt.Println(ΔMain(), f(), `,
		`lib.ΔMain("q")`,
		`return Main + 1;`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a use of a function named Main: missing %q", want)
		}
	}

	lib := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "funcmain", "lib", "lib.cs"))

	if want := `return ΔMain("a") + ΔMain("b")`; !strings.Contains(lib, want) {
		t.Errorf("a use of a function named Main in its own library package: missing %q in\n%s", want, lib)
	}

	if t.Failed() {
		t.Log(cs)
	}
}
