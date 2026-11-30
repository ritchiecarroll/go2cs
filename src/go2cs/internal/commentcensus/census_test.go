// census_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The census's own red test. testdata/planted holds one Go file and three C# renderings of it: `good` has Go's
// structure exactly, `bad` and `bad2` each plant a set of known defects (docs/PLAN-comment-and-spacing-parity.md
// §1 and Appendix B). The census must read `good` as clean and name every planted site in the other two,
// exactly once and nothing else. A census that cannot fail on bad or pass on good guards nothing, so this test
// is what makes the converter's parity tests and the corpus ratchet mean anything.

package commentcensus

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func plantedCounts(t *testing.T, rendering string) (map[string]int, *Results) {
	t.Helper()

	pairs := FindPairs("testdata/planted/"+rendering, "testdata/planted/goroot")

	if len(pairs) != 1 {
		t.Fatalf("%s: %d pairs found, want 1 (plant/plant.cs against plant/plant.go)", rendering, len(pairs))
	}

	r := NewResults()

	if err := r.Analyze(pairs[0]); err != nil {
		t.Fatalf("%s: %v", rendering, err)
	}

	// Vacuity: the planted Go file has twelve comment groups; zero would mean nothing was read.
	if r.Groups() != 12 {
		t.Fatalf("%s: %d Go comment groups read, want 12", rendering, r.Groups())
	}

	return r.Counts(), r
}

func checkPlanted(t *testing.T, rendering string, want map[string]int) {
	t.Helper()

	got, r := plantedCounts(t, rendering)

	if !maps.Equal(got, want) {
		for _, k := range slices.Sorted(maps.Keys(got)) {
			if got[k] != want[k] {
				t.Errorf("%s: %s = %d, want %d", rendering, k, got[k], want[k])
			}
		}

		for _, k := range slices.Sorted(maps.Keys(want)) {
			if _, ok := got[k]; !ok {
				t.Errorf("%s: %s not reported, want %d", rendering, k, want[k])
			}
		}

		for _, f := range r.Findings("") {
			t.Logf("%s: %s at %s: %s", rendering, f.Class, f.Where, f.Detail)
		}
	}
}

func TestPlantedGoodIsClean(t *testing.T) {
	checkPlanted(t, "good", map[string]int{})
}

func TestPlantedBadNamesEachSite(t *testing.T) {
	checkPlanted(t, "bad", map[string]int{
		"missed:spec-doc-in-group":                        1, // the doc of C, inside the const group, dropped
		"misplaced:after-open-brace/trailing-to-own-line": 1, // `if x > 1 { // big` moved into the body
		// the row comment `1, // one` hoisted above the declaration: misplaced, and its aligned run broken
		"misplaced:in-composite-literal/trailing-to-own-line": 1,
		"eol:moved-to-own-line":                               1,
		// `A = 1 // first` / `B = 2 // second` aligned by gofmt, ragged in C#: read from both sides
		"eol:misaligned":         1,
		"eol:cs-ragged-run":      1,
		"blank2:member-boundary": 1, // two blank lines before H
		"top:go-blank-cs-none":   1, // the blank line above G dropped
		"group:go-blank-cs-none": 1, // the blank line above C's doc, inside the group, dropped
		"body:go-blank-cs-none":  1, // the blank line before `// second part` dropped
	})
}

func TestPlantedBad2NamesEachSite(t *testing.T) {
	checkPlanted(t, "bad2", map[string]int{
		"misplaced:free-stmt/anchor-differs":      1, // `// second part` moved to another statement
		"misplaced:decl-doc/own-line-to-trailing": 1, // G's doc pulled onto the previous `}`
		"eol:split":                     1, // the aligned A/B run split by a blank line
		"group:go-none-cs-blank":        1, // a blank line inserted inside the const group
		"body:extra:before-close-brace": 1, // a blank line before a closing brace
		"body:extra:unexplained":        1, // an extra blank line inside a body
	})
}

