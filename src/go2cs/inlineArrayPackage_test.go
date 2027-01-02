// inlineArrayPackage_test.go - Gbtc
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
	"slices"
	"strings"
	"testing"

	"go2cs/internal/stdlibmeta"
)

// A module's NuGet package is known by its description (go2cs/source-metadata.txt), not by a package_info.cs. Two things
// that a program's C# depends on were not in it (J684, 2027-01-01): which structs the package holds its arrays inline in
// (golang.org/x/sys/unix has 39 by the converter's own rule, and a program that copied one did not build), and the C#
// names of the unnamed types of its API, with the line that says which of them are public (github.com/google/go-cmp's
// cmp.Reporter takes an unnamed interface, and a program that passed one was refused).

// The description takes every record of both kinds, in each spelling package_info.cs can have.
func TestDescriptionCarriesInlineArraysAndUnnamedTypeNames(t *testing.T) {
	lift := `[assembly: GoDynamicTypeLift("6162", "Reporter_r")]`
	records := []string{
		`[assembly: go.golib.GoInlineArrays("wide")]`,
		`[assembly: go.golib.GoInlineArrayType("Utsname")]`,
		`[assembly: global::go.golib.GoInlineArrayType("RawSockaddrInet4")]`,
		`[assembly: GoInlineArrayKeys(2, "0011aabb")]`,
		`[assembly: GoInlineArraySeed("golang.org/x/sys/...")]`,
		`[assembly: GoInlineArrayAnonymous("ccdd")]`,
	}

	lines := append([]string{"// <ExportedTypeAliases>", lift, "// </ExportedTypeAliases>", "", inlineArraysSectionStart}, inlineArraysProseLines()...)
	public := "public partial interface Reporter_r {}"
	lines = append(append(lines, records...), inlineArraysSectionEnd, "", "namespace go;", "", "    "+public, "    public partial struct Other {}", "    internal partial struct Held {}")
	infoPath := filepath.Join(t.TempDir(), PackageInfoFileName)

	if err := os.WriteFile(infoPath, []byte(strings.Join(lines, "\r\n")), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := stdlibmeta.ExtractForTest(infoPath)

	if err != nil {
		t.Fatal(err)
	}

	want := append([]string{"// <ExportedTypeAliases>", lift, "// </ExportedTypeAliases>"}, append(records, public)...)

	if !slices.Equal(got, want) {
		t.Fatalf("the description of a package lacks a record:\n got: %s\nwant: %s", strings.Join(got, "\n      "), strings.Join(want, "\n      "))
	}

	// What the converter reads from those lines is what it reads from the file itself.
	fromFile, ok := readInlineArrayStamp(infoPath)

	if fromLines := parseInlineArrayStamp(got); !ok || fromLines.mode != fromFile.mode || fromLines.keyCount != 2 || fromLines.keyDigest != fromFile.keyDigest ||
		!slices.Equal(fromLines.types, fromFile.types) || !slices.Equal(fromLines.seeds, fromFile.seeds) || !slices.Equal(fromLines.anonymous, fromFile.anonymous) {
		t.Errorf("the record reads differently from the description: %+v, from the file: %+v", fromLines, fromFile)
	}
}

// The converter asks the description when the module comes as a package: the section of the target's system first.
func TestInlineArraysOfAPackagedModuleAreRead(t *testing.T) {
	isolateConverterPathGlobals(t)

	savedSubstitutions, savedDirs := nugetSubstitutions, importPackageDirs
	t.Cleanup(func() { nugetSubstitutions, importPackageDirs = savedSubstitutions, savedDirs })

	dir := t.TempDir()
	writeModuleFile(t, filepath.Join(dir, "go.mod"), "module example.test/r\n\ngo 1.23\n")

	owner := substitution("example.test/r", "v1.0.0", "r")
	owner.description.Sections = map[string][]string{
		"example.test.r":       {`[assembly: go.golib.GoInlineArrayType("Win")]`},
		"example.test.r@linux": {`[assembly: go.golib.GoInlineArrayType("Utsname")]`, `[assembly: go.golib.GoInlineArrayType("Termios")]`},
	}
	nugetSubstitutions = map[string]*nugetSubstitution{"example.test/r": owner}
	importPackageDirs = map[string]importedPackageMeta{"example.test/r": {Dir: dir, Name: "r"}}

	// A package that was made before the record, or that holds none: unknown, as ever.
	silent := substitution("example.test/silent", "v1.0.0", "silent")
	silent.description.Sections = map[string][]string{"example.test.silent": {"// <ExportedTypeAliases>", "// </ExportedTypeAliases>"}}
	nugetSubstitutions["example.test/silent"] = silent
	importPackageDirs["example.test/silent"] = importedPackageMeta{Dir: dir, Name: "silent"}

	if stamp, ok := lookupInlineArrayStamp("example.test/silent", Options{recurse: true, nugetRefs: true, go2csPath: t.TempDir(),
		mainModulePath: "example.test/app", targetPlatform: "linux/amd64"}); ok {
		t.Errorf("a package whose description has no word of inline arrays is taken for one that holds none: %+v", stamp)
	}

	for target, want := range map[string][]string{"linux/amd64": {"Termios", "Utsname"}, "windows/amd64": {"Win"}} {
		stamp, ok := lookupInlineArrayStamp("example.test/r", Options{recurse: true, nugetRefs: true, go2csPath: t.TempDir(),
			mainModulePath: "example.test/app", targetPlatform: target})

		if !ok || !slices.Equal(stamp.types, want) {
			t.Errorf("%s: the package says that %v hold their arrays inline, and the converter read %v (%t)", target, want, stamp.types, ok)
		}
	}

}

// lib's structs hold their arrays inline, since it converts them whole through unsafe.Pointer.
const inlineRefLib = `package lib

import "unsafe"

type Addr struct {
	Port uint16
	IP   [4]byte
	Rows [2][3]int32
}

func View(p unsafe.Pointer) *Addr { return (*Addr)(p) }
`

// The address of a whole inline array goes to functions whose parameter would be a C# ref otherwise: a write through it
// must reach the struct, in a local, behind a pointer, in a slice element and in a package variable.
const inlineRefMain = `package main

import (
	"fmt"
	"unsafe"

	"example.com/app/lib"
)

var global lib.Addr

func fill(a *[4]byte, v byte)   { a[3] = v; a[0]++ }
func sum(a *[4]byte) (n int)    { for _, b := range a { n += int(b) }; return }
func row(r *[3]int32)           { r[2] = 42 }
func through(a *[4]byte)        { fill(a, 9) }
func set(b *byte)               { *b = 77 }

func behind(p *lib.Addr)   { fill(&p.IP, 10); p.Port++ }
func byRow(p *lib.Addr)    { row(&p.Rows[0]) }
func value(a lib.Addr) int { fill(&a.IP, 11); return sum(&a.IP) }

type host struct {
	Name string
	Addr lib.Addr
}

func (h *host) touch() { fill(&h.Addr.IP, 12) }
func (h host) copied() int { fill(&h.Addr.IP, 13); return sum(&h.Addr.IP) }

type quad [4]byte

func quarter(q *quad)        { q[3] = 15; q[1]++ }
func (q *quad) last() byte   { q[3]++; return q[3] }
func quarters(p *lib.Addr)   { quarter((*quad)(&p.IP)) }

func lone() [4]byte {
	var only lib.Addr
	fill(&only.IP, 14)
	return only.IP
}

func main() {
	a := lib.Addr{Port: 80, IP: [4]byte{127, 0, 0, 1}}
	behind(&a)
	byRow(&a)
	fmt.Println(a.IP, a.Port, a.Rows, value(a), a.IP, lone())
	quarter((*quad)(&a.IP))
	quarters(&a)
	fmt.Println(a.IP, (*quad)(&a.IP).last(), a.IP)
	var h host
	h.touch()
	fmt.Println(h.Addr.IP, h.copied(), h.Addr.IP)
	fill(&a.IP, 44)
	fmt.Println(a.IP, sum(&a.IP))
	p := &a
	through(&p.IP)
	fmt.Println(a.IP, p.IP)
	row(&a.Rows[1])
	fmt.Println(a.Rows)
	m := a.Rows
	m[0][1] = 16
	fmt.Println(a.Rows, m)
	a.Rows = m
	fmt.Println(a.Rows, a.Rows == m)
	set(&a.IP[1])
	list := []lib.Addr{a, a}
	fill(&list[1].IP, 5)
	fmt.Println(list[0].IP, list[1].IP)
	fill(&global.IP, 6)
	fmt.Println(global.IP)
	var raw [4]uint64
	fill(&lib.View(unsafe.Pointer(&raw)).IP, 7)
	fmt.Println(raw[0] != 0)
	plain := [4]byte{1, 2, 3, 4}
	fill(&plain, 8)
	fmt.Println(plain)
	defer fill(&a.IP, 1)
	func() { fill(&a.IP, 2) }()
	fmt.Println(a.IP)
}
`

func inlineRefFiles() map[string]string {
	return map[string]string{"lib/lib.go": inlineRefLib, "main.go": inlineRefMain}
}

// The emission: no argument hands the inline storage itself to a parameter of the other C# type.
func TestTheAddressOfAnInlineArrayIsNoRefArgument(t *testing.T) {
	out := convertInlineModuleWith(t, "app", inlineRefFiles(), "")

	if lib := readGeneratedPackage(t, filepath.Join(out, "lib")); !strings.Contains(lib, "array4<byte> IP") {
		t.Fatalf("PRECONDITION: lib does not hold IP inline:\n%s", lib)
	}

	main := readGenerated(t, filepath.Join(out, "main.cs"))

	for _, spelled := range []string{"ref a.IP,", "ref a.IP)", "ref global.IP,", "ref a.Rows[1])", ")[1].IP,"} {
		if strings.Contains(main, spelled) {
			t.Errorf("main hands the inline storage to a ref parameter, %q, which does not build (CS1503):\n%s", spelled, main)
		}
	}
}

// End to end. GO2CS_INLINE_BUILD=1 runs it.
func TestTheAddressOfAnInlineArrayWritesThroughAsInGo(t *testing.T) {
	dotnet := requireInlineBuild(t)
	files := inlineRefFiles()
	want := goRunInlineModule(t, "app", files)
	out := convertInlineModuleWith(t, "app", files, "")

	if built, err := buildConvertedInlineModule(t, dotnet, out); err != nil {
		t.Fatalf("the converted module does not build: %v\n%s", err, built)
	}

	if got := runConvertedInlineModule(t, dotnet, out); got != want || want == "" {
		t.Fatalf("go2cs differs from go:\n   go: %s\ngo2cs: %s", want, got)
	}
}
