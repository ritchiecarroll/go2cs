// nameVariesDisclosure_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	variedParent = "TestObjectsAreEqualValues"
	variedStable = variedParent + "/ObjectsAreEqualValues(now, now)"
	variedGo     = variedParent + "/ObjectsAreEqualValues(time.Date(2026,_time.December,_26,_22,_28,_40,_1,_time.Local),_1)"
	variedCSharp = variedParent + "/ObjectsAreEqualValues(time.Date(2026,_time.December,_26,_22,_29,_10,_7,_time.Local),_1)"
	variedOther  = variedParent + "/ObjectsAreEqualValues(time.Date(2026,_time.December,_26,_22,_29,_10,_9,_time.Local),_1)"
)

func variedEntry() map[string]testDisclosure {
	return map[string]testDisclosure{variedStable: {Name: variedStable, Class: hostIdentityClass, Reason: "the name holds the time of the run",
		NameVaries: &variedName{Parent: variedParent, Pattern: `ObjectsAreEqualValues\(time\.Date\(.*\),_1\)`}}}
}

// runVaried pairs and matches as compareConvertedTests does, and returns the pairs and every mismatch.
func runVaried(goResults, csResults map[string]string, entries map[string]testDisclosure) ([]variedNamePair, []string) {
	pairs, refusals := pairVaryingNames(entries, goResults, csResults, nil, nil, nil)
	seen := map[string]bool{}
	var names []string
	for _, results := range []map[string]string{goResults, csResults} {
		for name := range results {
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	mismatches, _, _, _ := matchTerminalStatuses(names, goResults, csResults, entries, nil)
	return pairs, append(refusals, mismatches...)
}

func TestNameVariesPairsOneNameOfEachSide(t *testing.T) {
	goResults := map[string]string{variedParent: "pass", variedGo: "pass", variedParent + "/plain": "pass"}
	csResults := map[string]string{variedParent: "pass", variedCSharp: "pass", variedParent + "/plain": "pass"}
	pairs, reds := runVaried(goResults, csResults, variedEntry())

	if len(reds) != 0 {
		t.Fatalf("the pair is refused: %v", reds)
	}
	if len(pairs) != 1 || pairs[0] != (variedNamePair{Name: variedStable, Go: variedGo, CSharp: variedCSharp, Verdict: "pass"}) {
		t.Fatalf("pairs = %+v", pairs)
	}
	if goResults[variedStable] != "pass" || csResults[variedStable] != "pass" || len(goResults) != 3 || len(csResults) != 3 {
		t.Fatalf("both sides should hold the stable name in place of their own: %v / %v", goResults, csResults)
	}
	if orphans := orphanedDisclosures(variedEntry(), goResults, csResults, "linux"); len(orphans) != 0 {
		t.Fatalf("a live pair is reported as orphaned: %v", orphans)
	}
}

// Every refusal leaves both names where they are, so the ordinary comparison names them too.
func TestNameVariesRefusals(t *testing.T) {
	for _, arm := range []struct {
		name       string
		goResults  map[string]string
		csResults  map[string]string
		wantRefuse string
	}{
		{"unequal verdicts", map[string]string{variedParent: "pass", variedGo: "pass"}, map[string]string{variedParent: "fail", variedCSharp: "fail"}, "the verdicts differ"},
		{"two on the go2cs side", map[string]string{variedParent: "pass", variedGo: "pass"},
			map[string]string{variedParent: "pass", variedCSharp: "pass", variedOther: "pass"}, "1 name(s) of go test and 2 of go2cs"},
		{"two on both sides", map[string]string{variedParent: "pass", variedGo: "pass", variedOther: "pass"},
			map[string]string{variedParent: "pass", variedCSharp: "pass", variedOther + "0": "pass"}, "2 name(s) of go test and"},
		{"none on the go2cs side", map[string]string{variedParent: "pass", variedGo: "pass"}, map[string]string{variedParent: "pass"}, "1 name(s) of go test and 0 of go2cs"},
		{"none on either side", map[string]string{variedParent: "pass"}, map[string]string{variedParent: "pass"}, "0 name(s) of go test and 0 of go2cs"},
		// A second name that both sides share is counted: the pattern, not the difference, says which rows are meant.
		{"one shared, one apart", map[string]string{variedParent: "pass", variedOther: "pass", variedGo: "pass"},
			map[string]string{variedParent: "pass", variedOther: "pass", variedCSharp: "pass"}, "2 name(s) of go test and 2 of go2cs"},
		{"the stable name is taken by go test", map[string]string{variedParent: "pass", variedGo: "pass", variedStable: "pass"},
			map[string]string{variedParent: "pass", variedCSharp: "pass"}, "already names a test of go test"},
		{"the stable name is taken by go2cs", map[string]string{variedParent: "pass", variedGo: "pass"},
			map[string]string{variedParent: "pass", variedCSharp: "pass", variedStable: "pass"}, "already names a test of go2cs"},
		// Another parent's subtest of the same spelling is not this entry's.
		{"another parent", map[string]string{variedParent: "pass", "TestOther": "pass", "TestOther" + variedGo[len(variedParent):]: "pass"},
			map[string]string{variedParent: "pass", "TestOther": "pass", "TestOther" + variedCSharp[len(variedParent):]: "pass"}, "0 name(s) of go test and 0 of go2cs"},
	} {
		t.Run(arm.name, func(t *testing.T) {
			goBefore, csBefore := len(arm.goResults), len(arm.csResults)
			pairs, reds := runVaried(arm.goResults, arm.csResults, variedEntry())

			if len(pairs) != 0 {
				t.Errorf("paired: %+v", pairs)
			}
			if !strings.Contains(strings.Join(reds, "\n"), arm.wantRefuse) {
				t.Errorf("no refusal says %q: %v", arm.wantRefuse, reds)
			}
			if len(arm.goResults) != goBefore || len(arm.csResults) != csBefore {
				t.Errorf("a refused pair moved a row: %v / %v", arm.goResults, arm.csResults)
			}
		})
	}
}

// A subtest of the varying one is a test of its own: it is not counted for the pair, and it stays one-sided, a mismatch.
func TestNameVariesLeavesASubtestBelowAlone(t *testing.T) {
	goResults := map[string]string{variedParent: "pass", variedGo: "pass", variedGo + "/below(,_1)": "pass"}
	csResults := map[string]string{variedParent: "pass", variedCSharp: "pass", variedCSharp + "/below,_2": "pass"}
	entries := variedEntry()
	entries[variedStable].NameVaries.Pattern = `ObjectsAreEqualValues\(time\.Date\([^/]*\),_1\)`
	pairs, reds := runVaried(goResults, csResults, entries)

	if len(pairs) != 1 || len(reds) != 2 {
		t.Errorf("want the one pair and the two subtests below as mismatches; pairs %v, reds %v", pairs, reds)
	}
}

// Where neither side ran the parent (a -test-filter run), the entry says nothing. Where the two names are equal, nothing
// varies: the row is an ordinary match, and the entry is reported as orphaned.
func TestNameVariesWithNothingToPair(t *testing.T) {
	if pairs, reds := runVaried(map[string]string{"TestElse": "pass"}, map[string]string{"TestElse": "pass"}, variedEntry()); len(pairs)+len(reds) != 0 {
		t.Errorf("a run without the parent test: pairs %v, reds %v", pairs, reds)
	}

	goResults := map[string]string{variedParent: "pass", variedGo: "pass"}
	csResults := map[string]string{variedParent: "pass", variedGo: "pass"}

	if pairs, reds := runVaried(goResults, csResults, variedEntry()); len(pairs)+len(reds) != 0 {
		t.Errorf("equal names: pairs %v, reds %v", pairs, reds)
	}
	if orphans := orphanedDisclosures(variedEntry(), goResults, csResults, "linux"); len(orphans) != 1 || orphans[0].Name != variedStable {
		t.Errorf("an entry whose name does not vary is not reported as orphaned: %v", orphans)
	}
}

func TestNameVariesManifestRefusals(t *testing.T) {
	good := `"name":"T/now","class":"host-identity","reason":"r","nameVaries":{"parent":"T","pattern":"Compare\\(time\\.Date\\(.*\\)"}`

	for _, arm := range []struct{ name, entry, want string }{
		{"a good entry", good, ""},
		{"no parent", strings.Replace(good, `"parent":"T",`, "", 1), "names no parent"},
		{"no pattern", strings.Replace(good, `,"pattern":"Compare\\(time\\.Date\\(.*\\)"`, "", 1), "must begin with at least 16 literal characters"},
		{"a pattern for anything", strings.Replace(good, `Compare\\(time\\.Date\\(.*\\)`, ".*", 1), "must begin with at least 16 literal characters"},
		{"a broken pattern", strings.Replace(good, `Compare\\(`, `Compare(`, 1), "does not parse"},
		{"an alternative past the literal", strings.Replace(good, `.*\\)`, `.*\\)|.*`, 1), "must begin with at least 16 literal characters"},
		{"a name outside the parent", strings.Replace(good, `"T/now"`, `"U/now"`, 1), "is not under its parent"},
		{"another class", strings.Replace(good, "host-identity", "runtime-capability", 1), "only host-identity"},
		{"a signature beside it", good + `,"signature":"anything"`, "carries another pin"},
		{"a host condition beside it", good + `,"hostConditional":"the network"`, "carries another pin"},
		{"a record count beside it", good + `,"records":2`, "carries another pin"},
	} {
		t.Run(arm.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, testDisclosureFileName), []byte(`{"schemaVersion":1,"disclosures":[{`+arm.entry+`}]}`), 0o644); err != nil {
				t.Fatal(err)
			}
			_, _, err := readTestDisclosureManifest(dir)
			switch {
			case arm.want == "" && err != nil:
				t.Errorf("refused: %v", err)
			case arm.want != "" && (err == nil || !strings.Contains(err.Error(), arm.want)):
				t.Errorf("err = %v, want it to say %q", err, arm.want)
			}
		})
	}
}

func TestNameVariesOnTheProofPage(t *testing.T) {
	goResults := map[string]string{variedParent: "pass", variedGo: "pass"}
	csResults := map[string]string{variedParent: "pass", variedCSharp: "pass"}
	entries := variedEntry()
	pairs, _ := pairVaryingNames(entries, goResults, csResults, nil, nil, nil)
	page := renderValidationProofPage(proofPageProvenance{importPath: "example.com/m", date: "2026-12-26", goVersion: "1.26.12", platform: "linux/amd64", convertedPath: "src/example.com/m"},
		testComparison{Go: goResults, CSharp: csResults, NameVaries: pairs}, entries, nil)

	for _, want := range []string{"**1 matched · 1 disclosed**", variedGo, variedCSharp, "its name changes from run to run", "the time of the run"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page does not say %q:\n%s", want, page)
		}
	}
	if strings.Contains(page, "provably cannot* satisfy") {
		t.Error("the page says the CLR cannot satisfy a test that passes on both sides")
	}
}