// anchorFindings returns the misplaced and missed findings for testdata/anchor/<rendering>.
func anchorFindings(t *testing.T, rendering string) map[string]int {
	t.Helper()

	pairs := FindPairs("testdata/anchor/"+rendering, "testdata/anchor/goroot")

	if len(pairs) != 1 {
		t.Fatalf("%s: %d pairs found, want 1 (anchor/anchor.cs against anchor/anchor.go)", rendering, len(pairs))
	}

	r := NewResults()

	if err := r.Analyze(pairs[0]); err != nil {
		t.Fatalf("%s: %v", rendering, err)
	}

	// Vacuity: the Go file has four comment groups past its header; fewer would mean they were not read.
	if r.Groups() < 4 {
		t.Fatalf("%s: %d Go comment groups read, want at least 4", rendering, r.Groups())
	}

	got := map[string]int{}

	for k, n := range r.Counts() {
		if strings.HasPrefix(k, "misplaced:") || strings.HasPrefix(k, "missed:") {
			got[k] = n
		}
	}

	if t.Failed() || len(got) > 0 {
		for _, f := range r.Findings("") {
			t.Logf("%s: %s at %s: %s", rendering, f.Class, f.Where, f.Detail)
		}
	}

	return got
}

// The anchor of an own-line comment is the first C# line that translates the Go code after it. The converter
// writes scaffolding ahead of a statement's own translation (a func literal's capture copy, a heap box for an
// escaping local), renames a labeled continue or break to a goto, and closes a struct literal with `)`: none of
// them moves the comment. `good` places each comment where Go has it, behind one of those shapes; `bad` puts one
// above a capture copy that the wrong statement follows, which must still read as misplaced.
func TestAnchorReadsPastConverterScaffolding(t *testing.T) {
	if got := anchorFindings(t, "good"); len(got) != 0 {
		t.Errorf("good: %v, want no misplaced or missed comment", got)
	}

	want := map[string]int{"misplaced:free-stmt/anchor-differs": 1}

	if got := anchorFindings(t, "bad"); !maps.Equal(got, want) {
		t.Errorf("bad: %v, want %v", got, want)
	}
}

// A lazily built package var is declared on one line, `[GoLazy] partial class lazyᴛX { internal static T X = ...`
// (docs/DESIGN-lazy-static-data.md). That line opens with an attribute and its initializer can name a `_package`
// class (`new text.template_package.FuncMap(...)`), yet it is the var's declaration: its doc comment anchors on it,
// it is the declaration the top-level walk maps, and the blank line above it is the var's separation.
func TestLazyHolderLineIsTheDeclaration(t *testing.T) {
	pairs := FindPairs("testdata/lazyholder/good", "testdata/lazyholder/goroot")

	if len(pairs) != 1 {
		t.Fatalf("%d pairs found, want 1 (lh/lh.cs against lh/lh.go)", len(pairs))
	}

	r := NewResults()

	if err := r.Analyze(pairs[0]); err != nil {
		t.Fatal(err)
	}

	// Vacuity: both var docs are read, and all three declarations after the import are mapped and separated as Go
	// separates them.
	if r.Groups() < 2 || r.r.topLevel["same"] != 3 {
		t.Errorf("%d comment groups, %d top-level separations alike; want at least 2 and exactly 3", r.Groups(), r.r.topLevel["same"])
	}

	for k, n := range r.Counts() {
		if n > 0 && (strings.HasPrefix(k, "misplaced:") || strings.HasPrefix(k, "missed:") || strings.HasPrefix(k, "top:")) {
			t.Errorf("%s = %d, want 0", k, n)
		}
	}

	if t.Failed() {
		for _, f := range r.Findings("") {
			t.Logf("%s at %s: %s", f.Class, f.Where, f.Detail)
		}
	}
}

// move2heapFindings reads testdata/move2heap's rendering: the classes a move line could move.
func move2heapFindings(t *testing.T, rendering string) map[string]int {
	t.Helper()

	pairs := FindPairs("testdata/move2heap/"+rendering, "testdata/move2heap/goroot")

	if len(pairs) != 1 {
		t.Fatalf("%s: %d pairs found, want 1 (m2h/m2h.cs against m2h/m2h.go)", rendering, len(pairs))
	}

	r := NewResults()

	if err := r.Analyze(pairs[0]); err != nil {
		t.Fatalf("%s: %v", rendering, err)
	}

	// Vacuity: both functions are read, or no class could move.
	if n := r.r.body["functions"]; n != 2 {
		t.Fatalf("%s: %d function bodies read, want 2", rendering, n)
	}

	got := map[string]int{}

	for k, n := range r.Counts() {
		if n > 0 && (k == "body:extra:unexplained" || k == "body:go-blank-cs-none" || strings.HasPrefix(k, "misplaced:")) {
			got[k] = n
		}
	}

	return got
}

