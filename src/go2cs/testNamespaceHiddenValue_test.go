// testNamespaceHiddenValue_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// An in-package test file emits into a class of its own and reads the production package's names through
// `using static`, which C# consults only after the members of the enclosing namespace. Where the test host's
// reference closure puts a child namespace of the same name in view, that namespace wins: runtime's
// export_test.go reads its package var `debug` beside the go.debug namespace debug/elf brings in through
// go/importer, and `debug.clobberfree` was CS0234. Such a value is named through the production class; one no
// namespace hides stays bare.
const nsHiddenProduction = `package main

import "fmt"

var example struct{ N int }

func init() { example.N = 7 }

var plain = 3

func main() { fmt.Println(example.N, plain) }
`

const nsHiddenTest = `package main

import (
	"testing"

	"example/nshide/lib"
)

var exampleN = &example.N

func TestHidden(t *testing.T) {
	if example.N+plain != lib.Seven()+3 || *exampleN != example.N {
		t.Fatal("mismatch")
	}
}
`

func TestTestClassQualifiesAProductionValueAChildNamespaceHides(t *testing.T) {
	isolateConverterPathGlobals(t)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":           "module example/nshide\n\ngo 1.23\n",
		"lib/lib.go":       "package lib\n\nfunc Seven() int { return 7 }\n",
		"app/main.go":      nsHiddenProduction,
		"app/main_test.go": nsHiddenTest,
	})

	inputPath := filepath.Join(dir, "app")

	loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: inputPath, Tests: true}, ".")
	if err != nil {
		t.Fatal(err)
	}

	production := findProductionPackage(loaded, inputPath)
	internal, external := findTestVariants(loaded, production)

	if production == nil || internal == nil || external != nil {
		t.Fatal("the fixture must load a program and its internal test variant alone")
	}

	outputPath := t.TempDir()

	resetPackageState(&packages.Package{})
	packageNamespace = "go"

	options := Options{
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
		convertTests:        true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		testPackagePath:     production.PkgPath,
		testPackageName:     production.Name,
	}

	if _, err = convertTestVariants(selectTestProjectModel(internal, external), production, internal, external, selectCompileExcludedTestFiles(internal, external),
		inputPath, outputPath, "go", supportedTestCapabilitySet(), options); err != nil {
		t.Fatalf("convertTestVariants: %v", err)
	}

	test := strings.ReplaceAll(readGenerated(t, filepath.Join(outputPath, "main_test.cs")), "\r\n", "\n")

	// PRECONDITION: the closure's go.example namespace is in view of this package, so the model that renames a
	// colliding alias knows of it.
	if !packageChildNamespaces["go.example"] {
		t.Fatalf("PRECONDITION: go.example is not a child namespace in view; the fixture no longer reproduces the collision")
	}

	requireEmitted(t, "main_test.cs", test, []string{"main_package.example.N", " plain ", "Ꮡexample.of("}, []string{"(example.N", "main_package.plain", "Ꮡmain_package"})
}
