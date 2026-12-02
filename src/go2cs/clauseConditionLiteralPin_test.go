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

// TestClauseConditionLiteralStructSnapshotPin pins a KNOWN ISSUE (docs/KnownIssues.md, "A loop condition that
// reads a struct loop variable inside a function literal does not compile"): a three-clause loop whose struct
// variable a func literal in the CONDITION reads keeps the box hoisted over the loop (labels-and-loop-variables.md,
// the clause-literal fallback), and the literal's snapshot `var tʗ1 = t;` is written ahead of the line that
// declares `t`, so the C# does not compile. The int control in the same place is right.
//
// The struct arm asserts the WRONG order on purpose. When a fix lands it fails here: flip the arm to the
// right order, add a behavioral row for the shape, and retire the Known-issues entry.
func TestClauseConditionLiteralStructSnapshotPin(t *testing.T) {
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

	// KNOWN ISSUE, pinned: the snapshot comes before the box declaration.
	structBody := body("structCond")
	snapshot := strings.Index(structBody, "var tʗ1 = t;")
	declaration := strings.Index(structBody, "ref var t = ref heap<T>(out var Ꮡt);")

	if snapshot < 0 || declaration < 0 {
		t.Fatalf("structCond: the pinned shape moved (snapshot at %d, box declaration at %d); if this is the fix, "+
			"flip this arm and retire the Known-issues entry:\n%s", snapshot, declaration, structBody)
	}

	if snapshot > declaration {
		t.Fatalf("structCond: the snapshot now follows the box declaration; if this is the fix, flip this arm "+
			"and retire the Known-issues entry:\n%s", structBody)
	}

	// CONTROL: the int variable in the same place takes no snapshot ahead of a declaration.
	intBody := body("intCond")

	if snapshot := strings.Index(intBody, "var iʗ1 = i;"); snapshot >= 0 {
		if declaration := strings.Index(intBody, "heap<nint>(out var Ꮡi)"); declaration < 0 || snapshot < declaration {
			t.Fatalf("intCond: a snapshot ahead of the declaration, the control no longer holds:\n%s", intBody)
		}
	}
}