// Go 1.26's `s = move2heap(s)` is part of the statement it precedes (cmd/compile/internal/slice inserts it there),
// and the converter writes it as its own line, `x = move2heap(xᴷ, x);`, ahead of that statement's translation:
// one per variable that escapes there. Like a capture copy or a bare heap box, it is never a statement of Go's, so
// a Go blank line above the statement sits above the move lines, and a comment above the statement sits above
// them too. `good` is the converter's emission: a blank before a two-slice return, and a comment before a range
// over a moved slice whose first identifier the move line does not carry. `bad` drops that blank and puts the
// comment above the wrong statement, which must still read as a missing blank and a misplaced comment.
func TestMove2heapLinesAreTheStatementsLowering(t *testing.T) {
	if got := move2heapFindings(t, "good"); len(got) != 0 {
		t.Errorf("good: %v, want no defect", got)
	}

	want := map[string]int{"body:go-blank-cs-none": 1, "misplaced:free-stmt/anchor-differs": 1}

	if got := move2heapFindings(t, "bad"); !maps.Equal(got, want) {
		t.Errorf("bad: %v, want %v", got, want)
	}
}

// rangeFuncFindings reads testdata/rangefunc's rendering: the classes a converted range-over-func loop could move.
func rangeFuncFindings(t *testing.T, rendering string) map[string]int {
	t.Helper()

	pairs := FindPairs("testdata/rangefunc/"+rendering, "testdata/rangefunc/goroot")

	if len(pairs) != 1 {
		t.Fatalf("%s: %d pairs found, want 1 (rfl/rfl.cs against rfl/rfl.go)", rendering, len(pairs))
	}

	r := NewResults()

	if err := r.Analyze(pairs[0]); err != nil {
		t.Fatalf("%s: %v", rendering, err)
	}

	// Vacuity: all three functions are read, or no class could move.
	if n := r.r.body["functions"]; n != 3 {
		t.Fatalf("%s: %d function bodies read, want 3", rendering, n)
	}

	got := map[string]int{}

	for k, n := range r.Counts() {
		if n > 0 && (strings.HasPrefix(k, "body:extra:") || strings.HasPrefix(k, "body:go-blank-") || strings.HasPrefix(k, "misplaced:")) {
			got[k] = n
		}
	}

	return got
}

// A range-over-func loop converts to a call of its iterator (src/go2cs/rangeFuncLowering.go), and the converter
// writes the loop's own lines ahead of that call: the range expression evaluated once (`var seqᴛ1 = f(x);`), the
// loop's state (`var rangeᴛ1 = new golib.RangeFuncState();`) and, where the body returns, `nint nextᴛ1 = default;`.
// The capture copies of the body follow them. None is a statement of Go's, and the Go loop's identifiers are split
// between the `seqᴛ` line (the range expression) and the call (the loop's variables). `good` is the converter's
// emission: a comment above a loop over a name, a blank line above a loop over a call, and a loop that is the first
// statement under the prelude's separator. `bad` puts the comment above the wrong statement and drops the blank
// line, which must still read as a misplaced comment and a missing blank.
func TestRangeFuncLinesAreTheLoopsLowering(t *testing.T) {
	if got := rangeFuncFindings(t, "good"); len(got) != 0 {
		t.Errorf("good: %v, want no defect", got)
	}

	want := map[string]int{"body:go-blank-cs-none": 1, "misplaced:free-stmt/anchor-differs": 1}

	if got := rangeFuncFindings(t, "bad"); !maps.Equal(got, want) {
		t.Errorf("bad: %v, want %v", got, want)
	}
}

