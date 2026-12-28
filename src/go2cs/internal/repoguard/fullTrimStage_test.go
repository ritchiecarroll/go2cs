// fullTrimStage_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// behavioral-trim publishes the behavioral programs a full trim can break and compares them with Go, in twelve jobs of
// hours each. What makes its reading worth the hours is its summary: a program no job reached is counted by name and
// never as green, a red with no partial-trim reading is not blamed on the trim, and a run whose proof stayed green is
// not a pass. Those rules are check-full-trim.ps1's -SelfTest, run here under the plain `go test ./...`. It needs a
// PowerShell 7 on PATH; a host with none skips, and says so by name.
func TestFullTrimSummarySelfTestPasses(t *testing.T) {
	pwsh, err := exec.LookPath("pwsh")

	if err != nil {
		t.Skip("no pwsh on PATH: src/tests/Behavioral/check-full-trim.ps1 -SelfTest did NOT run on this host")
	}

	script := filepath.Join(repoRootFromPackageDir(t), "src", "tests", "Behavioral", "check-full-trim.ps1")
	output, err := exec.Command(pwsh, "-NoProfile", "-NonInteractive", "-File", script, "-SelfTest").CombinedOutput()

	if err != nil || !strings.Contains(string(output), "check-full-trim self-test: all passed") {
		t.Errorf("check-full-trim.ps1 -SelfTest failed (%v):\n%s", err, output)
	}
}

// The stage's wiring: the shards, the limit that leaves runners for everybody else, the proof, and the one verdict.
func TestFullTrimStageIsWired(t *testing.T) {
	workflow := readRepoFile(t, ".github/workflows/os-matrix.yml")

	for _, want := range []struct{ what, pattern string }{
		{"the plan shards behavioral-trim", `(?m)^\s+\$trimShards = \d+\s*$`},
		{"six jobs at a time, and only for this stage", `(?m)^\s+max-parallel: \$\{\{ needs\.plan\.outputs\.stage == 'behavioral-trim' && 6 \|\| 256 \}\}\s*$`},
		{"a shard writes into the folder uploaded with its attempt number", `(?m)^\s+\$dir = Join-Path \$PWD 'artifacts/bf-shard'\s*$`},
		{"the run's first job is the one that proves", `(?m)^\s+TRIM_PROOF: \$\{\{ strategy\.job-index == 0 \}\}\s*$`},
		{"and it proves the comparison can fail", `(?m)^\s+if \(\$env:TRIM_PROOF -eq 'true'\) \{ \$arguments \+= '-ProveRed' \}\s*$`},
		{"the verdict job proves its own script first", `(?m)^\s+& pwsh -NoProfile -File src/tests/Behavioral/check-full-trim\.ps1 -SelfTest\s*$`},
		{"the verdict job reads every shard against the parts asked for", `(?m)^\s+& pwsh -NoProfile -File src/tests/Behavioral/check-full-trim\.ps1 -Mode \$env:TRIM_MODE -Merge trim -Shard \$parts -Goos \$env:TRIM_GOOS -Goarch \$env:TRIM_GOARCH `},
		{"a shard publishes with the trim the run asked for", `(?m)^\s+\$arguments = @\('-Mode', \$env:TRIM_MODE, `},
		{"the last go-only shard runs the .NET libraries", `(?m)^\s+if: \$\{\{ !cancelled\(\) && needs\.plan\.outputs\.stage == 'behavioral-trim' && needs\.plan\.outputs\.filter == 'go-only' && matrix\.shard == matrix\.shards \}\}\s*$`},
		{"and exits with their result", `(?m)^\s+& pwsh -NoProfile -File src/tests/TrimLibraries/run-trim-libraries\.ps1 -OutDir \$out `},
		{"the filter names the trim, and nothing else", `(?m)^\s+if \(\$filter -cnotin '', 'full', 'go-only', 'all'\) \{ throw `},
	} {
		if !regexp.MustCompile(want.pattern).MatchString(workflow) {
			t.Errorf(".github/workflows/os-matrix.yml: %s -- no line matches %s", want.what, want.pattern)
		}
	}
}
