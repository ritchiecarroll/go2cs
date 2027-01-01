// libraryWarningsGuard_test.go - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// golib, the generators and the standard library packages build without a warning. What holds them there is
// GoWarningsAsErrors=true (src/Directory.Build.targets), which three stages of os-matrix.yml pass to their build:
// the census, which compiles every package for its system, and golib-tests and gen-tests, which run on every push to
// master. A stage that lost the property would stay green over a new warning, so it is pinned here.
func TestHostedLibraryBuildsRefuseANewWarning(t *testing.T) {
	root := repoRootFromPackageDir(t)

	read := func(rel string) string {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("cannot read %s: %v", rel, err)
		}

		return strings.ReplaceAll(string(data), "\r\n", "\n")
	}

	targets := read("src/Directory.Build.targets")
	group := regexp.MustCompile(`(?s)<PropertyGroup Condition="'\$\(GoWarningsAsErrors\)' == 'true'[^"]*">.*?</PropertyGroup>`).FindString(targets)
	if !strings.Contains(group, "<TreatWarningsAsErrors>true</TreatWarningsAsErrors>") {
		t.Errorf("src/Directory.Build.targets does not turn GoWarningsAsErrors=true into TreatWarningsAsErrors")
	}

	workflow := read(".github/workflows/os-matrix.yml")

	for _, stage := range []string{"census", "golib-tests", "gen-tests"} {
		const next = "\n      - name: "

		at := strings.Index(workflow, "\n        if: needs.plan.outputs.stage == '"+stage+"'\n")
		if at < 0 {
			t.Errorf("os-matrix.yml has no step that runs for the stage %s alone", stage)
			continue
		}

		step := workflow[at:]
		if end := strings.Index(step, next); end >= 0 {
			step = step[:end]
		}

		if !strings.Contains(step, "-p:GoWarningsAsErrors=true") {
			t.Errorf("the %s stage builds without -p:GoWarningsAsErrors=true: a new warning in golib, a generator or the standard library would pass unseen", stage)
		}
	}
}
