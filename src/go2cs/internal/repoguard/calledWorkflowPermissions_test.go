// calledWorkflowPermissions_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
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
	"strconv"
	"strings"
	"testing"
)

// THE CALLED-WORKFLOW PERMISSIONS GUARD (G, 2026-12-13; P3's finding on the bf-shard seat).
//
// A called workflow's token can never exceed its caller's: when a workflow that `uses:` another grants less than the
// callee declares -- at the callee's top level or on any of its jobs -- the call does not start, and the CALLER's run
// concludes startup_failure with no job and no log line. os-matrix.yml gained a top-level `actions: read` on
// 2026-11-23 and ci-master.yml, which calls it for every master push and every night, granted only `contents: read`:
// every ci-master run from 2026-11-23 to 2026-12-13 failed to start, silently, for three weeks.
//
// This reads every workflow under .github/workflows, finds each job that calls a local workflow, and requires the
// caller's effective grant (the job's own permissions block, else the workflow's) to cover every permission the callee
// declares, at the level it declares. A caller that declares nothing is refused too: its grant is then the
// repository's default, which this file cannot see.
func TestCalledWorkflowPermissionsAreGranted(t *testing.T) {
	dir := filepath.Join(repoRootFromPackageDir(t), ".github", "workflows")
	files, err := filepath.Glob(filepath.Join(dir, "*.yml"))
	if err != nil {
		t.Fatal(err)
	}

	workflows := map[string]string{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		workflows[filepath.Base(f)] = string(data)
	}

	calls := 0
	for _, name := range sortedKeys(workflows) {
		for _, problem := range calledWorkflowPermissionProblems(name, workflows) {
			t.Error(problem)
		}
		calls += len(parseWorkflowPermissions(workflows[name]).localCalls)
	}

	// A guard that found no call would pass over a tree it cannot read: ci-master.yml calls os-matrix.yml today.
	if calls == 0 {
		t.Fatal("no job in .github/workflows calls a local workflow: the guard's parser or the tree moved")
	}
}

