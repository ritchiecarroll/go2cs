// knownIssuePins_test.go - Gbtc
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

// Each test here pins the emission of a shape docs/KnownIssues.md discloses: it asserts the form converted today, so a
// cure turns it red, and the cure then retires the test and the entry together.

func convertKnownIssueFixture(t *testing.T, module string, files map[string]string) string {
	t.Helper()
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module "+module+"\n\ngo 1.23\n")

	for name, content := range files {
		writeModuleFile(t, filepath.Join(appDir, filepath.FromSlash(name)), content)
	}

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

	return filepath.Join(options.go2csPath, "src", filepath.FromSlash(module))
}

// Known issue "A float32 constant written with a shift can round differently from Go": literal float32 constant
// arithmetic folds to Go's float32 only when its operators are + - * /, so an operand written as a shift leaves the
// expression to C#'s float32 arithmetic, which rounds at each step. Go prints 0.24 and 1.0000001; the converted
// program prints 0.24000001 and 1.
func TestKnownIssueShiftInFloat32LiteralArithmeticPinned(t *testing.T) {
	dir := convertKnownIssueFixture(t, "example.com/kishift", map[string]string{"main.go": `package main

import "fmt"

func main() {
	var s1 float32 = 0.1 * (1 << 3) * 0.3
	s2 := float32(1 + 1.0/(1<<24) + 1.0/(1<<60))
	var n1 float32 = 0.1 * 8 * 0.3
	fmt.Println(s1, s2, n1)
}
`})

	mainCs := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, want := range []string{
		"float32 s1 = 0.1F * (1 << 3) * 0.3F;",
		"var s2 = (float32)(1F + 1.0F / (1 << 24) + 1.0F / (1152921504606846976F));",
		// Control: the same arithmetic without a shift folds to Go's value.
		"float32 n1 = /* 0.1 * 8 * 0.3 */ 0.24F;",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("expected %q in the emission (if the shift now folds, retire this pin and its Known issue):\n%s", want, mainCs)
		}
	}
}

