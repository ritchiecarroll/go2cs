// unitedInterfaceLifts_test.go - Gbtc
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

// convertLiftProgram converts one program and returns its main.cs.
func convertLiftProgram(t *testing.T, name, program string) string {
	t.Helper()
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/"+name+"\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), program)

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

	outDir := filepath.Join(options.go2csPath, "src", "example.com", name)

	return strings.ReplaceAll(readGenerated(t, filepath.Join(outDir, "main.cs")), "\r\n", "\n")
}

// `interface{ mover }` and `interface{ M(any) }` are one type in Go, and each had a lift, since the first has mover as its C#
// base: a slice of one was not a slice of the other. The package declares one lift with the bases of all its spellings. A
// spelling that embeds a function's own interface keeps its lift, beside the one of the spelling without the embed, and an
// interface spelled one way is as it was.
func TestAnInterfaceSpelledWithDifferentEmbedsHasOneLift(t *testing.T) {
	mainCs := convertLiftProgram(t, "united", `package main

import (
	"fmt"
	"io"
)

type mover interface{ M(any) }

type leg struct{}

func (leg) M(any) {}

func take(ms []interface{ M(any) }) []interface{ mover } { return ms }

func readers(a []interface{ io.Reader }) []interface{ Read(p []byte) (int, error) } { return a }

func once() any { return []interface{ fmt.Stringer }{} }

func local() (any, any) {
	type near interface{ N() }
	return []interface{ near }{}, []interface{ N() }{}
}

func main() {
	fmt.Println(len(take([]interface{ mover }{leg{}})), len(readers(nil)), once())
	fmt.Println(local())
}
`)

	bases := map[string]string{}

	for _, match := range regexp.MustCompile(`partial interface (\S+) /\*dyn\*/ (?::([^{]*))?\{([^}]*)\}`).FindAllStringSubmatch(mainCs, -1) {
		bases[match[1]] = strings.Join(strings.Fields(match[2]), " ") + " |" + strings.Join(strings.Fields(match[3]), " ")
	}

	want := map[string]string{
		"take_R0":      "mover |",
		"readers_R0":   "io.Reader |new (nint, error) Read(slice<byte> p);",
		"once_type":    "fmt.Stringer |",
		"local_type":   "local_near |",
		"local_near":   " |void N();",
		"local_typeᴛ1": " |void N();",
	}

	for name, text := range want {
		if bases[name] != text {
			t.Errorf("%s is %q, want %q", name, bases[name], text)
		}
	}

	if len(bases) != len(want) {
		t.Errorf("%d lifted interfaces, want %d: %v", len(bases), len(want), bases)
	}

	if t.Failed() {
		t.Logf("main.cs:\n%s", mainCs)
	}
}

// Two aliases of one name, each declared in its own block, write one text for two types. The second struct took the lift of
// the first and the value was read as the wrong type.
func TestAnAnonymousStructOverALocalAliasIsKeyedByTheAliasesDeclaration(t *testing.T) {
	mainCs := convertLiftProgram(t, "aliaskey", `package main

import "fmt"

func main() {
	var values []any
	{
		type C = int32
		values = append(values, struct{ C }{-1})
	}
	{
		type C = uint32
		values = append(values, struct{ C }{4000000000})
	}
	{
		type A = int8
		type B = int8
		values = append(values, struct{ F A }{1}, struct{ F B }{1}, struct{ F int8 }{1})
	}
	fmt.Println(values...)
}
`)

	if count := strings.Count(mainCs, " C;"); count != 2 {
		t.Errorf("%d structs over an alias C, want 2 in:\n%s", count, mainCs)
	}

	if count := strings.Count(mainCs, " F;"); count != 1 {
		t.Errorf("%d structs for one type written with two aliases and without, want 1 in:\n%s", count, mainCs)
	}
}
