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
// A second form of the field holds two FIXED names and no pattern, for a subtest that go2cs names differently on every run
// (COORD ruling 2026-12-26): toml's TestDecodeTypes names a case after map[myiface]bool, with `type myiface any`, and the
// converted program names the interface there (Known issues: Reflection names the interface, not a defined type over it).
// Each name must stand on its own side ALONE.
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

// variedName is a disclosure's nameVaries field, in one of two forms. Pattern is matched against the WHOLE rest of the name
// after "<parent>/", so a subtest of the varying one does not match where the pattern cannot cross a slash ([^/]*); one
// that can (.*) also matches the subtest, and two matches are refused. Go and Go2cs are the two sides' fixed names, whole.
type variedName struct {
	Parent  string `json:"parent"`
	Pattern string `json:"pattern,omitempty"`
	Go      string `json:"go,omitempty"`
	Go2cs   string `json:"go2cs,omitempty"`
}

// fixed reports whether the rule holds two fixed names.
func (rule *variedName) fixed() bool { return rule.Go != "" || rule.Go2cs != "" }

// variedNamePair is one pair as the comparison record publishes it: the entry's stable name, the two names that were
// paired, and the verdict they share. Fixed marks the form with two fixed names.
type variedNamePair struct {
	Name    string `json:"name"`
	Go      string `json:"go"`
	CSharp  string `json:"csharp"`
	Verdict string `json:"verdict"`
	Fixed   bool   `json:"fixed,omitempty"`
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

	if rule.fixed() {
		if err := fixedNamesRefusal(disclosure); err != nil {
			return err
		}
	} else {
		pattern, err := regexp.Compile(rule.Pattern)

		if err != nil {
			return fmt.Errorf("disclosure %s: the nameVaries pattern does not parse: %w", disclosure.Name, err)
		}

		if prefix, _ := pattern.LiteralPrefix(); len(prefix) < nameVariesLiteralFloor {
			return fmt.Errorf("disclosure %s: the nameVaries pattern must begin with at least %d literal characters, and %q begins with %q",
				disclosure.Name, nameVariesLiteralFloor, rule.Pattern, prefix)
		}

		// The entry's name is where the pair is put: a name its own pattern matches would be counted as one of the two.
		if whole, err := rule.expression(); err == nil && whole.MatchString(strings.TrimPrefix(disclosure.Name, rule.Parent+"/")) {
			return fmt.Errorf("disclosure %s: its own name matches its nameVaries pattern %q; give the pair a name that no run reports", disclosure.Name, rule.Pattern)
		}

		if disclosure.Class != hostIdentityClass {
			return fmt.Errorf("disclosure %s carries nameVaries on class %q; only %s may say that a name is the run's own", disclosure.Name, disclosure.Class, hostIdentityClass)
		}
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

// fixedNamesRefusal holds the form with two fixed names to its own rules: both names, under the parent, not equal, with no
// pattern beside them, on the class that says what the converted program cannot do.
func fixedNamesRefusal(disclosure testDisclosure) error {
	rule := disclosure.NameVaries

	if rule.Pattern != "" {
		return fmt.Errorf("disclosure %s: nameVaries has a pattern beside fixed names; it takes one or the other", disclosure.Name)
	}

	for _, name := range []string{rule.Go, rule.Go2cs} {
		if !strings.HasPrefix(name, rule.Parent+"/") {
			return fmt.Errorf("disclosure %s: nameVaries needs both fixed names, whole and under %s; got %q", disclosure.Name, rule.Parent, name)
		}
	}

	if rule.Go == rule.Go2cs {
		return fmt.Errorf("disclosure %s: the two fixed names of nameVaries are equal", disclosure.Name)
	}

	if disclosure.Class != runtimeCapabilityClass {
		return fmt.Errorf("disclosure %s carries two fixed names on class %q; only %s may say that go2cs names a test differently", disclosure.Name, disclosure.Class, runtimeCapabilityClass)
	}

	return nil
}

// fixedNames returns the fixed names a rule pairs in these results, or why it does not. Both names are "" with no reason
// where go2cs now reports Go's name: nothing differs, and the entry is stale.
func (rule *variedName) fixedNames(goResults, csResults map[string]string) (goName, csName, reason string) {
	_, goHasGo := goResults[rule.Go]
	_, goHasGo2cs := goResults[rule.Go2cs]
	_, csHasGo := csResults[rule.Go]
	_, csHasGo2cs := csResults[rule.Go2cs]

	switch {
	case goHasGo && csHasGo && goHasGo2cs == csHasGo2cs:
		return "", "", ""
	case !goHasGo || !csHasGo2cs:
		return "", "", fmt.Sprintf("%s of go test and %s of go2cs must both be there", rule.Go, rule.Go2cs)
	case goHasGo2cs || csHasGo:
		return "", "", fmt.Sprintf("each fixed name must stand on its own side alone, and %s or %s is on both", rule.Go, rule.Go2cs)
	}

	return rule.Go, rule.Go2cs, ""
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

		var goName, csName string

		if rule.fixed() {
			var reason string

			if goName, csName, reason = rule.fixedNames(goResults, csResults); reason != "" {
				refuse("%s", reason)
				continue
			}
		} else {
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

			goName, csName = goNames[0], csNames[0]
		}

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

		pairs = append(pairs, variedNamePair{Name: name, Go: goName, CSharp: csName, Verdict: goResults[goName], Fixed: rule.fixed()})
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
	if disclosure.NameVaries.fixed() {
		_, onGo := goResults[disclosure.NameVaries.Go]
		_, onCSharp := csResults[disclosure.NameVaries.Go]

		return onGo && onCSharp
	}

	pattern, err := disclosure.NameVaries.expression()

	if err != nil {
		return false
	}

	goNames, csNames := disclosure.NameVaries.matching(pattern, goResults), disclosure.NameVaries.matching(pattern, csResults)

	return len(goNames) == 1 && len(csNames) == 1 && goNames[0] == csNames[0]
}
