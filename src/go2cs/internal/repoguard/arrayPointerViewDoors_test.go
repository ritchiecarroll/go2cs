// arrayPointerViewDoors_test.go - Gbtc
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

// WHAT THIS WATCHES (docs/phase4/DESIGN-array-pointer-doors.md 4.6 and 4.7).
//
// Go's `(*A)(p)[lo:hi]`, A an array type and p an unsafe.Pointer (basic or defined), is emitted as one of golib's
// view doors, which ALIAS the memory p names (src/go2cs/arrayPointerViewDoor.go). The emission the doors replaced, a
// span that copies, is retired (W12): what the doors decline is refused by name at the site. An operand that holds
// a `FromRef` mint takes no door: that number is an address read under `fixed` for one statement, so a window that
// aliases it would outlive the statement that made the address true. Two arms:
//
//	NO COPYING SPAN       no converted file holds a slice built from a span over a raw pointer. The converter has no
//	                      path that writes one, so a site is a hand edit to converted output or the lowering's return.
//	                      (Until W12 this arm was a table of the files that kept the span, by file and count; it had
//	                      been empty since W11, and with the lowering gone a table has nothing left to declare.)
//	NO FromRef AT A DOOR  no line that calls a view door holds a FromRef mint.
//
// The element doors (door B, src/go2cs/arrayPointerElementDoor.go: an index, an element's address, a whole array
// loaded or stored through `(*A)(p)`) follow the same rule for the same reason and are read by the second arm.
//
// Hand-owned files and test sources are not converted production emission and are not read.

// copyingSpanEmission is the emission the doors replaced: a slice built from a span over a raw C# pointer.
var copyingSpanEmission = regexp.MustCompile(`new slice<[^()]+>\(new ReadOnlySpan<[^()]+>\(\([^()]+\*\)`)

// viewDoorCall is a call of one of the doors: the view doors, and the element doors.
var viewDoorCall = regexp.MustCompile(`@unsafe\.Pointer\.(?:View<|CopyInto[<(]|CopyFrom<|ElementRef<|Element<|LoadArray<|StoreArray<)`)

// viewDoorFindings reads one converted file: its copying spans, and its door lines for a FromRef mint. spans
// collects the count per file for the READING line.
//
// The table this arm replaced held internal/abi/type.cs's two spans until 2026-12-07 (Methods and ExportedMethods,
// whose operand was addChecked over a FromRef mint of the receiver); since W11 the receiver mints from its box, the
// operand is a pointer, and both take the view door.
func viewDoorFindings(under, text string, spans map[string]int) []string {
	var findings []string
	found := 0

	for number, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		code := line

		if comment := strings.Index(code, "//"); comment >= 0 {
			code = code[:comment]
		}

		found += len(copyingSpanEmission.FindAllStringIndex(code, -1))

		if viewDoorCall.MatchString(code) && strings.Contains(code, "FromRef(") {
			findings = append(findings, fmt.Sprintf("FromRef AT A DOOR: %s:%d calls a view or element door over a FromRef mint. The door aliases the address, "+
				"and that address is true for one statement only: the converter keeps its earlier emission for such an operand "+
				"(arrayPointerViewOperand), so this line was written by hand or the rule was removed", under, number+1))
		}
	}

	if found > 0 {
		spans[under] = found
		findings = append(findings, fmt.Sprintf("COPYING SPAN: %s holds %d slice(s) built from a span over a raw pointer. A write through such a "+
			"slice never reaches the memory, and the converter has no path that emits one since W12 (a slice of `(*A)(p)` takes a view door or "+
			"a refusal by name): this was written by hand into converted output, or the lowering came back", under, found))
	}

	return findings
}

// TestArrayPointerViewDoors is the guard.
func TestArrayPointerViewDoors(t *testing.T) {
	root := repoRootFromPackageDir(t)
	tracked := gitTrackedFiles(t, root)

	if len(tracked) < 1000 {
		t.Fatalf("git ls-files returned %d paths, too few to be this repository; a guard that scans nothing passes everything", len(tracked))
	}

	spans := map[string]int{}
	converted, doorFiles := 0, 0

	for _, rel := range tracked {
		if !strings.HasPrefix(rel, "src/core/") || !strings.HasSuffix(rel, ".cs") || strings.HasSuffix(rel, "_test.cs") ||
			strings.HasPrefix(rel, mintGolib) || strings.HasPrefix(rel, mintUnsafe) {
			continue
		}

		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))

		if err != nil {
			t.Fatal(err)
		}

		text := string(raw)

		if interiorPointerIsHandOwned(rel, text) {
			continue
		}

		converted++

		if viewDoorCall.MatchString(text) {
			doorFiles++
		}

		for _, finding := range viewDoorFindings(strings.TrimPrefix(rel, "src/core/"), text, spans) {
			t.Error(finding)
		}
	}

	if converted < 2000 {
		t.Fatalf("VACUOUS: %d converted files; the guard is measuring nothing", converted)
	}

	// The doors' own liveness: a corpus with no door call would pass the FromRef arm without reading a line.
	if doorFiles == 0 {
		t.Errorf("VACUOUS: no converted file calls a view door, so the FromRef arm read nothing. The corpus is expected to hold door calls " +
			"(runtime's heapdump.cs among them); if the converter no longer emits them, this guard describes a tree that is gone")
	}

	t.Logf("READING: %d converted files, %d of them call a view door, %d hold a copying span", converted, doorFiles, len(spans))
}

