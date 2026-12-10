// aotGenericConstruction_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// WHAT THIS WATCHES (COORD dispatch AOT-GENERIC-CONSTRUCTION-GUARD, 2026-12-09; H).
//
// Native AOT compiles every generic instantiation ahead of time. A run-time construction (MakeGenericType,
// MakeGenericMethod, CreateDelegate, Array.CreateInstance, MakeArrayType) whose instantiation the compiler never saw
// has no native code, and the program dies where Go works: i9's AOT probes found two such showstoppers on
// 2026-12-09. golib builds with EnableAotAnalyzer, and every golib site carries a classified suppression. The packages
// under src/core are converter-emitted projects with NO analyzer, so a new site there lands silently. This guard is
// that analyzer's rule applied by text.
//
// The rule: every such call in CODE in a .cs file under src/core outside golib carries a classification marker on its
// line or on the line above. A marker on a line that holds a call covers the NEXT line only when that line's code does
// not end in `;` (the call continues there, as TestFlagBridge's two-line CreateDelegate does); a trailing marker on a
// complete statement never silently covers a different call below it (P3's review, 2026-12-09):
//
//	// AOT-CONSTRUCT: <class> -- <why, with its evidence>
//
// where <class> is one of
//
//	closed-set          the instantiations are spelled in source, or the argument is drawn from a closed set the
//	                    runtime carries;
//	guarded             an IsDynamicCodeSupported refusal or a try fallback stands between AOT and the call;
//	reference-only      every type argument is a reference type, which shares canonical code;
//	type-only           the call constructs a System.Type and nothing at the site runs code over that instantiation
//	                    (a later use that does is its own site, with its own class; COORD's ruling, 2026-12-09);
//	KnownIssues: <id>   a disclosed AOT limitation; <id> is an explicit {#id} anchor in docs/KnownIssues.md.
//
// A site that cannot be classified honestly is a FINDING, posted and not marked. Until it is ruled it sits in
// aotConstructionPending with its owner, as do the sites another seat is removing. A pending row that answers no line,
// or answers a line that is also marked, fails, so the list only shrinks. A marker that covers no call fails too, so a
// marker cannot outlive its site.
//
// The population is every tracked .cs under src/core outside golib, not only the hand-owned files: at 85f14bbaf4 the
// two are the same 8 files, and the wider scope also catches a construction a converter emission ever produces.
// Excluded by design: Activator.CreateInstance (IL2072, a trim warning, not IL3050), MakeByRefType and
// MakePointerType (a type, no code), and the generic Marshal.SizeOf<T>() (closed at compile time).
//
// The predicate also takes the other non-generic [RequiresDynamicCode] spellings: Enum.GetValues(Type),
// Marshal.GetDelegateForFunctionPointer(IntPtr, Type), and Marshal.PtrToStructure / DestroyStructure / StructureToPtr
// (P3's review). Their explicit generic forms (`GetValues<T>(`, `PtrToStructure<T>(`) are spelled differently and stay
// silent. An INFERRED generic call reads exactly like the non-generic one -- `Marshal.StructureToPtr(si, p, false)` over
// a struct local binds StructureToPtr<T> -- so it is matched too, and its marker says which overload binds.

// aotConstructionCall matches a construction call in code (comments and strings removed first).
var aotConstructionCall = regexp.MustCompile(`\b(?:MakeGenericType|MakeGenericMethod|CreateDelegate|MakeArrayType|GetFunctionPointerForDelegate)\b|\bArray\.CreateInstance\b|\bMarshal\.SizeOf\s*\(|\bEnum\.GetValues\s*\(|\bGetDelegateForFunctionPointer\s*\(|\b(?:PtrToStructure|DestroyStructure|StructureToPtr)\s*\(`)

