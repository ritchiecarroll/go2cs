// invalidTypeGate_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the invalid-type gate (invalidTypeGate.go): a conversion that writes go/types' `invalid type` placeholder
// into its C# must fail by name, not exit 0.
//
// The shape is a real one: a go.mod `replace` whose target directory is absent. go/packages loads the package with
// a "could not import" error, the converter converts best-effort, and every declaration spelled with the missing
// package's types was written as `invalid type` (`partial struct Meter /*invalid type*/;`, `public invalid type
// Meter;`, `global using Alias = go.invalid type;`) while the run exited 0.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// convertInvalidTypeFixture converts one module, main.go given, into <root>/out and returns the emitted main.cs.
func convertInvalidTypeFixture(t *testing.T, goMod, mainGo string) string {
	t.Helper()

	return convertInvalidTypeModule(t, goMod, mainGo, nil)
}

// convertInvalidTypeModule is convertInvalidTypeFixture with more files in the module, keyed by their path relative
// to its root; only the root package is converted.
func convertInvalidTypeModule(t *testing.T, goMod, mainGo string, files map[string]string) string {
	t.Helper()

	root := t.TempDir()
	pkgDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(pkgDir, "go.mod"), goMod)
	writeModuleFile(t, filepath.Join(pkgDir, "main.go"), mainGo)

	for name, text := range files {
		writeModuleFile(t, filepath.Join(pkgDir, filepath.FromSlash(name)), text)
	}

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "runtime"),
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	outDir := filepath.Join(root, "out")

	if err := processConversion(pkgDir, true, outDir, options); err != nil {
		t.Fatalf("conversion failed before the gate: %v", err)
	}

	return readGenerated(t, filepath.Join(outDir, "main.cs"))
}

// TestInvalidTypeRefusedByName converts a package whose go.mod replace names an absent directory and requires the
// gate to fail naming the package, each declaration whose type did not resolve, and the import that did not load.
func TestInvalidTypeRefusedByName(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: loads the fixture package via go/packages")
	}

	invalidTypeError()
	t.Cleanup(func() { invalidTypeError() })

	mainCs := convertInvalidTypeFixture(t, "module example.com/app\n\ngo 1.24\n\nrequire example.com/metrics v0.0.0\n\nreplace example.com/metrics => ../metrics\n", `package main

import (
	"fmt"

	"example.com/metrics"
)

type Meter metrics.Meter

type Alias = metrics.Meter

type Holder struct {
	Field metrics.Meter
	List  []metrics.Meter
}

var global metrics.Meter

func take(m metrics.Meter) metrics.Meter { return m }

func main() {
	var local metrics.Meter
	fmt.Println(Meter{}, Holder{}, global, take(local))
}
`)

	// The fixture must still write the placeholder, or the gate below has nothing to refuse and passes vacuously.
	if !strings.Contains(mainCs, "invalid type") {
		t.Fatalf("fixture no longer emits the invalid type placeholder; choose another shape:\n%s", mainCs)
	}

	err := invalidTypeError()

	if err == nil {
		t.Fatalf("a conversion that wrote `invalid type` into its C# passed the gate:\n%s", mainCs)
	}

	for _, want := range []string{
		"example.com/app",
		"type Meter",
		"alias Alias",
		"field Field",
		"field List",
		"var global",
		"func take",
		"parameter m",
		"local local",
		"could not import example.com/metrics",
		"the placeholder is written into: main.cs",
		"a go.mod replace directive's target must exist",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not name %q:\n%v", want, err)
		}
	}

	// The record is drained by the read: a second run of the gate over nothing new is quiet.
	if err := invalidTypeError(); err != nil {
		t.Errorf("the gate did not drain its record:\n%v", err)
	}
}

// invalidTypeMissingModule is a go.mod whose replace names an absent directory, so example.com/dep never loads.
const invalidTypeMissingModule = "module example.com/app\n\ngo 1.24\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ../dep\n"

