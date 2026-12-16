// namedBooleanLogicalOperand_test.go - Gbtc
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

// A && or || on a named bool casts each operand through bool. A C# cast binds tighter than any
// binary operator, so an operand that is itself a comparison must be parenthesized, or the cast
// takes its left side alone: gonum/mat's `(isUpper && i > j) || (!isUpper && i < j)`, with
// `type TriKind bool`, rendered `(bool)i > j` and failed CS0030 ("Cannot convert type 'nint' to
// 'bool'"). An operand that renders whole in parentheses already, and a plain identifier, keep
// their form.
func TestNamedBoolLogicalOperandsCastTheWholeComparison(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/namedboollogic\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type TriKind bool

func inTriangle(upper TriKind, i, j int) bool {
	if (upper && i > j) || (!upper && i < j) {
		return true
	}
	return false
}

func chain(a, b TriKind, n int) TriKind {
	return a && b && n > 0 || n < -5
}

func main() {
	fmt.Println(inTriangle(true, 2, 1), chain(true, true, 1))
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "namedboollogic", "main.cs"))

	for _, want := range []string{
		"(bool)upper  &&  (bool)(i > j)",
		"(bool)((TriKind)(!(bool)upper))  &&  (bool)(i < j)",
		"(bool)((TriKind)((bool)a  &&  (bool)b))  &&  (bool)(n > 0)",
		"(bool)(n < -5)",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("main.cs lacks %q\n%s", want, mainCs)
		}
	}

	for _, refused := range []string{"(bool)i >", "(bool)i <", "(bool)n >", "(bool)n <"} {
		if strings.Contains(mainCs, refused) {
			t.Errorf("main.cs casts the comparison's left side alone (%q)\n%s", refused, mainCs)
		}
	}
}
