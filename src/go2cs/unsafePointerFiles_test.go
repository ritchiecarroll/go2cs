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
	"strings"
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

// TestAFileThatConvertsAValueOfAnotherFileIsWalked reads a word through a function, a method, a field and a variable that another file, or
// another package, declares, in a file that names neither unsafe nor a type of it.
func TestAFileThatConvertsAValueOfAnotherFileIsWalked(t *testing.T) {
	const values = "import \"unsafe\"\n\ntype Box struct{ P unsafe.Pointer }\n\nvar V unsafe.Pointer\n\n" +
		"func Up(n uintptr) unsafe.Pointer { return unsafe.Pointer(&n) }\n\n" +
		"func (b Box) Get() unsafe.Pointer { return b.P }\n"

	emission := func(header, result, body string) string {
		return readGenerated(t, filepath.Join(convertKnownIssueModule(t, "files", map[string]string{
			"main.go":          "package main\n\n" + header + "func main() {}\n\nfunc f(n uintptr) " + result + " { return " + body + " }\n",
			"values.go":        "package main\n\n" + values,
			"values/values.go": "package values\n\n" + values,
		}), "main.cs"))
	}

	for where, form := range map[string]struct{ header, name string }{
		"another file":    {"", ""},
		"another package": {"import \"example.com/files/values\"\n\n", "values."},
	} {
		if text := emission(form.header, "int32", "**(**int32)("+form.name+"Up(n))"); strings.Contains(text, "Up(") {
			t.Errorf("the result of a function of %s:\n%s", where, text)
		}

		for _, value := range []string{"V", "Box{}.P", "Box{}.Get()"} {
			long := emission(form.header, "*[4]int32", "*(**[4]int32)("+form.name+value+")")

			if !strings.Contains(long, "Pointer>(") {
				t.Errorf("%s of %s:\n%s", value, where, long)
			}
		}
	}
}