// TestInvalidTypeRenderedButNotWrittenSaysSo: a func literal whose result type is from the import that did not load
// renders the placeholder while its signature is spelled, but the text that reaches main.cs does not carry it. The
// package is still refused -- its emission names a package that did not load, so it cannot compile -- and the
// refusal must not claim the placeholder was written.
func TestInvalidTypeRenderedButNotWrittenSaysSo(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: loads the fixture package via go/packages")
	}

	invalidTypeError()
	t.Cleanup(func() { invalidTypeError() })

	mainCs := convertInvalidTypeFixture(t, invalidTypeMissingModule, `package main

import (
	"fmt"

	"example.com/dep"
)

func main() {
	f := func(i int) dep.Val { return dep.Make(i) }
	fmt.Println(f)
}
`)

	if strings.Contains(mainCs, "invalid type") {
		t.Fatalf("the fixture now writes the placeholder; this arm needs a render that does not reach the file:\n%s", mainCs)
	}

	err := invalidTypeError()

	if err == nil {
		t.Fatalf("a package whose emission names an import that did not load passed the gate:\n%s", mainCs)
	}

	for _, want := range []string{"example.com/app", "rendered but not written", "could not import example.com/dep"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not say %q:\n%v", want, err)
		}
	}

	for _, wrong := range []string{"is written into", "into the emitted C#"} {
		if strings.Contains(err.Error(), wrong) {
			t.Errorf("the refusal claims %q for a placeholder no file carries:\n%v", wrong, err)
		}
	}
}

// TestInvalidTypeNamesTheImportThatDidNotLoad: the converted package loads without errors of its own, but a
// package it imports did not (its own import is absent), so its variable's type is invalid here. The refusal names
// that imported package and its load error rather than reading as a converter fault.
func TestInvalidTypeNamesTheImportThatDidNotLoad(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: loads the fixture package via go/packages")
	}

	invalidTypeError()
	t.Cleanup(func() { invalidTypeError() })

	mainCs := convertInvalidTypeModule(t, invalidTypeMissingModule, `package main

import (
	"fmt"

	"example.com/app/inner"
)

var held = inner.Value

func main() {
	fmt.Println(held)
}
`, map[string]string{"inner/inner.go": `package inner

import "example.com/dep"

var Value dep.T
`})

	if !strings.Contains(mainCs, "invalid type") {
		t.Fatalf("fixture no longer emits the invalid type placeholder; choose another shape:\n%s", mainCs)
	}

	err := invalidTypeError()

	if err == nil {
		t.Fatalf("a conversion that wrote `invalid type` into its C# passed the gate:\n%s", mainCs)
	}

	for _, want := range []string{"var held", "example.com/app/inner", "could not import example.com/dep"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not name %q:\n%v", want, err)
		}
	}

	if strings.Contains(err.Error(), "report it with the package") {
		t.Errorf("the refusal reads as a converter fault when an import's load error is the cause:\n%v", err)
	}
}

// TestInvalidTypeAdviceFollowsTheCause: an undefined type name is a typo, not an import that did not resolve, so the
// refusal names the load error and gives no import advice.
func TestInvalidTypeAdviceFollowsTheCause(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: loads the fixture package via go/packages")
	}

	invalidTypeError()
	t.Cleanup(func() { invalidTypeError() })

	mainCs := convertInvalidTypeFixture(t, "module example.com/app\n\ngo 1.24\n", `package main

import "fmt"

type H struct{ F Undefined }

func main() {
	fmt.Println(H{})
}
`)

	if !strings.Contains(mainCs, "invalid type") {
		t.Fatalf("fixture no longer emits the invalid type placeholder; choose another shape:\n%s", mainCs)
	}

	err := invalidTypeError()

	if err == nil {
		t.Fatalf("a conversion that wrote `invalid type` into its C# passed the gate:\n%s", mainCs)
	}

	if !strings.Contains(err.Error(), "undefined: Undefined") {
		t.Errorf("the refusal does not name the undefined type:\n%v", err)
	}

	if strings.Contains(err.Error(), "replace directive") || strings.Contains(err.Error(), "import resolvable") {
		t.Errorf("the refusal gives import advice for an undefined name:\n%v", err)
	}
}

// TestInvalidTypeGateQuietOnCleanPackage is the negative control: a package that type-checks writes no placeholder,
// so the gate stays quiet.
func TestInvalidTypeGateQuietOnCleanPackage(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: loads the fixture package via go/packages")
	}

	invalidTypeError()
	t.Cleanup(func() { invalidTypeError() })

	mainCs := convertInvalidTypeFixture(t, "module example.com/app\n\ngo 1.24\n", `package main

import "fmt"

type Meter struct{ N int }

func main() {
	fmt.Println(Meter{N: 1})
}
`)

	if strings.Contains(mainCs, "invalid type") {
		t.Fatalf("a clean package wrote the invalid type placeholder:\n%s", mainCs)
	}

	if err := invalidTypeError(); err != nil {
		t.Errorf("the gate fired on a package that type-checks:\n%v", err)
	}
}