// The checker's own red paths, on synthetic workflows, so it is proven to fail every way it claims to. Every shape the
// reader cannot read must come back as a problem, never as a pass (P3's close read of the seat: a flow map, a callee's
// read-all and write-all, and a quoted uses: each came back with no problem at all).
func TestCalledWorkflowPermissionsCheckerFails(t *testing.T) {
	callee := "on:\n  workflow_call:\npermissions:\n  contents: read\n  actions: read\njobs:\n  a:\n    runs-on: x\n" +
		"  b:\n    permissions:\n      pull-requests: write\n    runs-on: x\n"
	readAllCallee := "on:\n  workflow_call:\npermissions: read-all\njobs:\n  a:\n    runs-on: x\n"
	writeAllCallee := "on:\n  workflow_call:\npermissions: write-all\njobs:\n  a:\n    runs-on: x\n"
	call := "jobs:\n  c:\n    uses: ./.github/workflows/callee.yml\n"

	for _, c := range []struct {
		name, caller, callee string   // an empty callee is the default one above
		want                 []string // substrings of the problems, in order; none means the call is covered
	}{
		{"covered at the top level",
			"permissions:\n  contents: read\n  actions: read\n  pull-requests: write\n" + call, "",
			nil},
		{"covered by the calling job's own block",
			"permissions:\n  contents: read\njobs:\n  c:\n    permissions:\n      contents: read\n      actions: read\n      pull-requests: write\n    uses: ./.github/workflows/callee.yml\n", "",
			nil},
		{"a callee top-level scope the caller lacks (the 2026-11-23 shape)",
			"permissions:\n  contents: read\n  pull-requests: write\n" + call, "",
			[]string{"actions: read"}},
		{"a callee JOB's write the caller grants only read",
			"permissions:\n  contents: read\n  actions: read\n  pull-requests: read\n" + call, "",
			[]string{"pull-requests: write"}},
		{"a job block REPLACES the top level, so its omissions count",
			"permissions:\n  contents: read\n  actions: read\n  pull-requests: write\njobs:\n  c:\n    permissions:\n      contents: read\n    uses: ./.github/workflows/callee.yml\n", "",
			[]string{"actions: read", "pull-requests: write"}},
		{"a caller that declares nothing",
			call, "",
			[]string{"declares no permissions"}},
		{"read-all does not grant a write",
			"permissions: read-all\n" + call, "",
			[]string{"pull-requests: write"}},
		{"write-all covers everything",
			"permissions: write-all\n" + call, "",
			nil},

		// Flow maps are read, not skipped: one that covers passes, one that does not names its gap.
		{"a flow-map caller that covers the callee",
			"permissions: { contents: read, actions: read, pull-requests: write }\n" + call, "",
			nil},
		{"a flow-map caller is read, and its missing scope named",
			"permissions: { contents: read, pull-requests: write }\n" + call, "",
			[]string{"actions: read"}},
		{"a flow-map job block is read too",
			"permissions:\n  contents: read\njobs:\n  c:\n    permissions: {contents: read}\n    uses: ./.github/workflows/callee.yml\n", "",
			[]string{"actions: read", "pull-requests: write"}},

		// A callee's read-all needs read on every scope, and its write-all needs write-all.
		{"a callee's read-all against named reads",
			"permissions:\n  contents: read\n  actions: read\n" + call, readAllCallee,
			[]string{"read-all"}},
		{"a callee's read-all, covered by read-all",
			"permissions: read-all\n" + call, readAllCallee,
			nil},
		{"a callee's write-all against read-all",
			"permissions: read-all\n" + call, writeAllCallee,
			[]string{"write-all"}},
		{"a callee's write-all, covered by write-all",
			"permissions: write-all\n" + call, writeAllCallee,
			nil},

		// Quoted uses: are calls.
		{"a double-quoted uses is a call",
			"permissions:\n  contents: read\njobs:\n  c:\n    uses: \"./.github/workflows/callee.yml\"\n", "",
			[]string{"actions: read", "pull-requests: write"}},
		{"a single-quoted uses is a call",
			"permissions:\n  contents: read\njobs:\n  c:\n    uses: './.github/workflows/callee.yml'\n", "",
			[]string{"actions: read", "pull-requests: write"}},

		// Every other shape is refused, never passed.
		{"a flow map the reader cannot read",
			"permissions: { contents: read, actions: ${{ vars.LEVEL }} }\n" + call, "",
			[]string{"cannot read"}},
		{"a permissions scalar the reader cannot read",
			"permissions: ${{ fromJSON(vars.PERMISSIONS) }}\n" + call, "",
			[]string{"cannot read"}},
		{"a block entry the reader cannot read",
			"permissions:\n  contents: read\n  actions: \"read\"\n  pull-requests: write\n" + call, "",
			[]string{"cannot read"}},
		{"a local uses the reader cannot read",
			"permissions: write-all\njobs:\n  c:\n    uses: ./.github/workflows/${{ vars.CALLEE }}\n", "",
			[]string{"cannot read"}},
		{"a callee whose permissions the reader cannot read",
			"permissions: write-all\n" + call, "on:\n  workflow_call:\npermissions: { actions: ${{ vars.LEVEL }} }\njobs:\n  a:\n    runs-on: x\n",
			[]string{"cannot read"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			calleeText := c.callee
			if calleeText == "" {
				calleeText = callee
			}
			got := calledWorkflowPermissionProblems("caller.yml", map[string]string{"caller.yml": c.caller, "callee.yml": calleeText})
			if len(got) != len(c.want) {
				t.Fatalf("got %d problem(s), want %d:\n%s", len(got), len(c.want), strings.Join(got, "\n"))
			}
			for i, w := range c.want {
				if !strings.Contains(got[i], w) {
					t.Errorf("problem %d is %q, want it to name %q", i, got[i], w)
				}
			}
		})
	}
}

type workflowPermissions struct {
	top        map[string]string            // nil when the workflow declares no top-level block
	jobs       map[string]map[string]string // job -> its own block (absent when it declares none)
	localCalls map[string]string            // job -> the local workflow file it calls
	unreadable []string                     // every line the reader could not read; a non-empty list is a problem
}

