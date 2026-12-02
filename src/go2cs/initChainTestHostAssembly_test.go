// initChainTestHostAssembly_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Pins the fact the converted-test host of a package main rests on to initialize the program: the host is its own
// assembly, which references the program's project and compiles none of the program's sources. builtin.initProgram
// runs the program's initialization at once only from an assembly that is not the process's entry assembly; if the
// host compiled the program's sources in, the registration would be the entry assembly's again, nothing would run it,
// and main's init functions would never run (P3 MUST-FIX 1, 2026-12-01; P3's re-read asked for this pin). GolibTests
// InitProgramTests guards golib's branch; src/tests/PackageTests/MainInitTestHost runs the whole host by hand.

package main

import (
	"go/build"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func TestTestHostOfAPackageMainReferencesTheProgramAssembly(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "initmainhost")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module initmainhost\n\ngo 1.23\n")

	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

var mode string

func init() { mode = "ready" }

func main() { fmt.Println(mode) }
`)

	writeModuleFile(t, filepath.Join(appDir, "main_test.go"), `package main

import "testing"

func init() { mode += "+test" }

func TestMode(t *testing.T) {
	if mode != "ready+test" {
		t.Fatal(mode)
	}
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
		convertTests:        true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	outDir := filepath.Join(root, "out")

	if err := processConversion(appDir, true, outDir, options); err != nil {
		t.Fatalf("-tests conversion of the package main failed: %v", err)
	}

	// The program registers its initialization; initProgram decides at run time whether to run it at once.
	info := readGenerated(t, filepath.Join(outDir, "package_info.cs"))

	if !strings.Contains(info, "[GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);") {
		t.Fatalf("the program no longer registers its initialization:\n%s", info)
	}

	// The host references the program's project and compiles only the converted test sources.
	host := readGenerated(t, filepath.Join(outDir, "initmainhost.tests.csproj"))

	if !strings.Contains(host, `<ProjectReference Include="initmainhost.csproj" />`) {
		t.Errorf("the test host no longer references the program's project, so it may be the program's assembly:\n%s", host)
	}

	for _, compiled := range regexp.MustCompile(`<Compile Include="([^"]+)"`).FindAllStringSubmatch(host, -1) {
		if compiled[1] == "main.cs" || compiled[1] == "package_info.cs" || compiled[1] == "package_init.cs" {
			t.Errorf("the test host compiles the program's source %s, so the program's registration is the entry assembly's:\n%s", compiled[1], host)
		}
	}
}
