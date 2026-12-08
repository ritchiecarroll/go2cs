// packageVarFuncSlot_test.go - Gbtc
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
	"testing"
)

// x/text's secure/precis (R's scope read at the T28 union): the functional-options idiom declares
// `IgnoreCase Option = ignoreCase` at package level, ignoreCase an unnamed func var. A defined func type and its
// unnamed signature convert implicitly in Go; in C# they are two delegates, so the value takes the nil-safe delegate
// copy. The in-function branch of visitValueSpec applied it (funcValueForSlot); the package-level branches did not,
// so the initializer read `IgnoreCase = ignoreCase` (CS0029). Every package-level branch now converts the same way:
// the static field initializer, the relocated init method, and a var built on its first read.
//
// Control: a func literal converts to the delegate natively and keeps its plain spelling.

func TestAPackageVarOfAFuncTypeConvertsItsFuncValue(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/pvf\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Option func(*options)

type options struct{ n int }

var early = func(o *options) { o.n++ }

// A static field: its value is declared above it.
var Early Option = early

// Relocated into an init method: its value is declared below it.
var IgnoreCase Option = ignoreCase

var ignoreCase = func(o *options) { o.n += 10 }

// Built on its first read: the initializer is large enough for a holder class.
var Big Option = choose([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18})

func choose(steps []int) func(*options) {
	return func(o *options) { o.n += len(steps) }
}

// Control: a literal converts natively.
var Literal Option = func(o *options) { o.n *= 2 }

func main() {
	var o options
	for _, f := range []Option{Early, IgnoreCase, Big, Literal} {
		f(&o)
	}
	fmt.Println(o.n)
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

	mainCS := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "pvf", "main.cs"))

	// Go's regexp has no backreference: the copy's two temp names are captured and compared below.
	copyOf := func(value string) string {
		return `\(` + value + ` is \{\} (fnᴛ\d+) \? new Option\((fnᴛ\d+)\) : null\)`
	}

	for _, arm := range []struct {
		name, pattern string
	}{
		{"the static field initializer converts its func var", `public static Option Early = ` + copyOf("early") + `;`},
		{"the relocated init method converts its func var", `IgnoreCase = ` + copyOf("ignoreCase") + `;`},
		{"a var built on its first read converts its func value", `\(choose\([^;]*\) is \{\} (fnᴛ\d+) \? new Option\((fnᴛ\d+)\) : null\)`},
		{"control: a func literal keeps its plain spelling", `Option Literal = \[GoFunc\("init\.func\d+"\)\] \(ж<options> o\) =>`},
	} {
		match := regexp.MustCompile(arm.pattern).FindStringSubmatch(mainCS)

		if match == nil {
			t.Errorf("%s: no match for %s", arm.name, arm.pattern)
		} else if len(match) == 3 && match[1] != match[2] {
			t.Errorf("%s: the copy tests %s and wraps %s", arm.name, match[1], match[2])
		}
	}
}
