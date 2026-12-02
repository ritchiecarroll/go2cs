// crashDumpSecrets_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"regexp"
	"strings"
	"testing"
)

// The hosted windows behavioral steps keep a minidump of a crashed child and upload it (artifacts/dumps). A dump holds the
// stacks of a process that inherited the step's environment, so no secret and no job token may be mapped into those steps,
// into the job that runs them, or into the workflow's own env.
var crashDumpSecret = regexp.MustCompile(`(?i)\bsecrets\b|\bgithub\.token\b|\bgithub\s*\[|toJSON\(\s*github\b|GITHUB_TOKEN|GH_TOKEN`)

// crashDumpSecretLines returns the lines of one YAML block (the text from start's line until a line indented no deeper) that
// name a secret or the job token outside a comment.
func crashDumpSecretLines(block string) []string {
	var found []string

	for _, line := range strings.Split(block, "\n") {
		text := line

		if trimmed := strings.TrimSpace(text); strings.HasPrefix(trimmed, "#") {
			continue
		}

		if crashDumpSecret.MatchString(text) {
			found = append(found, strings.TrimSpace(text))
		}
	}

	return found
}

// yamlBlockAt is the block opened by the line holding start: that line and every line after it that is blank or indented
// deeper than it.
func yamlBlockAt(text, start string) string {
	at := strings.Index(text, start)

	if at < 0 {
		return ""
	}

	lineStart := strings.LastIndex(text[:at], "\n") + 1
	indent := at - lineStart
	lines := strings.Split(text[lineStart:], "\n")
	block := lines[:1]

	for _, line := range lines[1:] {
		trimmed := strings.TrimLeft(line, " ")

		if trimmed != "" && len(line)-len(trimmed) <= indent {
			break
		}

		block = append(block, line)
	}

	return strings.Join(block, "\n")
}

func TestCrashDumpStepsHoldNoSecret(t *testing.T) {
	workflow := strings.ReplaceAll(readRepoFile(t, ".github/workflows/os-matrix.yml"), "\r\n", "\n")

	if got := strings.Count(workflow, "DOTNET_DbgEnableMiniDump = '1'"); got != 2 {
		t.Fatalf("os-matrix.yml sets DOTNET_DbgEnableMiniDump = '1' in %d steps, want 2 (behavioral-full, behavioral-smoke)", got)
	}

	runJob := yamlBlockAt(workflow, "run:\n    needs:")

	blocks := map[string]string{
		"behavioral-full step":  yamlBlockAt(workflow, "- name: Behavioral full — every package"),
		"behavioral-smoke step": yamlBlockAt(workflow, "- name: Behavioral smoke — converter build"),
		"run job env":           yamlBlockAt(runJob, "env:\n"),
		"workflow env":          yamlBlockAt(workflow, "env:\n  "),
	}

	for name, block := range blocks {
		if len(strings.Split(block, "\n")) < 3 {
			t.Errorf("os-matrix.yml: no %s block found", name)
			continue
		}

		for _, line := range crashDumpSecretLines(block) {
			t.Errorf("os-matrix.yml, %s: %q. A child's memory is uploaded from a step that keeps crash dumps, so no secret and no job token may reach it.", name, line)
		}
	}

	// A value another step writes to GITHUB_ENV reaches the behavioral steps too, so the run job writes none.
	if got := strings.Count(runJob, "GITHUB_ENV"); got != 0 {
		t.Errorf("os-matrix.yml: the run job names GITHUB_ENV %d times, want 0: what one step writes there reaches the steps that keep crash dumps", got)
	}

	// The control: the matcher fires on each spelling, and not in a comment.
	for _, bad := range []string{"GH_TOKEN: ${{ github.token }}", "X: ${{ secrets.NUGET }}", "A: $GITHUB_TOKEN", "B: ${{ secrets['NUGET'] }}",
		"C: ${{ toJSON(secrets) }}", "D: ${{ toJSON(github) }}", "E: ${{ github['token'] }}"} {
		if len(crashDumpSecretLines("  "+bad)) != 1 {
			t.Errorf("control: %q is not reported", bad)
		}
	}

	if len(crashDumpSecretLines("  # secrets. in a comment")) != 0 {
		t.Error("control: a comment is reported")
	}
}