// The converter spells a golib intrinsic it calls with its class, `builtin.move2heap(xᴷ, x)`, `= builtin.GoZero<T>()`
// and `= builtin.nonnil(ref x)`, so that no Go declaration can capture the call; files converted before that carry the
// bare name. Both spellings are the converter's own lines. The move2heap renderings, re-spelled with the class, must
// read exactly as the bare ones do, and the prelude pattern takes both spellings of its two intrinsic lines. Red
// before golibQualifier: the re-spelled `good` read an unexplained blank, a missing blank and a misplaced comment, and
// the drift regen of master 317b273e58 moved four corpus classes (-8, +10, +2, +3) in 8 files where no comment or
// blank line had moved (docs/phase4/DATA-master-drift-317b273e58.md).
func TestIntrinsicLinesReadWithTheBuiltinQualifier(t *testing.T) {
	for _, rendering := range []string{"good", "bad"} {
		src, err := os.ReadFile(filepath.Join("testdata", "move2heap", rendering, "m2h", "m2h.cs"))
		if err != nil {
			t.Fatal(err)
		}

		qualified := strings.ReplaceAll(string(src), "= move2heap(", "= builtin.move2heap(")

		if qualified == string(src) {
			t.Fatalf("%s: the rendering holds no move2heap line to re-spell", rendering)
		}

		dir := t.TempDir()
		csFile := filepath.Join(dir, "m2h.cs")

		if err := os.WriteFile(csFile, []byte(qualified), 0o644); err != nil {
			t.Fatal(err)
		}

		bare, spelled := NewResults(), NewResults()

		if err := bare.AnalyzeFiles(filepath.Join("testdata", "move2heap", "goroot", "src", "m2h", "m2h.go"), filepath.Join("testdata", "move2heap", rendering, "m2h", "m2h.cs"), "m2h"); err != nil {
			t.Fatal(err)
		}

		if err := spelled.AnalyzeFiles(filepath.Join("testdata", "move2heap", "goroot", "src", "m2h", "m2h.go"), csFile, "m2h"); err != nil {
			t.Fatal(err)
		}

		if !maps.Equal(bare.Counts(), spelled.Counts()) {
			t.Errorf("%s: with builtin. the census reads %v, want what the bare spelling reads, %v", rendering, spelled.Counts(), bare.Counts())
		}
	}

	for _, line := range []string{
		"    var x = GoZero<nint>();", "    var x = builtin.GoZero<nint>();",
		"    var x = nonnil(ref q);", "    var x = builtin.nonnil(ref q);",
	} {
		if !preludeRe.MatchString(line) {
			t.Errorf("preludeRe does not read %q as a prelude line", line)
		}
	}
}

// preludeBlanks reads testdata/prelude's rendering: its body blank-line classes, and the separators read.
func preludeBlanks(t *testing.T, rendering string) (map[string]int, int) {
	t.Helper()

	pairs := FindPairs("testdata/prelude/"+rendering, "testdata/prelude/goroot")

	if len(pairs) != 1 {
		t.Fatalf("%s: %d pairs found, want 1 (prelude/prelude.cs against prelude/prelude.go)", rendering, len(pairs))
	}

	r := NewResults()

	if err := r.Analyze(pairs[0]); err != nil {
		t.Fatalf("%s: %v", rendering, err)
	}

	// Vacuity: the twelve functions are read, or no class could move.
	if n := r.r.body["functions"]; n != 12 {
		t.Fatalf("%s: %d function bodies read, want 12", rendering, n)
	}

	got := map[string]int{}

	for k, n := range r.Counts() {
		if strings.HasPrefix(k, "body:") {
			got[k] = n
		}
	}

	return got, r.r.body["prelude-separator"]
}

