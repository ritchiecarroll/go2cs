// foreignUnnamedStruct_test.go - Gbtc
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

// An internal test names the package's unnamed struct bare, and the struct is the referenced assembly's all the same: the pair
// takes an adapter of the test's own, named with the package in front, and its record names the class, because the record can land
// in the external suite's metadata file. golang.org/x/text's unicode/cldr was CS0426 at `cldr_test_package.LDML_IdentityжElem`.
func TestAnInternalTestAdaptsThePackagesUnnamedStruct(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads a module fixture through go/packages")
	}

	isolateConverterPathGlobals(t)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/doc\n\ngo 1.23\n",
		"doc.go": "package doc\n\ntype Elem interface{ Kind() string }\n\ntype Common struct{ Type string }\n\nfunc (c *Common) Kind() string { return c.Type }\n\n" +
			"type Value struct{ N int }\n\nfunc (v Value) Num() int { return v.N }\n\n" +
			"type Doc struct {\n\tPart *struct{ Common }\n\tVal struct{ Value }\n}\n",
		"doc_test.go": "package doc\n\ntype nummer interface{ Num() int }\n\nfunc part(d *Doc) Elem { return d.Part }\n\nfunc val(d *Doc) nummer { return d.Val }\n",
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
		lift("struct{example/doc.Common}", "Doc_Part")+lift("struct{example/doc.Value}", "Doc_Val")+"// </ExportedTypeAliases>\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	base := Options{indentSpaces: 4, preferVarDecl: true, useChannelOperators: true, testWhiteboxReference: true, testProductionPath: "example/doc",
		testProductionName: "doc", testMetadataAnchorName: "doc_internal_test" + PackageSuffix}

	if _, _, err := convertTestVariant(internal, testFileEntries(internal), outputPath, "go", productionSeed{},
		testVariantOptions(base, testProjectWhiteboxReference, false, "doc_internal_test"+PackageSuffix)); err != nil {
		t.Fatal(err)
	}

	cs := readConvertedTestFile(t, outputPath, "doc_test.cs")

	// The adapter's name is a marker until all records are known; the struct's side is its first part.
	for _, want := range []string{"doc_Doc_Part|", "doc_Doc_Val|"} {
		if !strings.Contains(cs, fmt.Sprintf("ADAPTER:%x", want)) && !strings.Contains(cs, fmt.Sprintf("ADAPTER:%x", strings.TrimSuffix(want, "|"))) {
			t.Errorf("the conversion must name an adapter for %s:\n%s", want, cs)
		}
	}

	class := "global::" + packageNamespace + ".doc_package."

	for iface, implementations := range interfaceImplementations {
		for implementation := range implementations {
			if !strings.Contains(implementation, class) {
				t.Errorf("the record of %s must name the class: %s", iface, implementation)
			}
		}
	}

	if len(interfaceImplementations) != 2 {
		t.Errorf("two pairs must be recorded: %v", interfaceImplementations)
	}
}