var (
	topPermissionsLine = regexp.MustCompile(`^permissions:\s*(\S.*)?$`)
	jobsLine           = regexp.MustCompile(`^jobs:\s*$`)
	jobLine            = regexp.MustCompile(`^  ([A-Za-z0-9_-]+):\s*$`)
	jobPermissionsLine = regexp.MustCompile(`^    permissions:\s*(\S.*)?$`)
	jobUsesLine        = regexp.MustCompile(`^    uses:\s*(\S.*)$`)
	localWorkflow      = regexp.MustCompile(`^\./\.github/workflows/([A-Za-z0-9_.-]+\.ya?ml)$`)
	permissionEntry    = regexp.MustCompile(`^\s+([a-z-]+):\s*(read|write|none)\s*(#.*)?$`)
	flowEntry          = regexp.MustCompile(`^([a-z-]+):\s*(read|write|none)$`)
)

// Every scope a workflow token has (GitHub's documented list); a callee's read-all or write-all needs each of them.
// id-token has no read level, so read-all does not ask for it.
var tokenScopes = []string{"actions", "attestations", "checks", "contents", "deployments", "discussions", "id-token",
	"issues", "models", "packages", "pages", "pull-requests", "repository-projects", "security-events", "statuses"}

// stripComment drops a trailing YAML comment and surrounding space from a scalar.
func stripComment(s string) string {
	if i := strings.Index(s, " #"); i >= 0 {
		s = s[:i]
	}
	if strings.HasPrefix(strings.TrimSpace(s), "#") {
		return ""
	}
	return strings.TrimSpace(s)
}

// parseWorkflowPermissions reads the top-level permissions block, each job's own block and each job's `uses:`. It is a
// reader of the shapes these workflows can take (block maps, flow maps, read-all, write-all, a quoted or bare uses),
// not YAML: any other shape is recorded in unreadable, and the guard refuses it rather than passing over it.
func parseWorkflowPermissions(text string) workflowPermissions {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	wp := workflowPermissions{jobs: map[string]map[string]string{}, localCalls: map[string]string{}}

	refuse := func(k int, what string) {
		wp.unreadable = append(wp.unreadable, "line "+strconv.Itoa(k+1)+": "+what+": "+strings.TrimSpace(lines[k]))
	}

	readBlock := func(start int, scalar string, indent string) map[string]string {
		block := map[string]string{}
		value := stripComment(scalar)
		switch {
		case value == "read-all":
			block["*"] = "read"
			return block
		case value == "write-all":
			block["*"] = "write"
			return block
		case strings.HasPrefix(value, "{") && strings.HasSuffix(value, "}"):
			inner := strings.TrimSpace(value[1 : len(value)-1])
			if inner == "" {
				return block
			}
			for _, entry := range strings.Split(inner, ",") {
				m := flowEntry.FindStringSubmatch(strings.TrimSpace(entry))
				if m == nil {
					refuse(start, "a permissions flow map this guard cannot read")
					return block
				}
				block[m[1]] = m[2]
			}
			return block
		case value != "":
			refuse(start, "a permissions value this guard cannot read")
			return block
		}
		for k := start + 1; k < len(lines); k++ {
			line := lines[k]
			if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
				continue
			}
			if !strings.HasPrefix(line, indent) {
				break
			}
			m := permissionEntry.FindStringSubmatch(line)
			if m == nil {
				refuse(k, "a permissions entry this guard cannot read")
				continue
			}
			block[m[1]] = m[2]
		}
		return block
	}

	inJobs := false
	job := ""
	for k, line := range lines {
		if m := topPermissionsLine.FindStringSubmatch(line); m != nil {
			wp.top = readBlock(k, m[1], "  ")
			continue
		}
		if jobsLine.MatchString(line) {
			inJobs = true
			continue
		}
		if !inJobs {
			continue
		}
		if line != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "#") {
			inJobs = false
			continue
		}
		if m := jobLine.FindStringSubmatch(line); m != nil {
			job = m[1]
			continue
		}
		if job == "" {
			continue
		}
		if m := jobPermissionsLine.FindStringSubmatch(line); m != nil {
			wp.jobs[job] = readBlock(k, m[1], "      ")
			continue
		}
		if m := jobUsesLine.FindStringSubmatch(line); m != nil {
			value := stripComment(m[1])
			if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
				value = value[1 : len(value)-1]
			}
			switch lm := localWorkflow.FindStringSubmatch(value); {
			case lm != nil:
				wp.localCalls[job] = lm[1]
			case strings.HasPrefix(value, "./") || !strings.Contains(value, "@"):
				refuse(k, "a uses this guard cannot read")
			}
			// Anything else is owner/repo/path@ref: another repository's workflow, whose permissions this tree cannot see.
		}
	}
	return wp
}

