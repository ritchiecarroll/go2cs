// hostFatalClass_test.go - Gbtc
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
	"regexp"
	"strings"
	"testing"
)

// hostFatalClass is the ONE disclosure class that changes what RUNS rather than labelling what a
// run produced, so its guards are about the command lines and the counts rather than about a
// verdict pair. Positive controls first, per this package's convention: a guard that cannot fail
// proves nothing, and each assertion below was made to fail once before it was trusted.

func hostFatal(names ...string) map[string]testDisclosure {
	m := map[string]testDisclosure{}
	for _, n := range names {
		m[n] = testDisclosure{Name: n, Class: hostFatalClass, Reason: "because " + n}
	}
	return m
}

// The expression is what both sides receive VERBATIM, so its shape is load-bearing: anchored per
// name so TestFoo cannot withdraw TestFooBar, and sorted so two logs of the same run compare by
// eye instead of differing by map iteration order.
func TestHostFatalExpressionIsAnchoredAndStable(t *testing.T) {
	got := hostFatalSkipExpression(hostFatal("TestZebra", "TestPanicOnFault", "TestAardvark"))
	want := "^(?:TestAardvark|TestPanicOnFault|TestZebra)$"
	if got != want {
		t.Fatalf("expression must be anchored and sorted so both sides get one stable string;\n got %q\nwant %q", got, want)
	}
}

// Anchoring is not cosmetic: without it a host-fatal TestFoo would silently withdraw TestFooBar
// from BOTH sides, and the comparison would stay symmetric while quietly measuring less.
func TestHostFatalExpressionDoesNotWithdrawPrefixNeighbours(t *testing.T) {
	expr := hostFatalSkipExpression(hostFatal("TestFoo"))
	if !strings.HasPrefix(expr, "^(?:") || !strings.HasSuffix(expr, ")$") {
		t.Fatalf("expression must be anchored at both ends, got %q", expr)
	}
}

// Every package but one has no host-fatal entry, and those runs must be unchanged: no flag on
// either command line at all.
func TestHostFatalExpressionEmptyWithoutAnEntry(t *testing.T) {
	if got := hostFatalSkipExpression(map[string]testDisclosure{
		"TestX": {Name: "TestX", Class: platformSkipClass},
	}); got != "" {
		t.Fatalf("a manifest with no host-fatal entry must add no flag; got %q", got)
	}
}

// The withdrawn names appear in NEITHER side's results by construction, so they have to be added
// to Disclosed explicitly or the row's counts silently shrink -- runtime/debug banks 4 + 6, never
// 4 + 5 with the test quietly gone.
func TestHostFatalNamesAreCountedAsDisclosed(t *testing.T) {
	got := hostFatalNames(hostFatal("TestPanicOnFault"))
	if len(got) != 1 || !strings.HasPrefix(got[0], "TestPanicOnFault (host-fatal): ") {
		t.Fatalf("host-fatal names must reach the DISCLOSED column carrying their class and reason; got %#v", got)
	}
}

