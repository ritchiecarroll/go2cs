// bfVerdict_test.go - Gbtc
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

// THE BEHAVIORAL-FULL VERDICT GUARDS (G, 2026-12-13, COORD's bf-shard seat).
//
// behavioral-full runs as shard jobs, one slice each, and ONE job -- `behavioral-full verdict` -- reads them back:
// it is red when a shard is red or left no result, and when the shards' --list output does not reproduce the
// enumeration row for row. Both halves are .github/bf-verdict.ps1. A verdict that silently stopped judging would read
// green over a hole, so its self-test (every red path: a dropped name, a duplicated one, disagreeing enumerations, a
// killed shard, a shard with no artifact, the known Go-side host fatal kept red and named, a real failure beside it
// not called known, a rerun's latest attempt, a job that failed after its slice) runs under the plain `go test ./...`
// each lane already runs. It needs a PowerShell 7 on PATH; a host with none skips, and says so by name.
func TestBehavioralFullVerdictSelfTestPasses(t *testing.T) {
	pwsh, err := exec.LookPath("pwsh")
	if err != nil {
		t.Skip("no pwsh on PATH: .github/bf-verdict.ps1 -SelfTest did NOT run on this host")
	}

	script := filepath.Join(repoRootFromPackageDir(t), ".github", "bf-verdict.ps1")
	output, err := exec.Command(pwsh, "-NoProfile", "-NonInteractive", "-File", script, "-SelfTest").CombinedOutput()

	if err != nil || !strings.Contains(string(output), "bf-verdict self-test: all passed") {
		failures := regexp.MustCompile(`(?m)^FAIL .*$`).FindAllString(string(output), -1)
		t.Errorf(".github/bf-verdict.ps1 -SelfTest failed (%v).\nFailed cases:\n%s\nOutput:\n%s", err,
			strings.Join(failures, "\n"), string(output))
	}
}

// The workflow must keep both halves wired: every behavioral-full shard writes its evidence through the script, and
// the verdict job judges it. Removing either leaves shards that nothing reads back as one verdict.
func TestBehavioralFullShardsHaveOneVerdict(t *testing.T) {
	workflow := readRepoFile(t, ".github/workflows/os-matrix.yml")

	for _, want := range []struct{ what, pattern string }{
		{"the plan shards behavioral-full", `(?m)^\s+\$bfShards = \d+\s*$`},
		{"each shard writes its evidence through the script", `(?m)^\s+& \./\.github/bf-verdict\.ps1 -Shard `},
		{"each shard uploads its evidence", `(?m)^\s+name: bf-shard-\$\{\{ matrix\.goos \}\}-`},
		{"the verdict job exists", `(?m)^  bf-verdict:\s*$`},
		{"the verdict job proves its own script first", `(?m)^\s+& \./\.github/bf-verdict\.ps1 -SelfTest\s*$`},
		{"the verdict job judges every shard", `(?m)^\s+& \./\.github/bf-verdict\.ps1 -MatrixJson `},
		{"the verdict reads every page of the run's jobs", `(?m)^\s+& gh api --paginate --slurp "repos/.*/jobs\?`},
	} {
		if !regexp.MustCompile(want.pattern).MatchString(workflow) {
			t.Errorf(".github/workflows/os-matrix.yml: %s -- no line matches %s", want.what, want.pattern)
		}
	}
}