// The converter sets its prelude (named-result locals, variadic slices, array clones, heap boxes) apart from the
// Go body by exactly one blank line: the owner's decision 2, so that blank line is not a defect. `good` is the
// converter's emission; `bad` puts the blank line inside the prelude in four functions, as the converter did
// before, and two blank lines after the prelude in a fifth. `first` opens with a Go statement that reads like
// a prelude line (`var z int`), followed by Go's own blank line: only the blank line above it is the separator.
// `grow` opens with `buf := make([]int, len(xs))`, which the translation spells `var buf = new slice<nint>(...)`:
// Go's builtin `make` never appears on the C# line, so the identifier test must not require it. `opens` opens
// with a comment and then Go's blank line; `bad` drops that blank, as the converter does, and the census must
// report it rather than credit the prelude's separator above the comment as Go's blank. `regrow` has a Go blank
// line before `more := make(...)`: the line that places it must not require `make` either, or the blank reads
// unmapped in `good` and is never reported missing in `bad`. `boxed` has a Go blank line before an escaping
// local, whose translation is a heap box and then its assignment: the blank sits above the box, so the line that
// places it walks back over the box as it does over a comment. `boxedVar` (G's planted pair) has an escaping
// `var q int`, a box WITH an initializer and so a whole statement: `bad` drops the blank after it, and the walk
// must stop at the box rather than credit the blank above it to the line below. `grouped` has a Go blank before
// a `const (` group, which holds no identifier: the group's first spec places it. `scoped` has one before
// `if m := twice(n); …`, which the translation wraps in a scope block and whose `m` it renames `mΔ1`: the
// initializer's other identifiers place it, and the walk crosses the scope's `{`.
func TestPreludeSeparatorIsNotADefect(t *testing.T) {
	if got, separators := preludeBlanks(t, "good"); len(got) != 0 || separators != 7 {
		t.Errorf("good: %v and %d separators, want no body class and 7 separators", got, separators)
	}

	want := map[string]int{"body:extra:after-named-result-locals": 4, "body:extra:after-param-prelude": 1, "body:go-blank-cs-none": 6}

	// `bad` keeps regrow's prelude separator: only the blank before its make line is dropped.
	if got, separators := preludeBlanks(t, "bad"); !maps.Equal(got, want) || separators != 1 {
		t.Errorf("bad: %v and %d separators, want %v and 1 separator", got, separators, want)
	}
}

// A blank import emits no `using`: the converter notes it, and when the spec has a Go trailing comment the note is a
// block comment with Go's comment after it on the same line (seat #43, item 3):
// `/* blank import: unsafe_package (...) */ // for linkname`. That line's code part is only the converter's note, and
// the comment is still trailing its import, so it reads as a trailing comment where it is and is not counted as moved
// to its own line. Controls: the same comment alone on a line still reads moved, and the old fused `//` note, whose one
// comment holds Go's text inside it, still reads missed.
func TestCommentAfterAConverterNoteIsTrailing(t *testing.T) {
	const goSrc = "package p\n\nimport (\n\t\"fmt\"\n\t_ \"unsafe\" // for linkname\n)\n\nfunc F() { fmt.Println() }\n"
	const note = "blank import: unsafe_package (side effects only; no using emitted — a `using _` alias hijacks C# discards)"

	for _, c := range []struct {
		name, line string
		want       string // the one finding the rendering must produce, or "" for none
	}{
		{"note then comment", "/* " + note + " */ // for linkname", ""},
		{"comment on its own line", "// for linkname", "misplaced:trailing-spec/trailing-to-own-line"},
		{"comment fused into the note", "// " + note + " // for linkname", "missed:trailing-spec"},
	} {
		dir := t.TempDir()
		goFile, csFile := dir+"/p.go", dir+"/p.cs"
		csSrc := "namespace go;\n\nusing fmt = fmt_package;\n" + c.line + "\n\npartial class p_package {\n\npublic static void F() {\n    fmt.Println();\n}\n\n} // end p_package\n"

		if err := os.WriteFile(goFile, []byte(goSrc), 0o644); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(csFile, []byte(csSrc), 0o644); err != nil {
			t.Fatal(err)
		}

		r := NewResults()

		if err := r.AnalyzeFiles(goFile, csFile, "p/p"); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}

		got := map[string]int{}

		for k, n := range r.Counts() {
			if strings.HasPrefix(k, "missed:") || strings.HasPrefix(k, "partial:") || strings.HasPrefix(k, "misplaced:") {
				got[k] = n
			}
		}

		want := map[string]int{}

		if c.want != "" {
			want[c.want] = 1
		}

		if !maps.Equal(got, want) {
			t.Errorf("%s: %v, want %v", c.name, got, want)
		}
	}
}

