// clauseConditionLiteralPin_test.go - Gbtc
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

// TestClauseConditionLiteralReadsTheIterationsVariable pins a three-clause loop whose struct variable a func literal
// in the CONDITION reads: the box is declared at the top of the body, one per iteration, and the post and the
// condition run below it, so the literal reads that box (docs/ConversionStrategies-Reference,
// labels-and-loop-variables.md). Until 2026-12-22 the literal took a snapshot, `var tʗ1 = t;`, written ahead of the
// line that declares `t` (CS0841). The int control in the same place keeps its header. The ClauseFuncLiterals
// behavioral row runs both.
func TestClauseConditionLiteralReadsTheIterationsVariable(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/clausecond\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type T struct{ n int }

func ok(f func() int, lim int) bool { return f() < lim }

func structCond() {
	for t := (T{0}); ok(func() int { return t.n }, 30); t.n += 10 {
		fmt.Println(t.n)
	}
}

func intCond() {
	for i := 0; ok(func() int { return i }, 3); i++ {
		fmt.Println(i)
	}
}

func main() {
	structCond()
	intCond()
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "clausecond", "main.cs"))

	body := func(name string) string {
		t.Helper()

		start := strings.Index(mainCs, "internal static void "+name+"()")

		if start < 0 {
			t.Fatalf("%s not emitted:\n%s", name, mainCs)
		}

		end := strings.Index(mainCs[start+1:], "internal static void ")

		if end < 0 {
			return mainCs[start:]
		}

		return mainCs[start : start+1+end]
	}

	structBody := body("structCond")
	at := -1

	for _, want := range []string{
		"for (var tᴛ1 = (new T(0)); ; againᴛ1 = true) {",
		"ref var t = ref heap<T>(out var Ꮡt);",
		"if (againᴛ1) {",
		"t.n += 10;",
		"if (!(ok([GoFunc(\"structCond.func1\")] () => Ꮡt.Value.n, 30))) break;",
		"tᴛ1 = t;",
	} {
		next := strings.Index(structBody, want)

		if next <= at {
			t.Fatalf("structCond: %q is missing or out of order (at %d, after %d):\n%s", want, next, at, structBody)
		}

		at = next
	}

	if strings.Contains(structBody, "tʗ1") {
		t.Errorf("structCond: the literal reads a snapshot of the variable:\n%s", structBody)
	}

	// CONTROL: the int variable in the same place takes no snapshot ahead of a declaration.
	intBody := body("intCond")

	if want := "for (nint i = 0; ok([GoFunc(\"intCond.func1\")] () => i, 3); i++) {"; !strings.Contains(intBody, want) {
		t.Errorf("intCond: want %q in\n%s", want, intBody)
	}

	if snapshot := strings.Index(intBody, "var iʗ1 = i;"); snapshot >= 0 {
		if declaration := strings.Index(intBody, "heap<nint>(out var Ꮡi)"); declaration < 0 || snapshot < declaration {
			t.Fatalf("intCond: a snapshot ahead of the declaration, the control no longer holds:\n%s", intBody)
		}
	}
}