// THE MINT RULE. An entry must not name a test any committed proof page records as a MATCHING
// verdict, because the manifest is shared across platforms and the exclusion would withdraw a row
// that platform runs successfully -- both sides agreeing because both were told to skip.
func TestHostFatalMintRefusesATestAnotherPlatformMatches(t *testing.T) {
	root := t.TempDir()
	pkg := filepath.Join(root, "src", "core", "runtime", "debug")
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		t.Fatal(err)
	}
	// findGo2CSRootAbove looks for the marker that identifies a go2cs root.
	if err := os.MkdirAll(filepath.Join(root, "src", "core", "golib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "core", "golib", "golib.csproj"), []byte("<Project/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	pages := filepath.Join(root, "docs", validationDocsDirName, validationCurrentDirName)
	if err := os.MkdirAll(pages, 0o755); err != nil {
		t.Fatal(err)
	}
	page := "| Test | `go test` | go2cs |\n|---|---|---|\n" +
		"| `TestMatchesElsewhere` | pass | pass |\n" +
		"| `TestDivergesElsewhere` | pass | fail ([disclosed](#d)) |\n"
	if err := os.WriteFile(filepath.Join(pages, "runtime.debug.md"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}

	// REFUSED: another platform records it matching.
	v, u := hostFatalMintViolations(pkg, hostFatal("TestMatchesElsewhere"))
	if len(v) != 1 || !strings.Contains(v[0], "TestMatchesElsewhere") {
		t.Fatalf("the mint must refuse a name a proof page records as matching; got %#v", v)
	}
	if len(u) != 0 {
		t.Fatalf("a name the rule DECIDED on is not unchecked; got %#v", u)
	}

	// ALLOWED, AND POSITIVELY CLEARED: the page records it diverging, so excluding it withdraws
	// nothing that works -- and because the name reached the evidence base, it is not unchecked.
	// This arm is the one that makes the pair discriminating: without it, "cleared" and "no
	// evidence" would both be len(v)==0 and the fix would assert nothing.
	if v, u := hostFatalMintViolations(pkg, hostFatal("TestDivergesElsewhere")); len(v) != 0 || len(u) != 0 {
		t.Fatalf("a name a page records as DIVERGING must mint cleanly and be positively cleared; got v=%#v u=%#v", v, u)
	}

	// ALLOWED BUT UNCHECKED, and this is runtime/debug's real case: panic_test.go is //go:build
	// unix, so TestPanicOnFault appears on ZERO committed pages -- the pages are the Windows record.
	// It must still mint (the rule refuses only on positive evidence) while SAYING it decided
	// nothing. Before 2026-09-06 this returned a bare nil, identical to the arm above, and the
	// silence read as clearance.
	v, u = hostFatalMintViolations(pkg, hostFatal("TestNotOnAnyPage"))
	if len(v) != 0 {
		t.Fatalf("a name absent from every page must mint cleanly; got %#v", v)
	}
	if len(u) != 1 || !strings.Contains(u[0], "TestNotOnAnyPage") {
		t.Fatalf("a name absent from every page must be reported UNCHECKED, not silently cleared; got %#v", u)
	}
}

// THE SCOPE OF THE RULE, and the defect it shipped with (landed 2026-09-06, measured by i9
// 2026-09-07). The arm above builds its fixture at core/runtime/debug and writes the page as
// runtime.debug.md -- the disclosing package's OWN page -- so it passes IDENTICALLY whether the rule
// globs every package's page or reads one. It is a must-not-regress arm and it is NOT evidence about
// the scoping mechanism; nothing in the suite varied the package axis, which is exactly why an
// unscoped glob landed. i9's measurement: 19 of runtime's 444 built test names collide with some
// other package's page, and corpus-wide the glob refuses exactly one legal entry today -- runtime's
// TestEmptyString, refused because encoding/json's page carries a passing test of the same name.
//
// A test NAME is not a test. Two packages' TestEmptyString are different tests with different
// bodies, and the evidence that encoding/json's passes says nothing whatever about runtime's. The
// rule refuses on positive evidence of agreement FOR THE ENTRY'S OWN ROW, so its evidence base is
// that package's page and no other.
func TestHostFatalMintScopesToTheDisclosingPackagesOwnPage(t *testing.T) {
	root := t.TempDir()
	// The disclosing package is `runtime`: the manifest is read from this directory, so this
	// directory is what "the entry's own row" means.
	pkg := filepath.Join(root, "src", "core", "runtime")
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "src", "core", "golib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "core", "golib", "golib.csproj"), []byte("<Project/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	pages := filepath.Join(root, "docs", validationDocsDirName, validationCurrentDirName)
	if err := os.MkdirAll(pages, 0o755); err != nil {
		t.Fatal(err)
	}

	// A DIFFERENT package's page records the same NAME as matching. runtime has no page of its own
	// yet, which is the real corpus state: runtime, runtime/pprof and net/http/pprof carry
	// host-fatal entries and none of the three has a committed page.
	foreign := "| Test | `go test` | go2cs |\n|---|---|---|\n" +
		"| `TestEmptyString` | pass | pass |\n"
	if err := os.WriteFile(filepath.Join(pages, "encoding.json.md"), []byte(foreign), 0o644); err != nil {
		t.Fatal(err)
	}

	// MINTS. The collision is on a name, not on a row: encoding/json's page is not evidence about
	// runtime's TestEmptyString, so there is nothing here to refuse on.
	v, u := hostFatalMintViolations(pkg, hostFatal("TestEmptyString"))
	if len(v) != 0 {
		t.Fatalf("a name that matches only on ANOTHER package's page must MINT -- two packages' "+
			"TestEmptyString are different tests and the foreign page is no evidence about this row; got %#v", v)
	}
	// ...and it is UNCHECKED rather than cleared: runtime has no page, so the rule decided nothing.
	if len(u) != 1 || !strings.Contains(u[0], "TestEmptyString") {
		t.Fatalf("an entry whose package has no committed page must be reported UNCHECKED; got %#v", u)
	}
	// The message must say WHICH package has no page. The unscoped text said "no committed proof
	// pages under <dir>", which is false here and would be false in every real run: the directory
	// holds 200-odd pages and is not empty -- THIS package simply has none.
	if !strings.Contains(u[0], "runtime") {
		t.Fatalf("the unchecked message must name the package that has no page; got %#v", u)
	}
	if strings.Contains(u[0], "no committed proof pages under") {
		t.Fatalf("the unchecked message must not claim the directory is empty -- it holds a page for "+
			"another package in this very fixture; got %#v", u)
	}

	// NEGATIVE ARM, and it is what keeps the fix from being a hole: the guard's whole purpose is that
	// a host-fatal entry must not launder a test THIS package's own record says passes. Same name,
	// same fixture, this package's own page -- still REFUSED.
	own := "| Test | `go test` | go2cs |\n|---|---|---|\n" +
		"| `TestEmptyString` | pass | pass |\n"
	if err := os.WriteFile(filepath.Join(pages, "runtime.md"), []byte(own), 0o644); err != nil {
		t.Fatal(err)
	}
	v, u = hostFatalMintViolations(pkg, hostFatal("TestEmptyString"))
	if len(v) != 1 || !strings.Contains(v[0], "TestEmptyString") {
		t.Fatalf("a name the package's OWN page records as matching must still be refused -- that is "+
			"the rule; got %#v", v)
	}
	if len(u) != 0 {
		t.Fatalf("a name the rule DECIDED on is not unchecked; got %#v", u)
	}
}

// The two OTHER silent returns, which carried no comment and no signal until 2026-09-06. Neither is
// a violation -- a scratch output root and a fresh clone are both legitimate -- but both decide
// nothing about the entry, and a reviewer must be able to tell that from a run that decided
// something. Positive control: each arm was made to fail by restoring the bare `return nil`.
func TestHostFatalMintReportsWhenItCannotCheckAtAll(t *testing.T) {
	// No go2cs root above the output path: nothing to read, so every entry is unexamined.
	stray := t.TempDir()
	v, u := hostFatalMintViolations(stray, hostFatal("TestA", "TestB"))
	if len(v) != 0 {
		t.Fatalf("no evidence is not a violation; got %#v", v)
	}
	if len(u) != 2 {
		t.Fatalf("with no go2cs root every host-fatal entry is unchecked; got %#v", u)
	}

	// A root with NO committed pages -- a fresh clone or a staging root.
	root := t.TempDir()
	pkg := filepath.Join(root, "src", "core", "some", "pkg")
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "src", "core", "golib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "core", "golib", "golib.csproj"), []byte("<Project/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	v, u = hostFatalMintViolations(pkg, hostFatal("TestA"))
	if len(v) != 0 {
		t.Fatalf("an empty evidence base is not a violation; got %#v", v)
	}
	if len(u) != 1 || !strings.Contains(u[0], "TestA") {
		t.Fatalf("an empty evidence base must report the entry as unchecked; got %#v", u)
	}

	// And the honest silent return: no entry of the class at all, so there is no claim to report.
	if v, u := hostFatalMintViolations(pkg, map[string]testDisclosure{
		"TestX": {Name: "TestX", Class: platformSkipClass},
	}); len(v) != 0 || len(u) != 0 {
		t.Fatalf("a manifest with no host-fatal entry decides nothing and reports nothing; got v=%#v u=%#v", v, u)
	}
}

// THE LAUNDERING GUARD, and it covers the call site rather than a helper. A host-fatal test
// produces no verdict on either side, so it has no status pair to absorb. If one ever REACHES
// matchTerminalStatuses the exclusion did not take -- the test ran -- and reading it as disclosed
// would hide precisely that. It must fall through to a mismatch and be seen.
func TestHostFatalIsRefusedAsAFailureAbsorber(t *testing.T) {
	names := []string{"TestRan"}
	goResults := map[string]string{"TestRan": "pass"}
	csResults := map[string]string{"TestRan": "fail"}
	csOutputs := map[string]string{"TestRan": "the process died: SIGSEGV"}

	// A host-fatal entry whose signature MATCHES the failure text. Any other class would absorb
	// this; host-fatal must not, because its presence here means the withdrawal failed.
	fatal := map[string]testDisclosure{
		"TestRan": {Name: "TestRan", Class: hostFatalClass, Signature: "SIGSEGV", Reason: "r"},
	}
	mismatches, _, disclosed, _ := matchTerminalStatuses(names, goResults, csResults, fatal, csOutputs)
	if len(disclosed) != 0 {
		t.Fatalf("host-fatal must NOT absorb a failure -- reaching this arm means the test RAN and the exclusion failed; disclosed=%#v", disclosed)
	}
	if len(mismatches) != 1 {
		t.Fatalf("a host-fatal test that produced a verdict must surface as a mismatch; mismatches=%#v", mismatches)
	}

	// Control on the SAME inputs: another class with the same signature DOES absorb it, so the
	// refusal above is about the class and not about the fixture.
	other := map[string]testDisclosure{
		"TestRan": {Name: "TestRan", Class: "runtime-capability", Signature: "SIGSEGV", Reason: "r"},
	}
	mismatches, _, disclosed, _ = matchTerminalStatuses(names, goResults, csResults, other, csOutputs)
	if len(disclosed) != 1 || len(mismatches) != 0 {
		t.Fatalf("control: an ordinary class must still absorb this exact fixture; disclosed=%#v mismatches=%#v", disclosed, mismatches)
	}
}

// The signature requirement is class-aware, and getting this wrong is not theoretical: the first
// runtime/debug mint was REJECTED by the loader for an empty signature, so no skip reached either
// command line and the run proceeded exactly as before -- the exclusion silently not taking. A
// host-fatal test has no captured output to pin, so requiring a signature would mean inventing a
// string nothing can match; every other class must still carry one, because the signature is what
// stops a disclosure absorbing a regression beyond the documented divergence.
func TestHostFatalMayOmitItsSignatureAndOtherClassesMayNot(t *testing.T) {
	dir := t.TempDir()
	write := func(class, signature string) error {
		body := `{"schemaVersion":1,"disclosures":[{"name":"T","class":"` + class +
			`","signature":"` + signature + `","reason":"r"}]}`
		if err := os.WriteFile(filepath.Join(dir, testDisclosureFileName), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		_, _, err := readTestDisclosureManifest(dir)
		return err
	}
	if err := write(hostFatalClass, ""); err != nil {
		t.Fatalf("host-fatal must load with no signature -- it has no verdict to pin one against: %v", err)
	}
	if err := write("runtime-capability", ""); err == nil {
		t.Fatal("every other class must still require a signature: it is the guard that stops a disclosure absorbing a regression")
	}
	if err := write(hostFatalClass, ""); err != nil {
		t.Fatalf("re-check after the negative case: %v", err)
	}
}

// THE PLATFORM SCOPE AT MINT. A proof page is ONE platform's record (its totals line names it), and
// an entry scoped away from that platform (testDisclosure.Platforms) withdraws nothing there. So the
// page neither refuses nor clears it: the entry is reported unchecked, naming both platforms. The
// first member is internal/synctest's TestWaitGroupManyBubbles, host-fatal on darwin only (the 1:1
// goroutine-to-thread model meets macOS's thread cap) and recorded pass/pass on the windows page.
// The windows-scoped and unscoped arms keep the refusal, and a page whose platform cannot be read
// keeps it too (fail safe).
func TestHostFatalMintHonoursThePlatformScope(t *testing.T) {
	root := t.TempDir()
	pkg := filepath.Join(root, "src", "core", "internal", "synctest")
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "src", "core", "golib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "core", "golib", "golib.csproj"), []byte("<Project/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	pages := filepath.Join(root, "docs", validationDocsDirName, validationCurrentDirName)
	if err := os.MkdirAll(pages, 0o755); err != nil {
		t.Fatal(err)
	}
	table := "| Test | `go test` | go2cs |\n|---|---|---|\n| `TestWaitGroupManyBubbles` | pass | pass |\n"
	writePage := func(header string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(pages, "internal.synctest.md"), []byte(header+table), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	scoped := func(platforms ...string) map[string]testDisclosure {
		m := hostFatal("TestWaitGroupManyBubbles")
		d := m["TestWaitGroupManyBubbles"]
		d.Platforms = goosScope(platforms)
		m["TestWaitGroupManyBubbles"] = d
		return m
	}

	writePage("**59 matched · 0 disclosed** — Go 1.26.10, `windows/amd64`, converted package\n\n")

	// ALLOWED, UNCHECKED: scoped to darwin, and the page is the windows record.
	v, u := hostFatalMintViolations(pkg, scoped("darwin"))
	if len(v) != 0 {
		t.Fatalf("a darwin-scoped entry must not be refused by the windows page; got %#v", v)
	}
	if len(u) != 1 || !strings.Contains(u[0], "scoped to darwin") || !strings.Contains(u[0], "windows record") {
		t.Fatalf("a darwin-scoped entry must be reported unchecked, naming both platforms; got %#v", u)
	}

	// REFUSED: a scope that includes the page's platform, and no scope at all (every platform).
	for _, m := range []map[string]testDisclosure{scoped("darwin", "windows"), hostFatal("TestWaitGroupManyBubbles")} {
		if v, _ := hostFatalMintViolations(pkg, m); len(v) != 1 || !strings.Contains(v[0], "TestWaitGroupManyBubbles") {
			t.Fatalf("an entry that applies to the page's platform must still be refused; got %#v", v)
		}
	}

	// REFUSED: the page's platform cannot be read, so the scope cannot excuse the entry.
	writePage("")
	if v, _ := hostFatalMintViolations(pkg, scoped("darwin")); len(v) != 1 {
		t.Fatalf("with no readable page platform the refusal must stand; got %#v", v)
	}
}

// A host-fatal test runs on NEITHER side, so it has no verdict row, and the totals line counts
// disclosed-DIVERGENT tests (proofDisclosedNames; the roster banks that count by the 2026-10-26
// ruling). The page must still NAME every withdrawn test with its reason, or the class's "never
// hidden" charter fails on the one surface a reader sees. Measured 2026-11-27 (P5): the
// modernc.org/sqlite page at master 4a56f17a3a read "399 matched · 0 disclosed" and never mentioned
// TestSEHTruncatedShm. The totals line stays as it is: this guard pins both halves.
func TestProofPageNamesHostFatalWithdrawals(t *testing.T) {
	comparison, disclosures := loadProofFixture(t)
	plain := renderValidationProofPage(fixtureProvenance(), comparison, disclosures, nil)

	for name, d := range hostFatal("TestWithdrawnFault") {
		disclosures[name] = d
	}
	page := renderValidationProofPage(fixtureProvenance(), comparison, disclosures, nil)

	totals := func(p string) string {
		for _, line := range strings.Split(p, "\n") {
			if proofTotalsPattern.MatchString(line) {
				return line
			}
		}
		return ""
	}
	if totals(page) == "" || totals(page) != totals(plain) {
		t.Fatalf("a host-fatal entry must not move the totals line (divergent-only, roster ruling 2026-10-26);\n got %q\nwant %q", totals(page), totals(plain))
	}

	if !strings.Contains(page, "\n## Host-fatal tests, withdrawn from both sides\n") {
		t.Error("the page has no section for host-fatal withdrawals")
	}
	if !strings.Contains(page, "- `TestWithdrawnFault` (`host-fatal`) — because TestWithdrawnFault\n") {
		t.Error("the page does not name the withdrawn test with its class and reason")
	}
	if !strings.Contains(page, "1 test is withdrawn from both sides and not counted above; see\n"+
		"[Host-fatal tests, withdrawn from both sides](#host-fatal-tests-withdrawn-from-both-sides).\n") {
		t.Error("the totals paragraph does not point to the withdrawal section's anchor")
	}
	if strings.Contains(plain, "withdrawn from both sides") {
		t.Error("a page with no host-fatal entry gained the withdrawal wording")
	}
}

// The plural pointer and the section's order: two entries added out of order read sorted, under one count.
func TestProofPageNamesHostFatalWithdrawalsSortedAndCounted(t *testing.T) {
	comparison, disclosures := loadProofFixture(t)

	for name, d := range hostFatal("TestZuluFault", "TestAlphaFault") {
		disclosures[name] = d
	}
	page := renderValidationProofPage(fixtureProvenance(), comparison, disclosures, nil)

	if !strings.Contains(page, "2 tests are withdrawn from both sides and not counted above; see\n") {
		t.Error("two host-fatal entries do not read as a plural count")
	}

	alpha := strings.Index(page, "- `TestAlphaFault` (`host-fatal`)")
	zulu := strings.Index(page, "- `TestZuluFault` (`host-fatal`)")
	if alpha < 0 || zulu < 0 || alpha > zulu {
		t.Errorf("the section must list both entries, sorted: TestAlphaFault at %d, TestZuluFault at %d", alpha, zulu)
	}
}

// committedPagesOwedHostFatalSection are the committed proof pages written before the renderer named host-fatal
// tests (8482bd339a). Each picks the section up at its next re-validation on its own platform (COORD ruling a1: no
// hand-edited generated pages; BOARD 2026-11-27). The list may only SHRINK: a page here that already names every
// in-scope host-fatal test fails, so its row is removed the day it is regenerated.
//
// Emptied at train 20's union: i9's 2aec583ca4 re-validated runtime and runtime/pprof on windows at train 19, and both
// pages gained the section.
var committedPagesOwedHostFatalSection = map[string]bool{}

var proofPageHeadingPattern = regexp.MustCompile("(?m)^# `([^`]+)` — validation proof$")

// Never hidden, on the committed pages too (P3 on a42d87b6df): every proof page under docs/validation/current names
// each host-fatal test its row's manifest scopes to the page's platform, in the generated section.
func TestCommittedProofPagesNameTheirHostFatalTests(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}

	pagesDir := filepath.Join(root, "docs", "validation", "current")
	entries, err := os.ReadDir(pagesDir)
	if err != nil {
		t.Fatal(err)
	}

	read, withHostFatal := 0, 0
	stillOwed := map[string]bool{}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
			continue
		}

		data, err := os.ReadFile(filepath.Join(pagesDir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		page := strings.ReplaceAll(string(data), "\r\n", "\n")

		heading := proofPageHeadingPattern.FindStringSubmatch(page)
		platform := proofPagePlatformPattern.FindStringSubmatch(page)
		if heading == nil || platform == nil {
			// A page the guard cannot read is a failure, never a skip: a reworded renderer would otherwise shrink the
			// guard to the pages it still recognises and leave it green.
			t.Errorf("%s: no proof-page heading (%v) or totals line (%v) matches; the renderer and this guard change together", entry.Name(), heading != nil, platform != nil)
			continue
		}
		read++

		importPath, goos := heading[1], platform[1]
		disclosures, _, _, err := loadTestDisclosures(filepath.Join(root, "src", "core", filepath.FromSlash(importPath)), goos)
		if err != nil {
			t.Errorf("%s: its manifest does not load for %s: %v", entry.Name(), goos, err)
			continue
		}

		names := proofHostFatalNames(disclosures)
		if len(names) == 0 {
			continue
		}
		withHostFatal++

		_, section, _ := strings.Cut(page, "\n## Host-fatal tests, withdrawn from both sides\n")
		section, _, _ = strings.Cut(section, "\n## ")

		var missing []string
		for _, name := range names {
			if !strings.Contains(section, "- `"+name+"` (`host-fatal`)") {
				missing = append(missing, name)
			}
		}

		switch {
		case len(missing) > 0 && committedPagesOwedHostFatalSection[importPath]:
			stillOwed[importPath] = true
		case len(missing) > 0:
			t.Errorf("%s (%s) does not name its in-scope host-fatal test(s) %s: regenerate the page", entry.Name(), goos, strings.Join(missing, ", "))
		}
	}

	// The list only shrinks: an entry whose page owes nothing (regenerated, no in-scope host-fatal test, or no page)
	// is removed.
	for importPath := range committedPagesOwedHostFatalSection {
		if !stillOwed[importPath] {
			t.Errorf("committedPagesOwedHostFatalSection names %q, whose committed page owes no host-fatal name: remove it", importPath)
		}
	}

	if read == 0 || withHostFatal == 0 {
		t.Fatalf("read %d proof page(s), %d with an in-scope host-fatal entry: the walk no longer reaches the pages it guards", read, withHostFatal)
	}
}
