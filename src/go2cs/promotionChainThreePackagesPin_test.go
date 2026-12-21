// promotionChainThreePackagesPin_test.go - Gbtc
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
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// TestPromotionChainThroughThreePackagesPinned pins docs/KnownIssues.md, "A method promoted through hidden fields
// of two other packages cannot be called from a third": lib2's exported `Inner` holds lib2's unexported interface
// `decI`, lib's exported `Chain` holds `Inner` through lib's unexported `chainHolder`, and Go promotes `Decode` to
// `Chain`. lib cannot name decI, so it records no promotion for Chain that names anything it can name, go2cs-gen
// writes Chain no member, and a call or interface conversion in another package does not build.
//
// Each arm holds both before and after the SF1-NOTE1 seat (which stops lib recording decI at all), so the pin is
// the shape that a cure must change: lib gives Chain a record, or a member, through something it can name. A cure
// turns the last arm red and retires the entry.
func TestPromotionChainThroughThreePackagesPinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/chainpin\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "lib2", "lib2.go"), `package lib2

type decI interface{ Decode() string }

type dec2 string

func (d dec2) Decode() string { return "chained " + string(d) }

type Inner struct{ decI }

func NewInner(s string) Inner { return Inner{dec2(s)} }
`)
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

import "example.com/chainpin/lib2"

type Decoder interface{ Decode() string }

type chainHolder struct{ lib2.Inner }

type Chain struct{ chainHolder }

func NewChain(s string) Chain { return Chain{chainHolder{lib2.NewInner(s)}} }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/chainpin/lib"
)

func main() {
	c := lib.NewChain("c")
	var d lib.Decoder = c
	fmt.Println(c.Decode(), d.Decode())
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
		go2csPathExplicit:   true,
		recurseOutputRoot:   filepath.Join(root, "out"),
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

	dir := filepath.Join(options.recurseOutputRoot, "src", "example.com", "chainpin")
	mainCs := readGenerated(t, filepath.Join(dir, "main.cs"))
	mainInfo := readGenerated(t, filepath.Join(dir, "package_info.cs"))
	libInfo := readGenerated(t, filepath.Join(dir, "lib", "package_info.cs"))

	if !strings.Contains(mainCs, "fmt.Println(c.Decode(), d.Decode());") {
		t.Errorf("the call no longer names Chain's own Decode; main.cs:\n%s", mainCs)
	}

	if !regexp.MustCompile(`\[assembly: GoImplement<go\.[\w.]*lib_package\.Chain, go\.[\w.]*lib_package\.Decoder>\]`).
		MatchString(mainInfo) {
		t.Errorf("main no longer records Chain as lib.Decoder; package_info.cs:\n%s", mainInfo)
	}

	// The pin proper: every record lib writes for Chain or chainHolder names lib2's unexported decI, which lib's
	// assembly cannot reach (before SF1-NOTE1), or lib writes none (after it).
	for _, line := range strings.Split(libInfo, "\n") {
		if !strings.Contains(line, "GoImplement<Chain,") && !strings.Contains(line, "GoImplement<chainHolder,") {
			continue
		}

		if !strings.Contains(line, "lib2_package.decI>") {
			t.Errorf("lib records the chain through something other than lib2's decI; a cure? retire the Known "+
				"issue entry. Line: %s", strings.TrimSpace(line))
		}
	}
}