// aotConstructionMarkerAny finds a marker attempt; aotConstructionMarker parses a well-formed one.
var aotConstructionMarkerAny = regexp.MustCompile(`//.*\bAOT-CONSTRUCT\b`)
var aotConstructionMarker = regexp.MustCompile(`//\s*AOT-CONSTRUCT:\s*(closed-set|guarded|reference-only|type-only|KnownIssues:\s*([A-Za-z0-9_-]+))\s+--\s+\S`)

// knownIssuesAnchor is an explicit heading anchor in docs/KnownIssues.md.
var knownIssuesAnchor = regexp.MustCompile(`\{#([A-Za-z0-9_-]+)\}`)

// aotConstructionPending is "path under src/core: the line, trimmed" -> who owns it and why it is not marked yet.
var aotConstructionPending = map[string]string{
	"reflect/deepequal_impl.cs: isGoBitwiseEqualElement(elemType) ? typeof(bitwiseSpanEquality<>).MakeGenericType(elemType)":     "P5 AOT-DEEPEQUAL (claude/p5-aot-deepequal) removes it",
	"reflect/deepequal_impl.cs: : isGoOperatorEqualElement(elemType) ? typeof(operatorSpanEquality<>).MakeGenericType(elemType)": "P5 AOT-DEEPEQUAL (claude/p5-aot-deepequal) removes it",
	"reflect/deepequal_impl.cs: .MakeGenericMethod(elemType, spanEquality).CreateDelegate<Func<object, object, bool>>();":        "P5 AOT-DEEPEQUAL (claude/p5-aot-deepequal) removes it",
	"reflect/value_impl.cs: .MakeGenericMethod(et).CreateDelegate<System.Func<uintptr, nint, object>>())(addr, n);":              "P5 AOT-SLICEAT (claude/p5-aot-sliceat): reflect.SliceAt",
	"reflect/value_impl.cs: return makeTypedValue(box, typeof(ж<>).MakeGenericType(st), dims, default, chanDir);":                "P6 AOT-TYPEOPS (claude/p6-aot-typeops) and P5's KnownIssues line: reflect.New",
	"runtime/arena_impl.cs: .MakeGenericMethod(elem).CreateDelegate<Func<object, object?>>())(value);":                           "unreachable in shipped builds (arena experiment off: GOEXPERIMENT=arenas; no `arena` package ships). COORD ruling 2026-12-09: no fix and no KnownIssues line; if arenas ever ship, this row names the site",
}

