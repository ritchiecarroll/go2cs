// initChainKnownLimits_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Pins the emitted shapes behind two limits of docs/KnownIssues.md, "Package initialization outside the standard
// library: the limits", so a change to either shape fails here and the entry is read again:
//
//   - A package variable whose initializer waits for a goroutine that reads the package: since the m17 seat the
//     initializer relocates into ᴛᴛinit, out of the class's type initializer, so a program no longer hangs; a library
//     or test host still runs ᴛᴛinit inside its module initializer, which the next arm pins.
//   - Without a converted Go program, packages initialize in .NET's order: a library runs its ᴛᴛinit from its own
//     module initializer (builtin.initLibrary), which runs when .NET loads it.
//
// The third limit, the older-dependency fallback, is pinned by GenTests InitImportsGeneratorTests; the fourth, a test
// file's relocated initializers running after the package's init functions, by TestPackageInitIsIdenticalFromEitherMode.

package main

import (
	"go/build"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func TestInitChainKnownLimitShapes(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	libDir := filepath.Join(appDir, "lib")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module go2cs/initlimits\n\ngo 1.23\n")

	writeModuleFile(t, filepath.Join(libDir, "lib.go"), `package lib

// Name is set by init.
var Name string

func init() { Name = "lib" }
`)

	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"go2cs/initlimits/lib"
)

var limit = 3

var ready = start()

func start() bool {
	answer := make(chan bool)
	go func() { answer <- limit > 0 }()
	return <-answer
}

func main() {
	fmt.Println(ready, lib.Name)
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

	libOut := filepath.Join(root, "out", "lib")

	if err := processConversion(libDir, true, libOut, options); err != nil {
		t.Fatalf("conversion of the library failed: %v", err)
	}

	appOut := filepath.Join(root, "out", "app")

	if err := processConversion(appDir, true, appOut, options); err != nil {
		t.Fatalf("conversion of the program failed: %v", err)
	}

	// The waiting initializer: relocated into an initᴛ method, so it runs from ᴛᴛinit after the type initializer.
	mainCs := readGenerated(t, filepath.Join(appOut, "main.cs"))

	if !regexp.MustCompile(`(?m)^\s*internal static bool ready;`).MatchString(mainCs) ||
		!strings.Contains(mainCs, "internal static void initᴛready() { ready = start(); }") {
		t.Errorf("the initializer that waits for a goroutine is not relocated, so it runs inside the type initializer and hangs:\n%s", mainCs)
	}

	// The library: its own module initializer runs its ᴛᴛinit unless a program registered.
	libInfo := readGenerated(t, filepath.Join(libOut, "package_info.cs"))

	if !strings.Contains(libInfo, "[GoInit] internal static void initᴛᴛpackage() => builtin.initLibrary(ᴛᴛinit);") {
		t.Errorf("the library no longer initializes from its own module initializer; read the second limit again:\n%s", libInfo)
	}

	// The program registers instead, for its entry point (builtin.initProgram).
	appInfo := readGenerated(t, filepath.Join(appOut, "package_info.cs"))

	if !strings.Contains(appInfo, "[GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);") {
		t.Errorf("the program no longer registers its initialization:\n%s", appInfo)
	}
}
