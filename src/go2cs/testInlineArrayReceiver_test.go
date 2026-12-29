// testInlineArrayReceiver_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A method that slices an array its receiver holds inline takes the receiver's box, and a suite calls it through the box as the
// package does. The suite asked which methods those are before it had decided what is held inline: `var s FdSet; s.Zero()` was
// a call on the variable, for which there is no method (CS1929, golang.org/x/sys/unix's fdset_test.go).
func TestASuiteCallsAMethodOverAnInlineArrayThroughTheBox(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads a module fixture through go/packages")
	}

	isolateConverterPathGlobals(t)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example.com/fdset\n\ngo 1.23\n",
		"fdset.go": "package fdset\n\nimport \"unsafe\"\n\ntype FdSet struct{ Bits [16]int64 }\n\nfunc (fds *FdSet) Zero() { clear(fds.Bits[:]) }\n\n" +
			"func Raw(fds *FdSet) *byte { return (*byte)(unsafe.Pointer(fds)) }\n",
		"fdset_test.go": "package fdset\n\nfunc use() int64 {\n\tvar s FdSet\n\ts.Zero()\n\treturn s.Bits[1]\n}\n",
	})

	internal, _ := loadBothTestVariantsForDir(t, dir)

	if internal == nil {
		t.Fatal("the internal test variant must load")
	}

	testTypeRenames = make(map[types.Object]bool)
	t.Cleanup(func() { testTypeRenames = nil })

	outputPath := t.TempDir()

	// The records the package's own conversion writes under the wide rule.
	if err := os.WriteFile(filepath.Join(outputPath, "package_info.cs"), []byte(inlineFdSetRecords), 0o644); err != nil {
		t.Fatal(err)
	}

	base := Options{indentSpaces: 4, preferVarDecl: true, useChannelOperators: true, testPackagePath: "example.com/fdset", testPackageName: "fdset"}

	if _, _, err := convertTestVariant(internal, testFileEntries(internal), outputPath, "go", productionSeed{}, testVariantOptions(base, testProjectRecompile, false, "")); err != nil {
		t.Fatal(err)
	}

	if cs := readConvertedTestFile(t, outputPath, "fdset_test.cs"); !strings.Contains(cs, "Ꮡs.Zero()") {
		t.Errorf("the conversion must read Ꮡs.Zero():\n%s", cs)
	}
}

const inlineFdSetRecords = `// <InlineArrays>
[assembly: go.golib.GoInlineArrays("wide")]
[assembly: go.golib.GoInlineArrayKeys(1, "542f58beab39b387")]
[assembly: go.golib.GoInlineArrayType("FdSet")]
// </InlineArrays>
`
