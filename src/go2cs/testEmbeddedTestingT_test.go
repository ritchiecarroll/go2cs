// testEmbeddedTestingT_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards a method Go promotes through a POINTER embed of a hand-owned type and then through that type's own
// embedded field (gorilla/websocket's `type h struct{ *testing.T }` calling `t.Logf`, COORD 2026-12-08 seat 4):
// Logf is declared on testing's unexported `common`, which the hand-written testing.T does not declare as a field,
// so the hop `t.T.of(testing.T.Ꮡcommon).Logf` was CS0117. The hand-owned T declares the promoted surface itself,
// so the call binds on the embed field's box. A same-package pointer embed with a value tail is the control: it
// keeps its `.of(...)` hop.

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAPromotionThroughHandOwnedTestingTBindsOnTheEmbed(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: loads and converts a test-variant fixture")
	}

	previousName := packageName
	t.Cleanup(func() { packageName = previousName })
	packageName = "emb"

	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module example/emb\n\ngo 1.23\n",
		"lib.go": "package emb\n\nimport \"sync\"\n\ntype inner struct{ sync.Mutex }\n\ntype Outer struct{ *inner }\n\n" +
			"func New() Outer { return Outer{&inner{}} }\n",
		"lib_test.go": "package emb\n\nimport \"testing\"\n\n" +
			"type h struct{ *testing.T }\n\n" +
			"func (t h) l() string { t.Logf(\"x\"); return t.Name() }\n\n" +
			"func TestEmbed(t *testing.T) {\n" +
			"\to := New()\n" +
			"\to.Lock()\n" +
			"\to.Unlock()\n" +
			"\tif (h{t}).l() != \"TestEmbed\" {\n\t\tt.Fatal(\"name\")\n\t}\n}\n",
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

	options.testClassNameOverride = getSanitizedImport("emb_internal_test" + PackageSuffix)
	options.testWhiteboxReference = true
	options.testInlineTypeAccess = true
	options.testProductionPath = "example/emb"
	options.testProductionName = "emb"

	if _, _, err := convertTestVariant(internal, testFileEntries(internal), outputPath, "go", productionSeed{}, options); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(outputPath, "lib_test.cs"))

	if err != nil {
		t.Fatal(err)
	}

	testCs := string(data)

	if strings.Contains(testCs, "Ꮡcommon") {
		t.Errorf("a promotion through the hand-owned testing.T must not hop through its undeclared `common` field:\n%s", testCs)
	}

	for _, want := range []string{"t.T.Logf(", "t.T.Name()"} {
		if !strings.Contains(testCs, want) {
			t.Errorf("the promoted call must bind on the embed field's box (%s):\n%s", want, testCs)
		}
	}

	// CONTROL: a same-package pointer embed with a value tail keeps the `.of(...)` hop to the method's receiver box.
	if !strings.Contains(testCs, ".inner.of(") {
		t.Errorf("control: the same-package pointer embed keeps its value-tail hop:\n%s", testCs)
	}
}
