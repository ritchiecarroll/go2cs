// copyrightYear_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// The copyright range of the project, "2018-<this year>", stands in the licence texts, in the project
// templates of the converter and in every project file they were written to, some 3,300 files. A new
// year is one edit over all of them. A file left behind would show as a change of its own at the next
// conversion, or publish a package with last year's text. LICENSE says which year is right.
//
// docs/phase4 holds dated records, which keep the text they were made with.
var copyrightRange = regexp.MustCompile(`Copyright (?:©|\(c\)) 2018-([0-9]{4})`)

func TestCopyrightRangeIsTheSameEverywhere(t *testing.T) {
	root := repoRootFromPackageDir(t)

	license := copyrightRange.FindStringSubmatch(readRepoFile(t, "LICENSE"))

	if license == nil {
		t.Fatal("LICENSE holds no copyright range 2018-<year>")
	}

	out, err := exec.Command("git", "-C", root, "grep", "-I", "-z", "-n", "-E", `Copyright (©|\(c\)) 2018-[0-9]{4}`,
		"--", ".", ":(exclude)docs/phase4").Output()

	if err != nil {
		t.Fatalf("git grep failed in %s: %v", root, err)
	}

	found := map[string]bool{}

	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		// With -z a line is path NUL number NUL text.
		parts := strings.SplitN(line, "\x00", 3)

		if len(parts) != 3 {
			t.Fatalf("git grep printed a line of another form: %q", line)
		}

		found[parts[0]] = true

		for _, match := range copyrightRange.FindAllStringSubmatch(parts[2], -1) {
			if match[1] != license[1] {
				t.Errorf("%s:%s: the copyright range ends in %s, LICENSE says %s", parts[0], parts[1], match[1], license[1])
			}
		}
	}

	for _, path := range []string{"src/go2cs/csproj-template.xml", "src/go2cs/test-csproj-template.xml", "src/core/fmt/fmt.csproj",
		"src/core/fmt/fmt.tests.csproj", "src/core/golib/golib.csproj", "src/gen/go2cs-gen/go2cs-gen.csproj"} {
		if !found[path] {
			t.Errorf("%s holds no copyright range 2018-<year>; the search or the file is wrong", path)
		}
	}

	t.Logf("%d files end the range in %s", len(found), license[1])
}
