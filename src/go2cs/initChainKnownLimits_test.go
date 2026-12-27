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
//     or test host still runs ᴛᴛinit inside its module initializer, which the next arm pins. One
//     started through an interface method relocates too, pinned here beside the standard-library calls that must not
//     (strings.Map, slices.SortFunc) and one that must (context.AfterFunc). goroutineStartOperations_test.go has the rest.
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

import (
	"context"
	"slices"
	"strings"
)

// Name is set by init.
var Name string

func init() { Name = "lib" }

var limit = 3

type starter interface{ start() bool }

type chanStarter struct{}

func (chanStarter) start() bool {
	answer := make(chan bool)
	go func() { answer <- limit > 0 }()
	return <-answer
}

// Mapped and Sorted hand a function to a standard-library function that runs it on the caller's goroutine.
var Mapped = strings.Map(func(r rune) rune { return r + rune(limit) }, "HAL")

var Sorted = sorted()

func sorted() []int {
	values := []int{limit, 1, 2}
	slices.SortFunc(values, func(a, b int) int { return a - b })
	return values
}

var viaIface starter = chanStarter{}

// Indirect starts its goroutine through an interface method. It stands below the two that stay: an initializer that can
// be seen running relocates with the one before it.
var Indirect = viaIface.start()

// Stopped hands a function to context.AfterFunc, which runs it on a goroutine of its own.
var Stopped = afterStop()

func afterStop() bool {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan bool)
	context.AfterFunc(ctx, func() { done <- limit > 0 })
	cancel()
	return <-done
}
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

	// The library's initializers (m17 review). A function handed to strings.Map or slices.SortFunc runs on the caller's
	// goroutine and stays; a goroutine started through an interface method, and a function handed to context.AfterFunc,
	// are starts and relocate.
	libCs := readGenerated(t, filepath.Join(libOut, "lib.cs"))
	for _, stays := range []string{
		"new StaticBox<@string>(strings.Map(",
		"new StaticBox<slice<nint>>(sorted());",
	} {
		if !strings.Contains(libCs, stays) {
			t.Errorf("an initializer that must stay a field initializer (%s) moved; read goroutineStartingStdFuncs again:\n%s", stays, libCs)
		}
	}

	if !strings.Contains(libCs, "new StaticBox<bool>(default(bool));") ||
		!strings.Contains(libCs, "internal static void initᴛStopped() { Stopped = afterStop(); }") {
		t.Errorf("the initializer that hands a function to context.AfterFunc is not relocated:\n%s", libCs)
	}

	if !strings.Contains(libCs, "internal static void initᴛIndirect() { Indirect = viaIface.start(); }") {
		t.Errorf("the initializer that starts a goroutine through an interface method is not relocated:\n%s", libCs)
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
