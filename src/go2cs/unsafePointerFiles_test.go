// unsafePointerFiles_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"path/filepath"
	"testing"
)

// TestAFileThatNamesUnsafePointerInAnyWayIsWalked writes the shape that normalizePointerWordDerefsInLoad rewrites in files that name
// unsafe.Pointer without the import "unsafe": by an alias of their package, by one of a package they import, by a dot import. Each must
// come out as the short spelling does, as in a file that imports unsafe.
func TestAFileThatNamesUnsafePointerInAnyWayIsWalked(t *testing.T) {
	const word, aliased = "package word\n\nimport \"unsafe\"\n\ntype Ptr = unsafe.Pointer\n", "package main\n\nimport \"unsafe\"\n\ntype Ptr = unsafe.Pointer\n"

	forms := map[string]struct{ header, pointer string }{
		"the package's alias": {"package main\n\n", "Ptr"},
		"an import's alias":   {"package main\n\nimport \"example.com/files/word\"\n\n", "word.Ptr"},
		"a dot import":        {"package main\n\nimport . \"unsafe\"\n\n", "Pointer"},
		"another name":        {"package main\n\nimport u \"unsafe\"\n\n", "u.Pointer"},
	}

	for name, form := range forms {
		emission := func(body string) string {
			return readGenerated(t, filepath.Join(convertKnownIssueModule(t, "files", map[string]string{
				"main.go":      form.header + "type rec struct{ next *rec }\n\nfunc main() {}\n\nfunc f(p " + form.pointer + ") *rec { return " + body + " }\n",
				"alias.go":     aliased,
				"word/word.go": word,
			}), "main.cs"))
		}

		long, short := emission("*(**rec)("+form.pointer+"(&p))"), emission("(*rec)(p)")

		if long != short {
			t.Errorf("%s: the file is passed over:\n%s\nwant\n%s", name, long, short)
		}
	}
}
