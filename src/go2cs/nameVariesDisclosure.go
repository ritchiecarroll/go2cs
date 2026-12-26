// nameVariesDisclosure.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A subtest whose NAME changes from run to run (COORD ruling 2026-12-26). testify's TestObjectsAreEqualValues names a
// case with `%#v` of time.Now(), so go test and the converted host each print a name of their own, both pass, and the
// comparison finds each name on one side only. No disclosure could say so, since every other one is bound to a fixed name.
//
// An entry with nameVaries names one parent test and a pattern. It pairs a row only when EXACTLY ONE name under that
// parent matches on each side and the two verdicts are EQUAL; the pair becomes one row under the entry's own, stable name,
// is counted as disclosed and never as matched, and the record and the proof page carry both real names. Everything else
// is refused by name and leaves both rows where they were, one-sided, for the ordinary comparison to name as well.
//
// The address tokens of pairAddressVariantNames are the same case with a pattern that is safe to hold for every package. A
// name with a time in it has none, so this one is written down by hand, for one test.

package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// nameVariesLiteralFloor is the number of literal characters a pattern must begin with, so that no entry can be written
// that pairs whatever happens to be left over on the two sides.
const nameVariesLiteralFloor = 16

// variedName is a disclosure's nameVaries field. Pattern is matched against the WHOLE rest of the name after "<parent>/",
// so a subtest of the varying one never matches.
type variedName struct {
	Parent  string `json:"parent"`
	Pattern string `json:"pattern"`
}

// variedNamePair is one pair as the comparison record publishes it: the entry's stable name, the two names that were
// paired, and the verdict they share.
type variedNamePair struct {
	Name    string `json:"name"`
	Go      string `json:"go"`
	CSharp  string `json:"csharp"`
	Verdict string `json:"verdict"`
}

// expression is the pattern bound to the whole rest of a name.
func (rule *variedName) expression() (*regexp.Regexp, error) {
	return regexp.Compile(`^(?:` + rule.Pattern + `)$`)
}

// matching returns, sorted, the names of results under the rule's parent that its pattern matches.
func (rule *variedName) matching(pattern *regexp.Regexp, results map[string]string) []string {
	var names []string

	for name := range results {
		if rest, under := strings.CutPrefix(name, rule.Parent+"/"); under && pattern.MatchString(rest) {
			names = append(names, name)
		}
	}

	sort.Strings(names)

	return names
}

// nameVariesRefusal holds a nameVaries entry to its form, and is nil for an entry without the field.
func nameVariesRefusal(disclosure testDisclosure) error {
	rule := disclosure.NameVaries

	if rule == nil {
		return nil
	}

	if rule.Parent == "" {
		return fmt.Errorf("disclosure %s: nameVaries names no parent test", disclosure.Name)
	}

	if !strings.HasPrefix(disclosure.Name, rule.Parent+"/") {
		return fmt.Errorf("disclosure %s is not under its parent %s: its name is the stable name of the pair", disclosure.Name, rule.Parent)
	}

	pattern, err := regexp.Compile(rule.Pattern)

	if err != nil {
		return fmt.Errorf("disclosure %s: the nameVaries pattern does not parse: %w", disclosure.Name, err)
	}

	if prefix, _ := pattern.LiteralPrefix(); len(prefix) < nameVariesLiteralFloor {
		return fmt.Errorf("disclosure %s: the nameVaries pattern must begin with at least %d literal characters, and %q begins with %q",
			disclosure.Name, nameVariesLiteralFloor, rule.Pattern, prefix)
	}

	if disclosure.Class != hostIdentityClass {
		return fmt.Errorf("disclosure %s carries nameVaries on class %q; only %s may say that a name is the run's own", disclosure.Name, disclosure.Class, hostIdentityClass)
	}

	// The field says that two names are one test, and nothing about its verdict, which must be equal. Any other pin beside
	// it would admit a difference under a name nobody can check.
	if disclosure.Signature != "" || disclosure.HostConditional != "" || disclosure.HostConditionalSignature != "" || disclosure.GoSkipSignature != "" ||
		disclosure.SkipEitherSide || disclosure.Records != 0 || len(disclosure.OptionalRecords) > 0 || len(disclosure.Halves) > 0 ||
		disclosure.Want != "" || disclosure.Reading != "" || disclosure.Plan != "" || disclosure.Floor != 0 || disclosure.Proof != "" {
		return fmt.Errorf("disclosure %s carries another pin beside nameVaries, which admits equal verdicts alone", disclosure.Name)
	}

	return nil
}

