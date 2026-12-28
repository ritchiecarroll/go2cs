// docsShellQuoting_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// A reader copies a command of the docs into the shell they have, and on Windows that is PowerShell. PowerShell reads a word
// that starts with one dash as a parameter of its own, also when the command is a program: it splits the word at its first dot
// and refuses a comma in it. `go mod edit -go=1.26` runs go with `-go=1` and `.26`, and `go2cs -recurse=module,nuget` does not
// run at all. In quotes both work there and in bash.
//
// Measured in PowerShell 7.6.7 and in Windows PowerShell 5.1, 2026-12-28, by a program that prints its arguments. Split or
// refused: -a=1.2, -t.v, -x=./..., -a=1,2. Passed as written: a word with two dashes (--a=1.2), one with a colon before the dot
// or comma (-p:Version=1.2), a number (-1.5), and a word whose dots and commas are in quotes (-a="1.2", "-a=1.2").
//
// SCOPE: the command blocks of the living pages: fenced code with a shell's name or with none. docs/PLAN-*.md, docs/DESIGN-*.md
// and docs/phase3/ are plans and records, whose untagged blocks are prose. A block tagged `text` is output.
//
// POSITIVE CONTROL, verified when this guard landed: take the quotes off "-recurse=module,nuget" in docs/ConvertingAModule.md
// and TestDocsCommandsQuoteForPowerShell names that line.

var (
	shellFence      = regexp.MustCompile("^\\s*(`{3,}|~{3,})\\s*([A-Za-z0-9]*)")
	shellQuotedText = regexp.MustCompile(`"[^"]*"|'[^']*'`)
	shellSplitWord  = regexp.MustCompile(`(?:^|[\s(])(-[A-Za-z][^\s:.,]*[.,]\S*)`)
	shellLanguages  = map[string]bool{"": true, "sh": true, "shell": true, "bash": true, "console": true, "powershell": true, "pwsh": true, "cmd": true, "bat": true}
)

// wordsPowerShellSplits returns, for each line of a command block, the words that PowerShell splits or refuses, as "line: word",
// and the number of command blocks read.
func wordsPowerShellSplits(text string) (hits []string, blocks int) {
	fence, command := "", false

	for i, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := raw[len(blockQuotePrefix.FindString(raw)):]

		if m := shellFence.FindStringSubmatch(line); m != nil {
			switch {
			case fence == "":
				fence, command = m[1], shellLanguages[strings.ToLower(m[2])]

				if command {
					blocks++
				}
			case m[1][0] == fence[0] && len(m[1]) >= len(fence):
				fence, command = "", false
			}

			continue
		}

		if !command || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}

		for _, m := range shellSplitWord.FindAllStringSubmatch(shellQuotedText.ReplaceAllString(line, "Q"), -1) {
			hits = append(hits, fmt.Sprintf("%d: %s", i+1, m[1]))
		}
	}

	return hits, blocks
}

// TestShellQuotingRuleMatchesPowerShell pins the rule, one shape per case.
func TestShellQuotingRuleMatchesPowerShell(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{
		{"a dot in the value", "```shell\ngo mod edit -go=1.26\n```\n", []string{"2: -go=1.26"}},
		{"a comma in the value", "```powershell\ngo2cs -recurse=module,nuget . out\n```\n", []string{"2: -recurse=module,nuget"}},
		{"a dot in the name", "```\nx.exe -test.run=Foo\n```\n", []string{"2: -test.run=Foo"}},
		{"two on one line, in a list", "1. Run\n\n   ```sh\n   go test -run=^A.b$ -x=./...\n   ```\n", []string{"4: -run=^A.b$", "4: -x=./..."}},
		{"in a block quote", "> ```sh\n> go mod edit -go=1.26\n> ```\n", []string{"2: -go=1.26"}},
		{"the fix: the word in quotes", "```shell\ngo mod edit \"-go=1.26\"\ngo2cs '-recurse=module,nuget' .\n```\n", nil},
		{"the value alone in quotes", "```shell\ngo mod edit -go=\"1.26\"\n```\n", nil},
		{"two dashes", "```shell\ngh --version=1.2\n```\n", nil},
		{"a colon before the dot", "```shell\ndotnet pack -p:Version=1.2.3 -p:A=1,2\n```\n", nil},
		{"the value as a word of its own", "```shell\ngo2cs -tags a,b -go2cspath ./src\n```\n", nil},
		{"a number, and a dash inside a word", "```shell\nx -1.5 linux-x64.zip\n```\n", nil},
		{"a comment", "```shell\n# not -go=1.26\n```\n", nil},
		{"output", "```text\nx -test.v\n```\n", nil},
		{"another language", "```go\nx := a -b.c\n```\n", nil},
		{"outside a block", "use `-go=1.26` there\n", nil},
	}

	for _, c := range cases {
		if got, _ := wordsPowerShellSplits(c.text); fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// TestDocsCommandsQuoteForPowerShell is the guard over the living pages.
func TestDocsCommandsQuoteForPowerShell(t *testing.T) {
	var problems []string
	read := 0

	for rel, text := range livingMarkdownPages(t) {
		if strings.HasPrefix(rel, "docs/phase3/") || strings.HasPrefix(rel, "docs/PLAN-") || strings.HasPrefix(rel, "docs/DESIGN-") {
			continue
		}

		hits, blocks := wordsPowerShellSplits(text)
		read += blocks

		for _, hit := range hits {
			problems = append(problems, fmt.Sprintf("%s:%s -- PowerShell splits this word at the dot, or refuses its comma; put the whole word in double quotes, which bash takes too", rel, hit))
		}
	}

	if read < 50 {
		t.Fatalf("VACUOUS: only %d command blocks read; the guard cannot have scanned the pages", read)
	}

	sort.Strings(problems)

	if len(problems) > 0 {
		t.Fatalf("%d word(s) in command blocks that PowerShell does not pass on as written:\n  %s", len(problems), strings.Join(problems, "\n  "))
	}

	t.Logf("%d command blocks read", read)
}