func permissionRank(level string) int {
	switch level {
	case "write":
		return 2
	case "read":
		return 1
	}
	return 0
}

// granted reports the level a block gives one scope; "*" is read-all or write-all.
func granted(block map[string]string, scope string) string {
	if level, ok := block[scope]; ok {
		return level
	}
	return block["*"]
}

// calledWorkflowPermissionProblems names every line of the named workflow its reader cannot read, then, for each job
// that calls a local workflow, every permission the callee declares that the job's effective grant does not cover.
func calledWorkflowPermissionProblems(name string, workflows map[string]string) []string {
	caller := parseWorkflowPermissions(workflows[name])
	var problems []string

	for _, u := range caller.unreadable {
		problems = append(problems, name+": "+u+" -- the guard cannot read it, so it refuses it rather than pass it")
	}
	if len(caller.unreadable) > 0 {
		return problems // its grants are not known, so no call of it can be judged
	}

	for _, job := range sortedKeys(caller.localCalls) {
		calleeName := caller.localCalls[job]
		calleeText, ok := workflows[calleeName]
		if !ok {
			problems = append(problems, name+": job "+job+" calls "+calleeName+", which is not in .github/workflows")
			continue
		}

		grant, own := caller.jobs[job]
		if !own {
			grant = caller.top
		}
		if grant == nil {
			problems = append(problems, name+": job "+job+" calls "+calleeName+" and declares no permissions, at the job or "+
				"the top level: its grant is the repository default, which cannot be checked")
			continue
		}

		callee := parseWorkflowPermissions(calleeText)
		if len(callee.unreadable) > 0 {
			problems = append(problems, name+": job "+job+" calls "+calleeName+", whose permissions the guard cannot read ("+
				callee.unreadable[0]+"): the call cannot be judged, so it is refused")
			continue
		}

		// What the callee needs: the highest level any of its blocks declares, scope by scope.
		need := map[string]string{}
		for _, block := range append([]map[string]string{callee.top}, mapValues(callee.jobs)...) {
			for scope, level := range block {
				if permissionRank(level) > permissionRank(need[scope]) {
					need[scope] = level
				}
			}
		}

		where := "the workflow's top-level block"
		if own {
			where = "its own permissions block (which replaces the top level)"
		}

		// A callee's read-all or write-all asks for that level on every scope.
		if all := need["*"]; all != "" {
			var short []string
			for _, scope := range tokenScopes {
				if all == "read" && scope == "id-token" {
					continue
				}
				if permissionRank(granted(grant, scope)) < permissionRank(all) {
					short = append(short, scope)
				}
			}
			if len(short) > 0 {
				problems = append(problems, name+": job "+job+" calls "+calleeName+", which declares "+all+"-all, but "+where+
					" grants less on "+strings.Join(short, ", ")+": the call cannot start, and the run concludes startup_failure")
			}
		}

		for _, scope := range sortedKeys(need) {
			if scope == "*" {
				continue
			}
			if permissionRank(granted(grant, scope)) < permissionRank(need[scope]) {
				have := granted(grant, scope)
				if have == "" {
					have = "nothing"
				}
				problems = append(problems, name+": job "+job+" calls "+calleeName+", which declares "+scope+": "+need[scope]+
					", but "+where+" grants "+have+": the call cannot start, and the run concludes startup_failure")
			}
		}
	}
	return problems
}

func mapValues(m map[string]map[string]string) []map[string]string {
	out := make([]map[string]string, 0, len(m))
	for _, k := range sortedKeys(m) {
		out = append(out, m[k])
	}
	return out
}
