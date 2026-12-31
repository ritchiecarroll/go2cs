// productionPublicLifts_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The literal in a package variable of a test file is of the struct type that production lifted for the field it fills. A
// second type for it is refused by the field (CS1503). The type is taken where production declares it public, or where no
// exported declaration of the test files names it; an exported one over an internal type would be CS0052.
func TestATestVariablesLiteralIsOfProductionsUnnamedType(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads a module fixture through go/packages")
	}

	isolateConverterPathGlobals(t)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/lit\n\ngo 1.23\n",
		"lit.go": "package lit\n\ntype Request struct{ Acting struct{ Token string } }\n\ntype inner struct {\n\theld struct{ Size int }\n\tseen struct{ Count int }\n}\n\n" +
			"type Asked struct{ Who interface{ Tell() string } }\n",
		"lit_test.go": "package lit\n\nvar req = Request{Acting: struct{ Token string }{\"a\"}}\n\nvar in = inner{held: struct{ Size int }{3}}\n\n" +
			"var Seen = struct{ Count int }{4}\n\ntype teller int\n\nfunc (teller) Tell() string { return \"t\" }\n\nvar asked = Asked{Who: interface{ Tell() string }(teller(1))}\n",
	})

	internal, _ := loadBothTestVariantsForDir(t, dir)

	if internal == nil {
		t.Fatal("the internal test variant must load")
	}

	testTypeRenames = make(map[types.Object]bool)
	t.Cleanup(func() { testTypeRenames = nil })

	outputPath := t.TempDir()
	lift := func(signature, name string) string {
		return fmt.Sprintf("[assembly: GoDynamicTypeLift(\"%x\", \"%s\")]\n", signature, name)
	}

	// The records the package's own conversion writes.
	if err := os.WriteFile(filepath.Join(outputPath, "package_info.cs"), []byte("// <ExportedTypeAliases>\n"+
		lift("struct{Token string}", "Request_Acting")+lift("struct{Size int}", "inner_held")+lift("struct{Count int}", "inner_seen")+
		lift("interface{Tell() string}", "Asked_Who")+"// </ExportedTypeAliases>\n"+
		"    public partial struct Request_Acting {}\n    internal partial struct inner_held {}\n    internal partial struct inner_seen {}\n"+
		"    public partial interface Asked_Who {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	base := Options{indentSpaces: 4, preferVarDecl: true, useChannelOperators: true, testPackagePath: "example/lit", testPackageName: "lit"}

	if _, _, err := convertTestVariant(internal, testFileEntries(internal), outputPath, "go", productionSeed{}, testVariantOptions(base, testProjectRecompile, false, "")); err != nil {
		t.Fatal(err)
	}

	cs := readConvertedTestFile(t, outputPath, "lit_test.cs")

	for _, want := range []string{"Acting: new Request_Acting(", "held: new inner_held(", "Asked_Who"} {
		if !strings.Contains(cs, want) {
			t.Errorf("the conversion must read %s:\n%s", want, cs)
		}
	}

	if strings.Contains(cs, "inner_seen Seen") || strings.Contains(cs, "partial interface") {
		t.Errorf("an exported variable must not be of an internal type, and the interface is production's:\n%s", cs)
	}
}

// Test files that write one unnamed struct in two places have one C# type for it, also where the second place is an exported
// field of an unexported struct (github.com/rs/zerolog's fixtures_test.go).
func TestTestFilesShareTheirUnnamedStruct(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads a module fixture through go/packages")
	}

	isolateConverterPathGlobals(t)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":    "module example/two\n\ngo 1.23\n",
		"two.go":    "package two\n\nfunc Show(i any) {}\n",
		"a_test.go": "package two\n\nfunc first() { Show(struct{ Pub, priv int }{1, 2}) }\n",
		"b_test.go": "package two\n\ntype fixtures struct{ Interfaces []struct{ Pub, priv int } }\n\n" +
			"func second() *fixtures {\n\tinterfaces := []struct{ Pub, priv int }{{3, 4}}\n\treturn &fixtures{Interfaces: interfaces}\n}\n",
	})

	internal, _ := loadBothTestVariantsForDir(t, dir)

	if internal == nil {
		t.Fatal("the internal test variant must load")
	}

	testTypeRenames = make(map[types.Object]bool)
	t.Cleanup(func() { testTypeRenames = nil })

	outputPath := t.TempDir()
	base := Options{indentSpaces: 4, preferVarDecl: true, useChannelOperators: true, testPackagePath: "example/two", testPackageName: "two"}

	if _, _, err := convertTestVariant(internal, testFileEntries(internal), outputPath, "go", productionSeed{}, testVariantOptions(base, testProjectRecompile, false, "")); err != nil {
		t.Fatal(err)
	}

	first, second := readConvertedTestFile(t, outputPath, "a_test.cs"), readConvertedTestFile(t, outputPath, "b_test.cs")

	if !strings.Contains(first, "partial struct first_i ") || !strings.Contains(second, "slice<first_i> Interfaces") {
		t.Errorf("the field must be of the type the first file declares:\n%s\n%s", first, second)
	}
}

// An exported field of an unnamed struct in a package variable's literal has a public type: the literal's own type is public, so
// the internal type that a function of another test file made for the same unnamed struct does not do (CS0052, reflect's
// visiblefields_test.go beside all_test.go). An unexported field takes it.
func TestFieldOfAPublicLiteralTypeIsPublic(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads a module fixture through go/packages")
	}

	isolateConverterPathGlobals(t)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":    "module example/two\n\ngo 1.23\n",
		"two.go":    "package two\n\nfunc Show(i any) {}\n",
		"a_test.go": "package two\n\nfunc first() { Show(struct{ X int }{1}) }\n",
		"b_test.go": "package two\n\nvar table = []any{\n\tstruct{ A struct{ X int } }{},\n\tstruct{ b struct{ X int } }{},\n}\n",
	})

	internal, _ := loadBothTestVariantsForDir(t, dir)

	if internal == nil {
		t.Fatal("the internal test variant must load")
	}

	testTypeRenames = make(map[types.Object]bool)
	t.Cleanup(func() { testTypeRenames = nil })

	outputPath := t.TempDir()
	base := Options{indentSpaces: 4, preferVarDecl: true, useChannelOperators: true, testPackagePath: "example/two", testPackageName: "two"}

	if _, _, err := convertTestVariant(internal, testFileEntries(internal), outputPath, "go", productionSeed{}, testVariantOptions(base, testProjectRecompile, false, "")); err != nil {
		t.Fatal(err)
	}

	first, second := readConvertedTestFile(t, outputPath, "a_test.cs"), readConvertedTestFile(t, outputPath, "b_test.cs")

	if !strings.Contains(first, "partial struct first_i ") || strings.Contains(second, "public first_i A;") || !strings.Contains(second, "_A A;") {
		t.Errorf("the exported field must be of a type of its own, not of the internal first_i:\n%s\n%s", first, second)
	}
}