// TestArrayPointerViewDoorsFires is the control: the same scanner over planted text.
func TestArrayPointerViewDoorsFires(t *testing.T) {
	expect := func(label string, findings []string, want string) {
		t.Helper()

		for _, finding := range findings {
			if strings.Contains(finding, want) {
				return
			}
		}

		t.Errorf("%s: no finding containing %q; got %v", label, want, findings)
	}

	planted := strings.ReplaceAll(`
internal static slice<byte> view(uintptr p, nint n) {
    // new slice<byte>(new ReadOnlySpan<byte>((byte*)(uintptr)(p), (int)(n))) in a comment
    var b = new slice<byte>(new ReadOnlySpan<byte>((byte*)(uintptr)(p), (int)(n)));
    var c = @unsafe.Pointer.View<byte>((@unsafe.Pointer)p, 0, n, 64);
    return @unsafe.Pointer.View<byte>(addChecked((uintptr)@unsafe.Pointer.FromRef(ref t), 8), 0, n, n, 64);
}
`, "\n", "\r\n")

	spans := map[string]int{}
	findings := viewDoorFindings("runtime/planted.cs", planted, spans)

	expect("a span", findings, "COPYING SPAN: runtime/planted.cs holds 1 slice(s)")
	expect("a door over FromRef", findings, "FromRef AT A DOOR: runtime/planted.cs:6")

	if len(findings) != 2 {
		t.Errorf("the planted file: %d findings, want 2 (the comment and the clean door line are not findings): %v", len(findings), findings)
	}

	// The span the converter last emitted (internal/abi/type.cs's Methods, before W11), counted per site.
	listed := "var a = new slice<Method>(new ReadOnlySpan<Method>((Method*)(uintptr)(x), 1));\n"
	expect("three spans", viewDoorFindings("internal/abi/type.cs", strings.Repeat(listed, 3), spans), "internal/abi/type.cs holds 3 slice(s)")

	// A refusal by name is no span.
	refusal := `var a = (false ? default(slice<byte>) : throw panic("go2cs: a slice view (*[N]byte)(p)[...] has no aliasing door for its operand (x.go:1)"));` + "\n"

	if findings := viewDoorFindings("runtime/planted.cs", refusal, map[string]int{}); len(findings) != 0 {
		t.Errorf("a refusal by name was reported: %v", findings)
	}

	// The copy doors are doors too.
	for _, door := range []string{"@unsafe.Pointer.CopyInto<byte>(", "@unsafe.Pointer.CopyInto(", "@unsafe.Pointer.CopyFrom<byte>(dst, "} {
		line := "var n = " + door + "(@unsafe.Pointer)(uintptr)@unsafe.Pointer.FromRef(ref t), 0, 64, src);\n"
		expect(door, viewDoorFindings("runtime/planted.cs", line, map[string]int{}), "FromRef AT A DOOR")
	}

	// So are the element doors, and a clean line of each is no finding.
	for _, door := range []string{"@unsafe.Pointer.ElementRef<byte>(", "@unsafe.Pointer.Element<byte>(", "@unsafe.Pointer.LoadArray<byte>(", "@unsafe.Pointer.StoreArray<byte>("} {
		line := "var n = " + door + "(@unsafe.Pointer)(uintptr)@unsafe.Pointer.FromRef(ref t), 0, 64);\n"
		expect(door, viewDoorFindings("runtime/planted.cs", line, map[string]int{}), "FromRef AT A DOOR")

		if findings := viewDoorFindings("runtime/planted.cs", "var n = "+door+"x, 0, 64);\n", map[string]int{}); len(findings) != 0 {
			t.Errorf("%s over a plain pointer was reported: %v", door, findings)
		}
	}
}
