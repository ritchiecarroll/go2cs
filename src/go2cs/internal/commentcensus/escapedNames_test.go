// escapedNames_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package commentcensus

import (
	"os"
	"path/filepath"
	"testing"
)

// A converted file whose Go name the converter escaped (z_impl.go -> z_Δimpl.cs, table.g.go ->
// table.Δg.cs) pairs with its Go source. The census read the Go name back by a plain stem swap, so
// it looked for z_Δimpl.go, found nothing and skipped the file without a word.
func TestEscapedConvertedNamesPairWithTheirGoSource(t *testing.T) {
	core, goroot := t.TempDir(), t.TempDir()

	pairs := map[string]string{
		"z_Δimpl.cs":  "z_impl.go",
		"table.Δg.cs": "table.g.go",
		"plain.cs":    "plain.go",
	}

	for cs, goName := range pairs {
		for _, file := range []string{filepath.Join(core, "pkg", cs), filepath.Join(goroot, "src", "pkg", goName)} {
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}

			if err := os.WriteFile(file, []byte("package pkg\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}

	found := map[string]string{}

	for _, p := range findPairs(core, goroot) {
		found[filepath.Base(p.cs)] = filepath.Base(p.gofile)
	}

	for cs, goName := range pairs {
		if found[cs] != goName {
			t.Errorf("%s pairs with %q, want %q", cs, found[cs], goName)
		}
	}
}
