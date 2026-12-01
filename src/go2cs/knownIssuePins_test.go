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

// Known issue "Two packages' same-named types converted to one interface do not build": the value adapter for a type
// is named from its package name and type name, so a/util.Kind and b/util.Kind converted to one interface of the
// converting package both mint util_KindᴠShower, and the build reports CS0102.
func TestKnownIssueSameNamedValueAdapterCollisionPinned(t *testing.T) {
	dir := convertKnownIssueFixture(t, "example.com/kiadapter", map[string]string{
		"a/util/util.go": `package util

import "fmt"

type Kind uint8

func (k Kind) Show() string { return fmt.Sprintf("a:%d", uint8(k)) }
`,
		"b/util/util.go": `package util

import "fmt"

type Kind uint16

func (k Kind) Show() string { return fmt.Sprintf("b:%d", uint16(k)) }
`,
		"shower.go": "package main\n\ntype Shower interface{ Show() string }\n",
		"first.go":  "package main\n\nimport \"example.com/kiadapter/a/util\"\n\nfunc first() Shower { return util.Kind(1) }\n",
		"second.go": "package main\n\nimport \"example.com/kiadapter/b/util\"\n\nfunc second() Shower { return util.Kind(2) }\n",
		"main.go":   "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(first().Show(), second().Show()) }\n",
	})

	firstCs := readGenerated(t, filepath.Join(dir, "first.cs"))
	secondCs := readGenerated(t, filepath.Join(dir, "second.cs"))
	packageInfo := readGenerated(t, filepath.Join(dir, "package_info.cs"))

	for file, text := range map[string]string{"first.cs": firstCs, "second.cs": secondCs} {
		if !strings.Contains(text, "new util_KindᴠShower(") {
			t.Errorf("expected the shared adapter name util_KindᴠShower in %s (if the names now differ, retire this pin and its Known issue):\n%s", file, text)
		}
	}

	for _, want := range []string{
		"[assembly: GoImplement<go.example.com.kiadapter.a.util_package.Kind, Shower>]",
		"[assembly: GoImplement<go.example.com.kiadapter.b.util_package.Kind, Shower>]",
	} {
		if !strings.Contains(packageInfo, want) {
			t.Errorf("expected %q in package_info.cs:\n%s", want, packageInfo)
		}
	}
}
