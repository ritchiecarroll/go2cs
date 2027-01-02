// externalTestInternalType_test.go - Gbtc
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

// TestAnExternalTestConvertsATypeOfTheInternalTest: the generator sees the members of a type where the type is declared, so the
// record of an implementation that the external test needs stands in the unit of the internal test files, and the external test
// names the adapter made there. A conversion between two structs of the test files is made field by field.
func TestAnExternalTestConvertsATypeOfTheInternalTest(t *testing.T) {
	isolateConverterPathGlobals(t)
	drainLiftGates(t)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":        "module example/bridged\n\ngo 1.23\n",
		"p/p.go":        "package p\n\ntype Getter interface{ Get() int }\n\nfunc Use(g Getter) int { return g.Get() }\n",
		"p/in_test.go":  "package p\n\ntype Ptr struct{ N int }\n\nfunc (m *Ptr) Get() int { return m.N }\nfunc (m *Ptr) Name() string { return \"ptr\" }\n\ntype Val struct{ N int }\n\nfunc (m Val) Get() int { return m.N }\n\ntype plain struct{ N int }\ntype Exp struct{ N int }\n\nfunc MakeExp(n int) Exp { p := plain{n}; return Exp(p) }\n",
		"p/out_test.go": "package p_test\n\nimport (\n\t\"testing\"\n\n\t\"example/bridged/p\"\n)\n\ntype Named interface{ Name() string }\n\nfunc TestOut(t *testing.T) {\n\tm := &p.Ptr{N: 1}\n\tvar n Named = m\n\tif p.Use(m)+p.Use(p.Val{N: 2})+p.MakeExp(3).N != 6 || n.Name() != \"ptr\" {\n\t\tt.Fail()\n\t}\n}\n",
	})

	outputPath := t.TempDir()

	resetPackageState(&packages.Package{})
	packageNamespace = "go"

	options := Options{
		goRoot:              runtime.GOROOT(),
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
		convertTests:        true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
	}

	if err := processTestConversion(filepath.Join(dir, "p"), outputPath, options); err != nil {
		t.Fatalf("processTestConversion: %v", err)
	}

	internal := readGenerated(t, filepath.Join(outputPath, "package_info_internal_test.cs"))
	external := readGenerated(t, filepath.Join(outputPath, testPackageInfoFileName))
	test := readGenerated(t, filepath.Join(outputPath, "out_test.cs"))
	declared := readGenerated(t, filepath.Join(outputPath, "in_test.cs"))

	for _, want := range []string{
		"GoImplement<Ptr, go.example.bridged.p_package.Getter>(Pointer = true)",
		"GoImplement<Ptr, go.example.bridged.p_test_package.Named>(Pointer = true)",
		"GoImplement<Val, go.example.bridged.p_package.Getter>",
	} {
		if !strings.Contains(internal, want) {
			t.Errorf("the internal test's records lack %q:\n%s", want, internal)
		}
	}

	if strings.Contains(external, "GoImplement<") {
		t.Errorf("the external test's class has a record of its own:\n%s", external)
	}

	for _, want := range []string{"new p_internal_test_package.PtrжNamed(m)", "p.Use(new p_internal_test_package.PtrжGetter(m))"} {
		if !strings.Contains(test, want) {
			t.Errorf("the external test lacks %q:\n%s", want, test)
		}
	}

	if strings.Contains(declared, "new Exp(p") {
		t.Errorf("a struct converted from another one is built from it whole:\n%s", declared)
	}
}
