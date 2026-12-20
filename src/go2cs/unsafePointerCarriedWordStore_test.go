// unsafePointerCarriedWordStore_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards unsafePointerCarriedWordStore: a store of a pointer word through `(*unsafe.Pointer)(unsafe.Pointer(&x))` is
// written into x itself where the managed model has a form for it, and is REFUSED by name everywhere else. Before the
// arm every one of these stores wrote a fresh box nothing read. The behavioral row UnsafePointerCastStore proves the
// written forms run as Go does; this pins the refusals, which an output-compared row cannot carry (Go does not panic).

package main

import (
	"go/build"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func TestUnsafePointerCarriedWordStoreWritesOrRefuses(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/carriedstore\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "unsafe"

type node struct{ n int }

func pointerSame(q *node) *node {
	var p *node
	*(*unsafe.Pointer)(unsafe.Pointer(&p)) = unsafe.Pointer(q)
	return p
}

func mapNil(m map[string]int) map[string]int {
	*(*unsafe.Pointer)(unsafe.Pointer(&m)) = nil
	return m
}

func mapCopy(m, m2 map[string]int) map[string]int {
	*(*unsafe.Pointer)(unsafe.Pointer(&m)) = *(*unsafe.Pointer)(unsafe.Pointer(&m2))
	return m
}

func chanNil(c chan int) chan int {
	*(*unsafe.Pointer)(unsafe.Pointer(&c)) = nil
	return c
}

func refusedMapWord(m map[string]int, w unsafe.Pointer) map[string]int {
	*(*unsafe.Pointer)(unsafe.Pointer(&m)) = w
	return m
}

func refusedChanOtherType(c chan int, d chan string) chan int {
	*(*unsafe.Pointer)(unsafe.Pointer(&c)) = *(*unsafe.Pointer)(unsafe.Pointer(&d))
	return c
}

func refusedScalar(x int64, w unsafe.Pointer) int64 {
	*(*unsafe.Pointer)(unsafe.Pointer(&x)) = w
	return x
}

func refusedString(s string, w unsafe.Pointer) string {
	*(*unsafe.Pointer)(unsafe.Pointer(&s)) = w
	return s
}

func main() {}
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

	converter := NewModuleConverter(options)

	if err := converter.ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "carriedstore", "main.cs"))

	bodyOf := func(name string) string {
		match := regexp.MustCompile(`(?m)^( *)[^\n]*\b` + name + `\([^\n]*\n(?s:.*?)^( *)\}\s*$`).FindString(mainCs)

		if match == "" {
			t.Fatalf("%s: not found in the emission:\n%s", name, mainCs)
		}

		return match
	}

	written := map[string]string{
		"pointerSame": "p = q;",
		"mapNil":      "m = default;",
		"mapCopy":     "m = m2;",
		"chanNil":     "c = default;",
	}

	for name, want := range written {
		body := bodyOf(name)

		if !strings.Contains(body, want) || strings.Contains(body, "throw") || strings.Contains(body, ".Value =") {
			t.Errorf("%s: the store is written into the variable itself (%q):\n%s", name, want, body)
		}
	}

	refused := map[string]string{
		"refusedMapWord":       "into map[string]int has no managed equivalent",
		"refusedChanOtherType": "into chan int has no managed equivalent",
		"refusedScalar":        "into int64 has no managed equivalent",
		"refusedString":        "into string has no managed equivalent",
	}

	for name, want := range refused {
		body := bodyOf(name)

		if !strings.Contains(body, "throw panic(") || !strings.Contains(body, want) || strings.Contains(body, ".Value =") {
			t.Errorf("%s: the store is refused by name (%q), never written into a fresh box:\n%s", name, want, body)
		}
	}
}