// A `_package` name marks a line as not a member's declaration only when the line declares the package class itself.
// A member can name a package class anywhere else on its declaration line: in a one-line body
// (`{ return AreEqual(err, context_package.DeadlineExceeded); }`, net/http's timeoutError.Is) or in its signature
// (`global::go.context_package.Context`). Both are the declarations the top-level walk maps; the package class's own
// lines, in each form the corpus writes them, are not.
func TestPackageNameInAMemberLineIsTheDeclaration(t *testing.T) {
	for line, want := range map[string]bool{
		"internal static bool Is(this ref timeoutError e, error err) { return AreEqual(err, context_package.DeadlineExceeded); }": true,
		"public static global::go.context_package.Context Background() {":                                                         true,
		"partial class p_package {":                         false,
		"public static partial class p_package":             false,
		"public static unsafe partial class unsafe_package": false,
		"unsafe partial class unsafe_package  {":            false,
	} {
		if got := isCSDecl(&csFile{codeText: []string{line}}, 1); got != want {
			t.Errorf("isCSDecl(%q) = %v, want %v", line, got, want)
		}
	}

	const goSrc = "package p\n\nimport \"context\"\n\ntype timeoutError struct{}\n\n" +
		"func (e *timeoutError) Is(err error) bool { return err == context.DeadlineExceeded }\n\n" +
		"func Background() context.Context { return context.Background() }\n\nfunc F() {}\n"
	const csSrc = "namespace go;\n\nusing context = context_package;\n\npartial class p_package {\n\n" +
		"[GoType] partial struct timeoutError {\n}\n\n" +
		"internal static bool Is(this ref timeoutError e, error err) { return AreEqual(err, context_package.DeadlineExceeded); }\n\n" +
		"public static global::go.context_package.Context Background() {\n    return context.Background();\n}\n\n" +
		"public static void F() {\n}\n\n} // end p_package\n"

	dir := t.TempDir()
	goFile, csFile := dir+"/p.go", dir+"/p.cs"

	if err := os.WriteFile(goFile, []byte(goSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(csFile, []byte(csSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	r := NewResults()

	if err := r.AnalyzeFiles(goFile, csFile, "p/p"); err != nil {
		t.Fatal(err)
	}

	// Vacuity: the four declarations after the import are all mapped and separated as Go separates them.
	if n := r.r.topLevel["same"]; n != 4 {
		t.Errorf("%d top-level separations alike, want 4", n)
	}

	for k, n := range r.Counts() {
		if n > 0 && strings.HasPrefix(k, "top:") {
			t.Errorf("%s = %d, want 0", k, n)
		}
	}

	if t.Failed() {
		for _, f := range r.Findings("") {
			t.Logf("%s at %s: %s", f.Class, f.Where, f.Detail)
		}
	}
}

// The census leaves out a hand-owned file, and a file is hand-owned when it carries the attribute
// `[module: GoManualConversion]` (or `[module: go.GoManualConversion]`) on a line of its own, the predicate
// repoguard's hand-own guards use. A converted file can MENTION the marker without carrying it: the
// placeholder go2cs writes for a displaced func names it in a comment. Such a file is converted output and is
// in the census. Fixtures: the placeholder (in), the marker as a string in code (in), the attribute bare,
// qualified and indented (out).
func TestHandOwnIsTheAttributeLineNotAMention(t *testing.T) {
	const placeholder = "// go2cs generated this placeholder — func boolToUint8 is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])"

	files := map[string]string{
		"placeholder": "namespace go;\n\n" + placeholder + "\n\npartial class p_package {\n} // end p_package\n",
		"instring":    "namespace go;\n\npartial class p_package {\n\nstatic readonly @string marker = \"[module: GoManualConversion]\";\n\n} // end p_package\n",
		"handown":     "[module: GoManualConversion]\n\nnamespace go;\n\npartial class p_package {\n} // end p_package\n",
		"qualified":   "[module: go.GoManualConversion]\n\nnamespace go;\n\npartial class p_package {\n} // end p_package\n",
		"indented":    "  [module:  GoManualConversion]\n\nnamespace go;\n\npartial class p_package {\n} // end p_package\n",
	}
	want := []string{"instring", "placeholder"}

	core, goroot := t.TempDir(), t.TempDir()

	if err := os.MkdirAll(core+"/p", 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(goroot+"/src/p", 0o755); err != nil {
		t.Fatal(err)
	}

	for base, cs := range files {
		if err := os.WriteFile(core+"/p/"+base+".cs", []byte(cs), 0o644); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(goroot+"/src/p/"+base+".go", []byte("package p\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var got []string

	for _, p := range FindPairs(core, goroot) {
		got = append(got, p.Base)
	}

	if !slices.Equal(got, want) {
		t.Errorf("paired %v, want %v (a mention of GoManualConversion is not the attribute)", got, want)
	}
}

// A package's sources sit in its directory and in its layout key folders: `<goos>`, `<goarch>` and
// `<goos>-<goarch>` for each target of the universe. The census reads a file from every one of them, once, and a
// folder with a project file of its own is a package however it is named. Fixture: package p with a.cs in amd64/
// and linux-arm64/, b.cs in linux-arm64/ alone, c.cs in linux-amd64/ and darwin/ and d.cs in windows/, linux-amd64/
// and darwin/; and package p/linux, a real package named for a GOOS, with e.cs.
func TestFindPairsReadsEveryLayoutKeyFolder(t *testing.T) {
	const cs = "namespace go;\n\npartial class p_package {\n} // end p_package\n"

	core, goroot := t.TempDir(), t.TempDir()

	write := func(path string, text string) {
		t.Helper()

		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write(filepath.Join(core, "p", "p.csproj"), "<Project />\n")
	write(filepath.Join(core, "p", "linux", "linux.csproj"), "<Project />\n")

	for _, rel := range []string{
		"p/amd64/a.cs", "p/linux-arm64/a.cs", "p/linux-arm64/b.cs", "p/linux-amd64/c.cs", "p/darwin/c.cs",
		"p/windows/d.cs", "p/linux-amd64/d.cs", "p/darwin/d.cs", "p/linux/e.cs",
	} {
		write(filepath.Join(core, filepath.FromSlash(rel)), cs)
	}

	for _, rel := range []string{"p/a.go", "p/b.go", "p/c.go", "p/d.go", "p/linux/e.go"} {
		write(filepath.Join(goroot, "src", filepath.FromSlash(rel)), "package p\n")
	}

	want := []string{"p/a from amd64", "p/b from linux-arm64", "p/c from linux-amd64", "p/d from windows", "p/linux/e from "}

	var got []string

	for _, p := range FindPairs(core, goroot) {
		got = append(got, filepath.ToSlash(p.Pkg)+"/"+p.Base+" from "+p.Flavor)
	}

	if !slices.Equal(got, want) {
		t.Errorf("paired %q, want %q (one reading per file, from the first key folder that holds it)", got, want)
	}
}

// The key folders follow from the universe, which is the converter's: a target the layout gains and this list does
// not would read here as files the census no longer sees.
func TestLayoutUniverseIsTheConvertersUniverse(t *testing.T) {
	lattice, err := os.ReadFile(filepath.Join("..", "..", "platformLattice.go"))

	if err != nil {
		t.Fatalf("reading the converter's universe: %v", err)
	}

	declared := regexp.MustCompile(`(?m)^var platformUniverse = \[\]string\{(.*)\}\r?$`).FindSubmatch(lattice)

	if want := `"` + strings.Join(layoutUniverse, `", "`) + `"`; declared == nil {
		t.Error("src/go2cs/platformLattice.go no longer declares platformUniverse on one line; layoutUniverse has nothing to be held to")
	} else if string(declared[1]) != want {
		t.Errorf("src/go2cs/platformLattice.go declares platformUniverse {%s} and layoutUniverse is {%s}; they change together", declared[1], want)
	}
}

// unsafeDoorBlanks reads one Go file and one C# rendering of it, written to a temporary folder, and returns the
// body's blank-line classes.
func unsafeDoorBlanks(t *testing.T, goSrc, csSrc string) map[string]int {
	t.Helper()

	dir := t.TempDir()
	goFile, csFile := dir+"/p.go", dir+"/p.cs"

	if err := os.WriteFile(goFile, []byte(goSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(csFile, []byte(csSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	r := NewResults()

	if err := r.AnalyzeFiles(goFile, csFile, "p/p"); err != nil {
		t.Fatal(err)
	}

	// Vacuity: the four functions are read, or no class could move.
	if n := r.r.body["functions"]; n != 4 {
		t.Fatalf("%d function bodies read, want 4", n)
	}

	got := map[string]int{}

	for k, n := range r.Counts() {
		if strings.HasPrefix(k, "body:") {
			got[k] = n
		}
	}

	return got
}

// The converter writes Go's pointer arithmetic through the unsafe doors: `unsafe.Pointer(uintptr(p) + n)` is
// `@unsafe.Add(p, n)`, and `uintptr(unsafe.Pointer(&r))` is `(uintptr)Ꮡr`. Neither C# line spells `Pointer` or
// `uintptr`, so a Go line holding `unsafe.Pointer(` does not require `Pointer` on its C# line, nor `uintptr` when it
// also holds `uintptr(`. `door` has a Go blank line before such a return: it maps, and `bad`, which drops it, reports
// it missing. `gc` opens with such a line after the prelude's heap box: the blank line between them is the prelude's
// separator. `plain` is the control: its line holds `uintptr(` without `unsafe.Pointer(`, so `uintptr` is still
// required, and its blank line stays unmapped against a translation that does not spell it (its C# blank line then
// reads unexplained). `twin` is runtime/sema.go's dequeue: a blank line sits between two `if` lines that differ only
// in their operator, so without their conversions both hold the same identifiers. The blank belongs to the second,
// and the first one's translation must not take it: `good` keeps the blank and reads clean, `bad` drops it and
// reports it there.
func TestUnsafeDoorLinesAnchorWithoutTheirConversions(t *testing.T) {
	const goSrc = "package p\n\nimport \"unsafe\"\n\n" +
		"func door(data unsafe.Pointer, off uintptr) unsafe.Pointer {\n\tn := off * 2\n\n\treturn unsafe.Pointer(uintptr(data) + n)\n}\n\n" +
		"func gc(r int) uintptr {\n\tptr := uintptr(unsafe.Pointer(&r))\n\treturn ptr\n}\n\n" +
		"func plain(n int) uintptr {\n\tm := n * 2\n\n\tx := uintptr(m) + 1\n\treturn x\n}\n\n" +
		"func twin(addr *uint32, s *uint32) int {\n\tfor ; s != nil; s = nil {\n\t\tif uintptr(unsafe.Pointer(addr)) == uintptr(unsafe.Pointer(s)) {\n\t\t\treturn 0\n\t\t}\n\n" +
		"\t\tif uintptr(unsafe.Pointer(addr)) < uintptr(unsafe.Pointer(s)) {\n\t\t\treturn 1\n\t\t}\n\t}\n\treturn 2\n}\n"

	render := func(doorBlank, twinBlank string) string {
		return "namespace go;\n\nusing @unsafe = unsafe_package;\n\npartial class p_package {\n\n" +
			"public static @unsafe.Pointer door(@unsafe.Pointer data, uintptr off) {\n    var n = off * 2;\n" + doorBlank +
			"    return @unsafe.Add(data, n);\n}\n\n" +
			"public static uintptr gc(nint rʗp) {\n    ref var r = ref heap(rʗp, out var Ꮡr);\n\n    var ptr = (uintptr)Ꮡr;\n    return ptr;\n}\n\n" +
			"public static uintptr plain(nint n) {\n    var m = n * 2;\n\n    var x = m + 1;\n    return x;\n}\n\n" +
			"public static nint twin(ж<uint32> addr, ж<uint32> s) {\n    for (; s != nil; s = nil) {\n        if ((uintptr)addr == (uintptr)s) {\n            return 0;\n        }\n" + twinBlank +
			"        if ((uintptr)addr < (uintptr)s) {\n            return 1;\n        }\n    }\n    return 2;\n}\n\n} // end p_package\n"
	}

	if got, want := unsafeDoorBlanks(t, goSrc, render("\n", "\n")), map[string]int{"body:go-blank-unmapped": 1, "body:extra:unexplained": 1}; !maps.Equal(got, want) {
		t.Errorf("good: %v, want %v", got, want)
	}

	if got, want := unsafeDoorBlanks(t, goSrc, render("", "")), map[string]int{"body:go-blank-cs-none": 2, "body:go-blank-unmapped": 1, "body:extra:unexplained": 1}; !maps.Equal(got, want) {
		t.Errorf("bad: %v, want %v", got, want)
	}
}