// aotConstructionFindings scans files (path under src/core -> text) against the KnownIssues anchors and the pending
// list, and returns one finding per unmarked call, malformed marker, unknown anchor, orphan marker and stale pending
// row, plus the number of files scanned and of call lines seen.
func aotConstructionFindings(files map[string]string, anchors map[string]bool, pending map[string]string) (findings []string, scanned, calls int) {
	answered := map[string]bool{}

	for _, rel := range sortedKeys(files) {
		scanned++
		lines := strings.Split(strings.ReplaceAll(files[rel], "\r\n", "\n"), "\n")
		isCall := make([]bool, len(lines))

		// continues[i]: line i runs on into line i+1 -- its code, comments stripped, is empty (a comment-only line) or
		// does not end in `;`. A trailing marker on a complete statement, call or not, covers that statement alone.
		continues := make([]bool, len(lines))
		inBlock := false

		for i, line := range lines {
			code := handOwnCodeOf(line, &inBlock)
			isCall[i] = aotConstructionCall.MatchString(code)
			continues[i] = !strings.HasSuffix(strings.TrimSpace(code), ";")
		}

		// marked[i]: a well-formed marker on line i covers line i, and line i+1 when continues[i].
		marked := make([]bool, len(lines))

		for i, line := range lines {
			if !aotConstructionMarkerAny.MatchString(line) {
				continue
			}

			m := aotConstructionMarker.FindStringSubmatch(line)

			if m == nil {
				findings = append(findings, fmt.Sprintf("AOT-CONSTRUCT MARKER MALFORMED: src/core/%s:%d: want `// AOT-CONSTRUCT: <closed-set|guarded|"+
					"reference-only|type-only|KnownIssues: <id>> -- <why>`: %s", rel, i+1, strings.TrimSpace(line)))
				continue
			}

			if m[2] != "" && !anchors[m[2]] {
				findings = append(findings, fmt.Sprintf("AOT-CONSTRUCT MARKER NAMES NO KNOWN ISSUE: src/core/%s:%d: docs/KnownIssues.md has no {#%s} anchor",
					rel, i+1, m[2]))
				continue
			}

			if !isCall[i] && (i+1 >= len(lines) || !isCall[i+1] || !continues[i]) {
				findings = append(findings, fmt.Sprintf("AOT-CONSTRUCT MARKER COVERS NO CALL: src/core/%s:%d: a marker belongs on its call's line or the "+
					"line above; remove it or move it: %s", rel, i+1, strings.TrimSpace(line)))
				continue
			}

			marked[i] = true
		}

		for i := range lines {
			if !isCall[i] {
				continue
			}

			calls++
			covered := marked[i] || (i > 0 && marked[i-1] && continues[i-1])
			key := rel + ": " + strings.TrimSpace(lines[i])

			if _, ok := pending[key]; ok {
				answered[key] = true

				if covered {
					findings = append(findings, fmt.Sprintf("aotConstructionPending row answers a MARKED line: remove the row: %s", key))
				}

				continue
			}

			if !covered {
				findings = append(findings, fmt.Sprintf("UNCLASSIFIED AOT CONSTRUCTION: src/core/%s:%d builds a generic instantiation (or an array, "+
					"delegate or marshalled size) at run time, which Native AOT cannot compile unless it saw it. Read the site and mark it "+
					"`// AOT-CONSTRUCT: <closed-set|guarded|reference-only|type-only|KnownIssues: <id>> -- <why>` on its line or the line "+
					"above; a site with no honest class is a finding, not a marker: %s", rel, i+1, strings.TrimSpace(lines[i])))
			}
		}
	}

	for _, key := range sortedKeys(pending) {
		if !answered[key] {
			findings = append(findings, fmt.Sprintf("aotConstructionPending row answers no line: remove it: %s", key))
		}
	}

	return findings, scanned, calls
}

// knownIssuesAnchors reads the explicit {#id} anchors of docs/KnownIssues.md.
func knownIssuesAnchors(t *testing.T, root string) map[string]bool {
	raw, err := os.ReadFile(filepath.Join(root, "docs", "KnownIssues.md"))

	if err != nil {
		t.Fatal(err)
	}

	anchors := map[string]bool{}

	for _, m := range knownIssuesAnchor.FindAllStringSubmatch(string(raw), -1) {
		anchors[m[1]] = true
	}

	if len(anchors) < 10 {
		t.Fatalf("docs/KnownIssues.md yields %d {#id} anchors, too few: the anchor reader is not seeing them", len(anchors))
	}

	return anchors
}

// TestAotGenericConstructionClassified is the guard.
func TestAotGenericConstructionClassified(t *testing.T) {
	root := repoRootFromPackageDir(t)
	tracked := gitTrackedFiles(t, root)

	if len(tracked) < 1000 {
		t.Fatalf("git ls-files returned %d paths, too few to be this repository; a guard that scans nothing passes everything", len(tracked))
	}

	files := map[string]string{}

	for _, rel := range tracked {
		if !strings.HasPrefix(rel, "src/core/") || !strings.HasSuffix(rel, ".cs") || strings.HasPrefix(rel, "src/core/golib/") {
			continue
		}

		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))

		if err != nil {
			t.Fatal(err)
		}

		files[strings.TrimPrefix(rel, "src/core/")] = string(raw)
	}

	findings, scanned, calls := aotConstructionFindings(files, knownIssuesAnchors(t, root), aotConstructionPending)

	// Liveness: src/core outside golib is thousands of files and, at 85f14bbaf4, 25 call lines; an empty scan or a
	// matcher that stopped matching passes everything.
	if scanned < 2000 {
		t.Fatalf("scanned %d files under src/core, too few: the walk is not reaching the corpus", scanned)
	}

	if calls < 10 {
		t.Fatalf("saw %d construction call lines, too few: the call matcher is not seeing them", calls)
	}

	for _, finding := range findings {
		t.Error(finding)
	}
}

