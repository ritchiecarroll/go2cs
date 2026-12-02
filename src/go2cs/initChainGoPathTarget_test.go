// initChainGoPathTarget_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the spelling of the packages a program's ᴛᴛinit initializes first ([GoInitImports] in
// package_init.cs). A package whose import path begins `go/` lives in namespace `go.go`, and
// globalQualifyForcingTarget can tell that only from the import closure's namespaces, which are
// recorded after the init chain is collected. Rooted at collection, the target read
// `global::go.xpkgvar_package` where the class is `go.go.xpkgvar_package`, and
// tests/Behavioral/CrossPackageExportedVarAddress failed to compile (CS0234).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInitChainTargetOfAGoPathPackageKeepsItsRoot(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	libDir := filepath.Join(appDir, "xlib")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"),
		"module go2cs/initchainapp\n\ngo 1.23\n\nrequire go/xinitlib v0.0.0\n\nreplace go/xinitlib => ./xlib\n")
	writeModuleFile(t, filepath.Join(libDir, "go.mod"), "module go/xinitlib\n\ngo 1.23\n")

	// The library initializes something at run time, so the program lists it.
	writeModuleFile(t, filepath.Join(libDir, "lib.go"), `package xinitlib

import "fmt"

var Greeting = fmt.Sprint("hello")
`)

	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	lib "go/xinitlib"
)

func main() {
	fmt.Println(lib.Greeting)
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "runtime"),
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	outDir := filepath.Join(root, "out")

	if err := processConversion(appDir, true, outDir, options); err != nil {
		t.Fatalf("conversion of the go/-path fixture failed: %v", err)
	}

	initCs := readGenerated(t, filepath.Join(outDir, "package_init.cs"))

	if !strings.Contains(initCs, "[GoInitImports(typeof(global::go.go.xinitlib_package))]") {
		t.Errorf("the go/-path library is not listed by its class go.go.xinitlib_package:\n%s", initCs)
	}

	if strings.Contains(initCs, "global::go.xinitlib_package") {
		t.Errorf("the go/-path library lost its namespace root:\n%s", initCs)
	}
}
