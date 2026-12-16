// fieldRefCasts_test.go - Gbtc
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

// WHAT THIS WATCHES.
//
// The field-view hit path of ж.of(&x.f) takes no type check in three places, because the code that writes each value
// can only write one type there. The checks were measurable: PerfFieldView read -17.6% JIT and -21.9% Native AOT
// without them (i9, 4 of 24 CPUs, 2026-12-14). What makes each one safe lives in OTHER code, so this guard pins that
// code. A new writer breaks a premise without touching the line that relies on it, and the guard is where it shows.
//
//	VIEW ENTRY    viewOf's list hit reads e.View as the ж<TElem> of the token it was found by (Unsafe.As, ж.Views.cs).
//	              Only publishView makes a ViewEntry, and
//	PUBLISH       publishView has exactly two callers, each publishing a FieldRefBox<TElem> built in the same
//	              expression under that box's own accessor as the token. A delegate instance has one type, so the
//	              token fixes TElem.
//	FOR           FieldRefWrappers' getFieldRef reads its argument as a ж<T> (Unsafe.As, ж.cs). Its only route in is
//	              For(), and both For() calls build a FieldRefBox with `this` as the source.
//	TABLE         The wrapper table GoBoxTables.FieldRefWrappers is read in one place only, For() itself.
//	NAMES         ViewEntry and m_views are named only in the three view files, and ElementViews (the element box's
//	              slot) only there and at its virtual in ж.cs, so no other code reads or writes a view slot.
//	NATIVE ROOT   FieldRefBox decides once, at construction, whether its source is a native root (m_nativeSource,
//	              ж.FieldRefBox.cs). That holds only while NativeBox alone answers a nonzero NativeRootAddress, and
//	              its answer cannot change: NativeBox<T> is sealed, NativeRootAddress => NativeAddress =>
//	              m_nativeAddr, and m_nativeAddr is readonly. Every link is pinned. A declaration of NativeRootAddress
//	              is found whatever its layout (an Allman `{ get { ... } }` on the next line included), because the
//	              arm matches the declaring line, not the body.
//
// Comments are not read: a line is cut at its first `//` before any pattern is tried. Test sources are not read.
//
// A legitimate new writer is added HERE, with the reason the cast stays safe for it. If it cannot stay safe, the cast
// goes back to a checked one (the arms each name the line to restore).

const (
	fieldRefViews    = "src/core/golib/ж.Views.cs"
	fieldRefBoxFile  = "src/core/golib/ж.FieldRefBox.cs"
	fieldRefElemFile = "src/core/golib/ж.ElemRefBox.cs"
	fieldRefPtrFile  = "src/core/golib/ж.cs"
	fieldRefNative   = "src/core/golib/ж.NativeBox.cs"
)

var (
	fieldRefNewViewEntry = regexp.MustCompile(`\bnew ViewEntry\(`)
	fieldRefPublishCall  = regexp.MustCompile(`\bpublishView\(`)
	fieldRefPublishShape = regexp.MustCompile(`\bpublishView\(fieldRefFunc, new FieldRefBox<TElem>\(this, (?:FieldRefWrappers<TElem>\.For\(fieldRefFunc\), )?fieldRefFunc\)\)`)
	fieldRefForCall      = regexp.MustCompile(`\bFieldRefWrappers<[^>]+>\.For\(`)
	fieldRefForShape     = regexp.MustCompile(`\bnew FieldRefBox<TElem>\(this, FieldRefWrappers<TElem>\.For\(fieldRefFunc\)`)
	fieldRefTableRead    = regexp.MustCompile(`\bGoBoxTables\.FieldRefWrappers\b`)
	fieldRefSlotNames    = regexp.MustCompile(`\b(?:ViewEntry|m_views|ElementViews)\b`)
	fieldRefElementViews = regexp.MustCompile(`\bElementViews\b`)
	fieldRefElementDecl  = regexp.MustCompile(`^\s*internal virtual ref object\? ElementViews => ref Unsafe\.NullRef<object\?>\(\);`)

	// A declaration names a type, then optionally an interface, then the property, and is not a property pattern
	// (`{ NativeRootAddress: ... }`). An access (`box.NativeRootAddress`) has no type token before it.
	fieldRefNativeRoot = regexp.MustCompile(`(?:^|[\s(])[\w<>?.]+\s+(?:[A-Za-z_]\w*\.)?NativeRootAddress\b(?:\s*$|\s*[^\s:])`)

	// The chain NativeBox answers through, link by link.
	fieldRefNativeChain = []*regexp.Regexp{
		regexp.MustCompile(`\bpublic sealed class NativeBox<T> : ж<T>, INativeRooted\b`),
		regexp.MustCompile(`^\s*nuint INativeRooted\.NativeRootAddress => NativeAddress;`),
		regexp.MustCompile(`^\s*public override nuint NativeAddress => m_nativeAddr;`),
		regexp.MustCompile(`^\s*private readonly nuint m_nativeAddr;`),
	}
)

