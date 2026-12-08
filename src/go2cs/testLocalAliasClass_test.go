// testLocalAliasClass_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards a function-local ALIAS inside a Test func whose target is another function-local named type
// (spf13/cast's TestAlias, COORD 2026-12-08 seat 3): both local types lift into the internal test class, so the
// alias's `global using` RHS must name that class. It named the production `<pkg>_package` (CS0426, the type
// name does not exist in that type). An alias to a production type is the control: it keeps the production class.

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestATestLocalAliasNamesTheTestClass(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: loads and converts a test-variant fixture")
	}

	// The production package name the -tests pipeline sets before a variant conversion; without it the
	// production class reads `_package`.
	previousName := packageName
	t.Cleanup(func() { packageName = previousName })
	packageName = "lat"

	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module example/lat\n\ngo 1.23\n",
		"lib.go": "package lat\n\ntype Prod int\n",
		"lib_test.go": "package lat\n\nimport \"testing\"\n\n" +
			"type T2 int\n\ntype A2 = T2\n\ntype M2 = map[string]T2\n\n" +
			"func TestAlias(t *testing.T) {\n" +
			"\ttype S string\n" +
			"\ttype O S\n" +
			"\ttype A = O\n" +
			"\ttype P = Prod\n" +
			"\ttype MA = map[string]O\n" +
			"\ttype MP = map[string]Prod\n" +
			"\tvar _ MA\n" +
			"\tvar _ MP\n" +
			"\tvar a A = \"x\"\n" +
			"\tvar p P = 3\n" +
			"\tif string(a) != \"x\" || p != 3 {\n\t\tt.Fatal(\"alias\")\n\t}\n}\n",
	}

	for name, contents := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}

	internal, _ := loadBothTestVariantsForDir(t, dir)

	if internal == nil {
		t.Fatal("the internal test variant was not loaded")
	}

	outputPath := t.TempDir()
	options := Options{indentSpaces: 4, preferVarDecl: true, useChannelOperators: true}

	options.testClassNameOverride = getSanitizedImport("lat_internal_test" + PackageSuffix)
	options.testWhiteboxReference = true
	options.testInlineTypeAccess = true
	options.testProductionPath = "example/lat"
	options.testProductionName = "lat"

	if _, _, err := convertTestVariant(internal, testFileEntries(internal), outputPath, "go", productionSeed{}, options); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(outputPath, "lib_test.cs"))

	if err != nil {
		t.Fatal(err)
	}

	testCs := string(data)

	if !strings.Contains(testCs, "internal partial struct TestAlias_O ") {
		t.Fatalf("premise: the local type O must lift as TestAlias_O:\n%s", testCs)
	}

	if !strings.Contains(testCs, "lat_internal_test_package.TestAlias_O;") || strings.Contains(testCs, "lat_package.TestAlias_O") {
		t.Errorf("the alias to a test-local type must name the internal test class:\n%s", testCs)
	}

	// A PACKAGE-LEVEL alias in a _test.go file to a type declared beside it (P3 nit, 2026-12-08): T2 is emitted in
	// the internal test class too, so the alias names that class.
	if !strings.Contains(testCs, "lat_internal_test_package.T2;") || strings.Contains(testCs, "lat_package.T2;") {
		t.Errorf("the package-level alias to a test-declared type must name the internal test class:\n%s", testCs)
	}

	// A MAP target renders its key and value per depth like a slice target (P3 FOUND, seat 3b): the local O keeps
	// its lift name and the test class, and so does the package-level T2.
	for _, want := range []string{"go.map<go.@string, go.lat_internal_test_package.TestAlias_O>;",
		"go.map<go.@string, go.lat_internal_test_package.T2>;"} {
		if !strings.Contains(testCs, want) {
			t.Errorf("the map alias must name its value by the test class (%s):\n%s", want, testCs)
		}
	}

	// CONTROL: an alias to a production type keeps the production class.
	if !strings.Contains(testCs, "lat_package.Prod;") || !strings.Contains(testCs, "lat_package.Prod>;") {
		t.Errorf("control: the alias to a production type must keep the production class:\n%s", testCs)
	}
}