// TestAotGenericConstructionFires is the control: the same scanner over planted files, one axis per arm.
func TestAotGenericConstructionFires(t *testing.T) {
	const call = "        var t = typeof(slice<>).MakeGenericType(e);\n"
	const twoLine = "        var d = Delegate.CreateDelegate(a,\n            m.MakeGenericMethod(e));\n"

	files := map[string]string{
		"a/unmarked.cs":      call,                                                                                           // fires
		"a/sameline.cs":      "        var t = typeof(slice<>).MakeGenericType(e); // AOT-CONSTRUCT: type-only -- planted\n", // silent
		"a/above.cs":         "        // AOT-CONSTRUCT: guarded -- planted\n" + call,                                        // silent
		"a/twoline.cs":       "        // AOT-CONSTRUCT: guarded -- planted\n" + twoLine,                                     // fires on line 3 only
		"a/twolinetail.cs":   strings.Replace(twoLine, "(a,\n", "(a, // AOT-CONSTRUCT: closed-set -- planted\n", 1),          // silent
		"a/comment.cs":       "        // was typeof(slice<>).MakeGenericType(e)\n",                                          // silent
		"a/block.cs":         "        /* was\n" + call + "        */\n",                                                     // silent
		"a/string.cs":        "        Log(\"MakeGenericType\");\n",                                                          // silent
		"a/array.cs":         "        var a = System.Array.CreateInstance(e, 3);\n",                                         // fires
		"a/sizeof.cs":        "        var n = Marshal.SizeOf(e);\n",                                                         // fires
		"a/sizeofT.cs":       "        var n = Marshal.SizeOf<int>();\n",                                                     // silent: closed at compile time
		"a/activator.cs":     "        var o = Activator.CreateInstance(e);\n",                                               // silent: out of the predicate
		"a/badclass.cs":      "        // AOT-CONSTRUCT: probably-fine -- planted\n" + call,                                  // fires twice: malformed, unmarked
		"a/noreason.cs":      "        // AOT-CONSTRUCT: guarded\n" + call,                                                   // fires twice: malformed, unmarked
		"a/known.cs":         "        // AOT-CONSTRUCT: KnownIssues: real-anchor -- planted\n" + call,                       // silent
		"a/unknown.cs":       "        // AOT-CONSTRUCT: KnownIssues: no-such-anchor -- planted\n" + call,                    // fires twice: anchor, unmarked
		"a/orphan.cs":        "        // AOT-CONSTRUCT: closed-set -- planted\n        var x = 1;\n",                        // fires: covers no call
		"a/pending.cs":       call,                                                                                           // silent: pending
		"a/pendingmarked.cs": "        // AOT-CONSTRUCT: guarded -- planted\n" + call,                                        // fires: pending row on a marked line
		// P3's probe: a trailing marker on a complete statement must not cover a different call on the next line.
		"a/trailnext.cs":   "        var t = typeof(slice<>).MakeGenericType(e); // AOT-CONSTRUCT: type-only -- planted\n" + "        var u = typeof(map<,>).MakeGenericType(e, e);\n", // fires on line 2 only
		"a/enumvalues.cs":  "        var v = Enum.GetValues(e);\n",                                                                                                                     // fires
		"a/enumvaluesT.cs": "        var v = Enum.GetValues<K>();\n",                                                                                                                   // silent: generic
		"a/delegatefp.cs":  "        var d = Marshal.GetDelegateForFunctionPointer(p, e);\n",                                                                                           // fires
		"a/delegatefpT.cs": "        var d = Marshal.GetDelegateForFunctionPointer<F>(p);\n",                                                                                           // silent: generic
		"a/ptrstruct.cs":   "        var o = Marshal.PtrToStructure(p, e);\n",                                                                                                          // fires
		"a/ptrstructT.cs":  "        var o = Marshal.PtrToStructure<S>(p);\n",                                                                                                          // silent: generic
		"a/destroy.cs":     "        Marshal.DestroyStructure(p, e);\n",                                                                                                                // fires
		"a/tostruct.cs":    "        Marshal.StructureToPtr(o, p, false);\n",                                                                                                           // fires (an inferred generic reads the same)
		// P3's optional NIT: a trailing marker on a complete NON-call statement covers nothing, and the call below fires.
		"a/trailstmt.cs": "        x = 1; // AOT-CONSTRUCT: type-only -- planted\n" + call, // fires twice: covers no call, unmarked
		// A marker on a line that runs on into the call (its code does not end in `;`) still covers it.
		"a/trailexpr.cs": "        var t = typeof(slice<>) // AOT-CONSTRUCT: type-only -- planted\n            .MakeGenericType(e);\n", // silent
	}

	pending := map[string]string{
		"a/pending.cs: " + strings.TrimSpace(call):       "planted",
		"a/pendingmarked.cs: " + strings.TrimSpace(call): "planted",
		"a/gone.cs: " + strings.TrimSpace(call):          "planted stale row",
	}

	findings, scanned, calls := aotConstructionFindings(files, map[string]bool{"real-anchor": true}, pending)
	joined := strings.Join(findings, "\n")

	for _, want := range []string{
		"src/core/a/unmarked.cs:1", "src/core/a/twoline.cs:3", "src/core/a/array.cs:1", "src/core/a/sizeof.cs:1",
		"MALFORMED: src/core/a/badclass.cs:1", "UNCLASSIFIED AOT CONSTRUCTION: src/core/a/badclass.cs:2",
		"MALFORMED: src/core/a/noreason.cs:1", "UNCLASSIFIED AOT CONSTRUCTION: src/core/a/noreason.cs:2",
		"NAMES NO KNOWN ISSUE: src/core/a/unknown.cs:1", "UNCLASSIFIED AOT CONSTRUCTION: src/core/a/unknown.cs:2",
		"COVERS NO CALL: src/core/a/orphan.cs:1", "MARKED line: remove the row: a/pendingmarked.cs", "remove it: a/gone.cs",
		"src/core/a/trailnext.cs:2", "src/core/a/enumvalues.cs:1", "src/core/a/delegatefp.cs:1", "src/core/a/ptrstruct.cs:1",
		"src/core/a/destroy.cs:1", "src/core/a/tostruct.cs:1",
		"COVERS NO CALL: src/core/a/trailstmt.cs:1", "UNCLASSIFIED AOT CONSTRUCTION: src/core/a/trailstmt.cs:2",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("no finding containing %q; got:\n%s", want, joined)
		}
	}

	for _, quiet := range []string{"sameline.cs", "a/above.cs", "twoline.cs:2", "twolinetail.cs", "comment.cs", "block.cs", "string.cs",
		"sizeofT.cs", "activator.cs", "a/known.cs", "a/pending.cs", "trailnext.cs:1", "enumvaluesT.cs", "delegatefpT.cs", "ptrstructT.cs", "trailexpr.cs"} {
		if strings.Contains(joined, quiet) {
			t.Errorf("a finding names %q, which must be silent; got:\n%s", quiet, joined)
		}
	}

	if len(findings) != 21 {
		t.Errorf("%d findings, want 21; got:\n%s", len(findings), joined)
	}

	if scanned != len(files) {
		t.Errorf("scanned %d files, want %d", scanned, len(files))
	}

	// Call lines: unmarked, sameline, above, twoline x2, twolinetail x2, array, sizeof, badclass, noreason, known,
	// unknown, pending, pendingmarked, trailnext x2, enumvalues, delegatefp, ptrstruct, destroy, tostruct, trailstmt,
	// trailexpr.
	if calls != 24 {
		t.Errorf("saw %d call lines, want 24", calls)
	}
}
