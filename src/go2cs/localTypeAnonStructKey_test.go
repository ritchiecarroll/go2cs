// localTypeAnonStructKey_test.go - Gbtc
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

// Go spells a function-local type by its package and its name, so an anonymous struct that embeds one reads the same in
// every function that declares a local type of that name. The lift was keyed by that text (liftSignature), and the second
// UnmarshalJSON method decoded through the first one's fields: a wrong value and no error. Each such struct holds its own
// function's type; one local type used twice in one function keeps one lift, and a struct over package types only is
// shared by two functions as before.
func TestAnonymousStructOverALocalTypeIsItsFunctionsOwn(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/localkey\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type a struct{}

type b struct{}

func (a) decode() string {
	type tmp struct{ A int }
	var s struct {
		tmp
		ID int
	}
	return fmt.Sprintf("%+v", s)
}

func (b) decode() string {
	type tmp struct{ B int }
	var s struct {
		tmp
		ID int
	}
	return fmt.Sprintf("%+v", s)
}

func (a) encode() string {
	type alias struct{ A int }
	return fmt.Sprint(&struct {
		*alias
		Kind string
	}{&alias{1}, "a"})
}

func (b) encode() string {
	type alias struct{ B int }
	return fmt.Sprint(&struct {
		*alias
		Kind string
	}{&alias{2}, "b"})
}

func twice() bool {
	type item struct{ N int }
	var x struct {
		item
		Tag string
	}
	y := struct {
		item
		Tag string
	}{item{2}, "y"}
	x = y
	return x == y
}

func (a) plain() any {
	var p struct{ X, Y int }
	return p
}

func (b) plain() any {
	var p struct{ X, Y int }
	return p
}

func main() {
	fmt.Println(a{}.decode(), b{}.decode(), a{}.encode(), b{}.encode(), twice(), a{}.plain() == b{}.plain())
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

	outDir := filepath.Join(options.go2csPath, "src", "example.com", "localkey")
	mainCs := readGenerated(t, filepath.Join(outDir, "main.cs"))
	packageInfo := readGenerated(t, filepath.Join(outDir, "package_info.cs"))

	// The declaration of every lifted struct that embeds a local type, and the local type it holds.
	holds := map[string]string{}

	for _, match := range regexp.MustCompile(`partial struct (\S+) /\*dyn\*/ \{\s*/\*embed\*/ internal (?:ж<)?([^ >]+)>? `).FindAllStringSubmatch(strings.ReplaceAll(mainCs, "\r\n", "\n"), -1) {
		holds[match[1]] = match[2]
	}

	want := map[string]string{
		"decode_s": "decode_tmp", "decode_sᴛ1": "decode_tmpᴛ1",
		"encode_type": "encode_alias", "encode_typeᴛ1": "encode_aliasᴛ1",
		"twice_x": "twice_item",
	}

	for lift, local := range want {
		if holds[lift] != local {
			t.Errorf("%s holds %q, want %q", lift, holds[lift], local)
		}
	}

	if len(holds) != len(want) {
		t.Errorf("%d structs over a local type, want %d: %v", len(holds), len(want), holds)
	}

	if count := strings.Count(mainCs, "partial struct plain_p"); count != 1 {
		t.Errorf("a struct over package types is lifted %d times, want once in:\n%s", count, mainCs)
	}

	// The positions that tell the keys apart are the converter's own: a published record holds Go's text alone.
	if strings.Contains(packageInfo, "006c6f63616c") {
		t.Errorf("a published signature carries the local-type mark in:\n%s", packageInfo)
	}

	if t.Failed() {
		t.Logf("main.cs:\n%s", mainCs)
	}
}