// fieldRefSite is one code line a pattern matched.
type fieldRefSite struct {
	file string
	line int
	code string
}

func (s fieldRefSite) String() string { return fmt.Sprintf("%s:%d", s.file, s.line) }

// fieldRefCodeLines returns a file's lines with every `//` comment cut off.
func fieldRefCodeLines(text string) []string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")

	for i, line := range lines {
		if comment := strings.Index(line, "//"); comment >= 0 {
			lines[i] = line[:comment]
		}
	}

	return lines
}

// fieldRefMethodSpan returns the 1-based first and last line of the method whose declaration line contains decl, by
// brace depth from that line. It returns 0, 0 when the declaration is absent.
func fieldRefMethodSpan(lines []string, decl string) (int, int) {
	for i, line := range lines {
		if !strings.Contains(line, decl) {
			continue
		}

		depth, opened := 0, false

		for j := i; j < len(lines); j++ {
			depth += strings.Count(lines[j], "{") - strings.Count(lines[j], "}")

			if strings.Contains(lines[j], "{") {
				opened = true
			}

			if opened && depth == 0 {
				return i + 1, j + 1
			}
		}

		return i + 1, len(lines)
	}

	return 0, 0
}

// fieldRefFindings reads the code of every file given (path -> text) and returns one finding per broken arm.
func fieldRefFindings(files map[string]string) []string {
	var findings []string
	var entries, publishes, fors, tables, names, natives []fieldRefSite
	nativeChain := make([]bool, len(fieldRefNativeChain))
	publishFirst, publishLast := 0, 0

	for path, text := range files {
		lines := fieldRefCodeLines(text)

		if path == fieldRefViews {
			publishFirst, publishLast = fieldRefMethodSpan(lines, "publishView<TElem>(Delegate token")
		}

		for i, code := range lines {
			site := fieldRefSite{path, i + 1, strings.TrimSpace(code)}

			if fieldRefNewViewEntry.MatchString(code) {
				entries = append(entries, site)
			}

			if fieldRefPublishCall.MatchString(code) {
				publishes = append(publishes, site)
			}

			for range fieldRefForCall.FindAllStringIndex(code, -1) {
				fors = append(fors, site)
			}

			for range fieldRefTableRead.FindAllStringIndex(code, -1) {
				tables = append(tables, site)
			}

			if fieldRefSlotNames.MatchString(code) && !(path == fieldRefPtrFile && fieldRefElementDecl.MatchString(code)) {
				names = append(names, site)
			}

			if fieldRefNativeRoot.MatchString(code) {
				natives = append(natives, site)
			}

			if path == fieldRefNative {
				for k, link := range fieldRefNativeChain {
					if link.MatchString(code) {
						nativeChain[k] = true
					}
				}
			}
		}
	}

	// VIEW ENTRY
	if publishFirst == 0 {
		findings = append(findings, fmt.Sprintf("VIEW ENTRY: publishView's declaration was not found in %s; the arms cannot be read "+
			"without it (restore `(ж<TElem>)e.View` in viewOf if publishView is gone)", fieldRefViews))
	}

	if len(entries) == 0 {
		findings = append(findings, "VIEW ENTRY: no `new ViewEntry(` anywhere in src/core; the scan is reading nothing")
	}

	for _, s := range entries {
		if s.file != fieldRefViews || s.line < publishFirst || s.line > publishLast {
			findings = append(findings, fmt.Sprintf("VIEW ENTRY: %s makes a ViewEntry outside publishView (%s:%d-%d). viewOf's list hit "+
				"reads an entry's view as the ж<TElem> of its token without a check, which holds only while publishView is the one "+
				"writer: name this writer in fieldRefCasts_test.go with the reason it stays safe, or restore `(ж<TElem>)e.View`",
				s, fieldRefViews, publishFirst, publishLast))
		}
	}

	// PUBLISH: the declaration line itself is not a call.
	var calls []fieldRefSite

	for _, s := range publishes {
		if !strings.Contains(s.code, "publishView<TElem>(Delegate token") {
			calls = append(calls, s)
		}
	}

	if len(calls) != 2 {
		findings = append(findings, fmt.Sprintf("PUBLISH: publishView has %d caller(s) %v, not 2. Each publishes a view under the token "+
			"viewOf finds it by, and the list hit trusts that pairing", len(calls), calls))
	}

	for _, s := range calls {
		if !fieldRefPublishShape.MatchString(s.code) {
			findings = append(findings, fmt.Sprintf("PUBLISH: %s does not publish `new FieldRefBox<TElem>(this, ..., fieldRefFunc)` under "+
				"fieldRefFunc: %q. A token of another element type would make viewOf's unchecked list hit return the wrong type", s, s.code))
		}
	}

	// FOR
	if len(fors) != 2 {
		findings = append(findings, fmt.Sprintf("FOR: FieldRefWrappers<>.For( is called %d time(s) %v, not 2. getFieldRef reads its "+
			"argument as a ж<T> without a check, which holds only while every For() builds a FieldRefBox over `this`: name the new "+
			"caller in fieldRefCasts_test.go, or restore `(ж<T>)structPtr` in ж.cs", len(fors), fors))
	}

	for _, s := range fors {
		if !fieldRefForShape.MatchString(s.code) {
			findings = append(findings, fmt.Sprintf("FOR: %s calls For() but not as `new FieldRefBox<TElem>(this, FieldRefWrappers<TElem>.For(fieldRefFunc)`: %q",
				s, s.code))
		}
	}

	// TABLE
	if len(tables) != 1 || tables[0].file != fieldRefPtrFile {
		findings = append(findings, fmt.Sprintf("TABLE: GoBoxTables.FieldRefWrappers is read at %v, not once in %s. A wrapper taken from "+
			"the table anywhere but For() could be called with a source that is not a ж<T>", tables, fieldRefPtrFile))
	}

	// NAMES: ж.cs's ElementViews virtual is excused above by its exact line, and nothing else in ж.cs is.
	for _, s := range names {
		if s.file != fieldRefViews && s.file != fieldRefBoxFile && s.file != fieldRefElemFile {
			findings = append(findings, fmt.Sprintf("NAMES: %s names a view slot (ViewEntry, m_views or ElementViews) outside the three "+
				"view files: %q. Code that writes a slot directly is a writer publishView does not vouch for", s, s.code))
		} else if fieldRefElementViews.MatchString(s.code) && s.file == fieldRefBoxFile {
			findings = append(findings, fmt.Sprintf("NAMES: %s names ElementViews in the field-ref box: %q. Only the element box "+
				"answers the element slot", s, s.code))
		}
	}

	// NATIVE ROOT
	for _, s := range natives {
		if s.file != fieldRefBoxFile && s.file != fieldRefNative {
			findings = append(findings, fmt.Sprintf("NATIVE ROOT: %s implements NativeRootAddress: %q. FieldRefBox decides once, at "+
				"construction, whether its source is a native root, which holds only while NativeBox alone answers a nonzero address: "+
				"make the new implementation's answer fixed for the object's life and name it here, or restore "+
				"`NativeFieldBox() => NativeFieldAt(m_source, m_token)`", s, s.code))
		}
	}

	for k, held := range nativeChain {
		if !held {
			findings = append(findings, fmt.Sprintf("NATIVE ROOT: %s no longer holds the chain link %q. NativeBox must stay sealed and "+
				"answer NativeRootAddress from a readonly address, or a box could stop being a native root after FieldRefBox has decided "+
				"it is one", fieldRefNative, fieldRefNativeChain[k].String()))
		}
	}

	return findings
}

// TestFieldRefCasts is the guard.
func TestFieldRefCasts(t *testing.T) {
	root := repoRootFromPackageDir(t)
	tracked := gitTrackedFiles(t, root)

	if len(tracked) < 1000 {
		t.Fatalf("git ls-files returned %d paths, too few to be this repository; a guard that scans nothing passes everything", len(tracked))
	}

	files := map[string]string{}

	for _, rel := range tracked {
		if !strings.HasPrefix(rel, "src/core/") || !strings.HasSuffix(rel, ".cs") || strings.HasSuffix(rel, "_test.cs") {
			continue
		}

		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))

		if err != nil {
			t.Fatal(err)
		}

		files[rel] = string(raw)
	}

	for _, need := range []string{fieldRefViews, fieldRefBoxFile, fieldRefElemFile, fieldRefPtrFile, fieldRefNative} {
		if _, ok := files[need]; !ok {
			t.Fatalf("%s is not among the tracked src/core sources; the arms are measuring a tree they do not describe", need)
		}
	}

	for _, finding := range fieldRefFindings(files) {
		t.Error(finding)
	}

	t.Logf("READING: %d src/core C# files scanned", len(files))
}