// pairVaryingNames applies every nameVaries entry to the two result maps, in the entries' name order. A pair moves to the
// entry's stable name on both sides, with the C# side's output and records and Go's output. A refusal is a mismatch, in the
// words the comparison reports, and moves nothing.
func pairVaryingNames(disclosures map[string]testDisclosure, goResults, csResults, csOutputs map[string]string, csRecords map[string]testRecords,
	goOutputs map[string]string) (pairs []variedNamePair, refusals []string) {
	var entries []string

	for name, disclosure := range disclosures {
		if disclosure.NameVaries != nil {
			entries = append(entries, name)
		}
	}

	sort.Strings(entries)

	for _, name := range entries {
		rule := disclosures[name].NameVaries
		_, onGo := goResults[rule.Parent]
		_, onCSharp := csResults[rule.Parent]

		// Neither side ran the parent (a -test-filter run): the entry has nothing to say.
		if !onGo && !onCSharp {
			continue
		}

		refuse := func(format string, args ...any) {
			refusals = append(refusals, fmt.Sprintf("%s: nameVaries pairs nothing: ", name)+fmt.Sprintf(format, args...))
		}

		pattern, err := rule.expression()

		if err != nil {
			refuse("%v", err)
			continue
		}

		goNames, csNames := rule.matching(pattern, goResults), rule.matching(pattern, csResults)

		if len(goNames) != 1 || len(csNames) != 1 {
			refuse("%q matches %d name(s) of go test and %d of go2cs under %s, and a pair is one of each", rule.Pattern, len(goNames), len(csNames), rule.Parent)
			continue
		}

		goName, csName := goNames[0], csNames[0]

		// The name did not vary: an ordinary match, and orphanedDisclosures reports the entry.
		if goName == csName {
			continue
		}

		if goResults[goName] != csResults[csName] {
			refuse("the verdicts differ, Go=%q for %s and C#=%q for %s", goResults[goName], goName, csResults[csName], csName)
			continue
		}

		if _, taken := goResults[name]; taken {
			refuse("the entry's own name already names a test of go test")
			continue
		}

		if _, taken := csResults[name]; taken {
			refuse("the entry's own name already names a test of go2cs")
			continue
		}

		pairs = append(pairs, variedNamePair{Name: name, Go: goName, CSharp: csName, Verdict: goResults[goName]})
		rekeyTestRow(goResults, goName, name)
		rekeyTestRow(goOutputs, goName, name)
		rekeyTestRow(csResults, csName, name)
		rekeyTestRow(csOutputs, csName, name)
		rekeyTestRow(csRecords, csName, name)
	}

	return pairs, refusals
}

// rekeyTestRow moves one test's row of a per-test map to another name, where the map has it.
func rekeyTestRow[T any](rows map[string]T, from, to string) {
	if row, ok := rows[from]; ok {
		rows[to] = row
		delete(rows, from)
	}
}

// nameVariesOrphaned reports whether a nameVaries entry describes nothing in this run: both sides report one and the same
// name for the test. It reads the FINAL maps, where a live pair stands under the entry's own name and its pattern
// matches nothing.
func nameVariesOrphaned(disclosure testDisclosure, goResults, csResults map[string]string) bool {
	pattern, err := disclosure.NameVaries.expression()

	if err != nil {
		return false
	}

	goNames, csNames := disclosure.NameVaries.matching(pattern, goResults), disclosure.NameVaries.matching(pattern, csResults)

	return len(goNames) == 1 && len(csNames) == 1 && goNames[0] == csNames[0]
}
