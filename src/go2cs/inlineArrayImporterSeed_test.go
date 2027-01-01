// inlineArrayImporterSeed_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// W18 RULING C, ITEM (3) (COORD 2026-11-17 18:57Z, for .5): in a -recurse run the converter has the whole closure, so
// an import can be seeded from what its importers admit, with no flag. When an importer admits an anonymous struct
// identical to an alias a direct import declares, and the import does not admit it, the import is seeded with that
// alias exactly as -inline-arrays=<import>#<alias> would seed it. The two packages then agree on one lift and a value
// crosses between them by value, which is what ruling C's flag does for one named type (modernc.org/libc#largeInteger)
// and this does for every such twin in the closure.

// The emission: with no flag, lib is seeded with largeInteger (main admits its identical TLARGE_INTEGER), lib records
// the seed, and main reuses lib's lift.
func TestRecurseSeedsTheImportsTwinOfAnAdmittedAnonymousStruct(t *testing.T) {
	out := convertInlineModuleWith(t, "app", map[string]string{"lib/lib.go": aliasSpelledLib, "main.go": admittedUnionCrossingMain}, "")

	main := readGenerated(t, filepath.Join(out, "main.cs"))

	if want := "global using TLARGE_INTEGER = go.example.com.app.lib_package.largeIntegerᴛ1;"; !strings.Contains(main, want) {
		t.Errorf("main's admitted union does not reuse lib's lift; lib was not seeded from its importer; want %q:\n%s", want, main)
	}

	info := readGenerated(t, filepath.Join(out, "lib", "package_info.cs"))

	if !strings.Contains(info, `GoInlineArraySeed("largeInteger")`) {
		t.Errorf("lib's stamp does not record the importer's seed:\n%s", info)
	}
}

// The composition with ruling C's flag: the same type named by the flag and by the importer is seeded once.
func TestImporterSeedAndFlagSeedOfOneTypeRecordOnce(t *testing.T) {
	out := convertInlineModuleWith(t, "app", map[string]string{"lib/lib.go": aliasSpelledLib, "main.go": admittedUnionCrossingMain}, largeIntegerSeed)

	info := readGenerated(t, filepath.Join(out, "lib", "package_info.cs"))

	if got := strings.Count(info, `GoInlineArraySeed("largeInteger")`); got != 1 {
		t.Errorf("the seed is recorded %d times, want once:\n%s", got, info)
	}

	main := readGenerated(t, filepath.Join(out, "main.cs"))

	if !strings.Contains(main, "global using TLARGE_INTEGER = go.example.com.app.lib_package.largeIntegerᴛ1;") {
		t.Errorf("main does not reuse lib's lift:\n%s", main)
	}
}

// The composition's other side: "-<pattern>" turns lib's admission off, and off wins over the importer's demand. lib
// is not seeded and main keeps its own lift (ruling A's known mismatch, kept on purpose).
func TestAdmissionOffBeatsTheImporterSeed(t *testing.T) {
	out := convertInlineModuleWith(t, "app", map[string]string{"lib/lib.go": aliasSpelledLib, "main.go": admittedUnionMain}, "-example.com/app/lib")

	info := readGenerated(t, filepath.Join(out, "lib", "package_info.cs"))

	if strings.Contains(info, "GoInlineArraySeed(") {
		t.Errorf("lib is seeded although -inline-arrays turns its admission off:\n%s", info)
	}

	main := readGenerated(t, filepath.Join(out, "main.cs"))

	if strings.Contains(main, "lib_package.largeIntegerᴛ1") {
		t.Errorf("main reuses lib's unadmitted lift:\n%s", main)
	}
}

// End to end: the by-value crossing builds and reads as go with NO flag. GO2CS_INLINE_BUILD=1 runs it.
func TestRecurseImporterSeedCrossesByValueAndReadsAsGo(t *testing.T) {
	dotnet := requireInlineBuild(t)
	files := map[string]string{"lib/lib.go": aliasSpelledLib, "main.go": admittedUnionCrossingMain}
	want := goRunInlineModule(t, "app", files)
	out := convertInlineModuleWith(t, "app", files, "")

	if built, err := buildConvertedInlineModule(t, dotnet, out); err != nil {
		t.Fatalf("the converted module does not build: %v\n%s", err, built)
	}

	got := runConvertedInlineModule(t, dotnet, out)
	t.Logf("READING go prints: %s; go2cs prints: %s", want, got)

	if got != want || want == "" {
		t.Fatalf("go2cs differs from go:\n   go: %s\ngo2cs: %s", want, got)
	}
}

// The seed rule's negative control (COORD 2026-11-17 19:18Z): an array-free struct converted whole through
// unsafe.Pointer is still NOT admitted when nothing seeds it (its layout is Go's already); seeded, it is admitted.
const arrayFreeSeedLib = `package lib

import "unsafe"

type Pair = struct {
	A int32
	B int32
}

func Read(p unsafe.Pointer) int32 { return (*Pair)(p).A }
`

func TestAnArrayFreeStructIsAdmittedOnlyWhenSeeded(t *testing.T) {
	plain, _ := admitFixture(t, "", Options{}, [2]string{"lib.go", arrayFreeSeedLib})

	if plain != nil && len(plain.keyOrder) > 0 {
		t.Fatalf("an UNSEEDED array-free struct is admitted (%q); only a seed may admit one", plain.keyOrder)
	}

	override, err := parseInlineArrayOverride("example.com/lib#Pair")

	if err != nil {
		t.Fatal(err)
	}

	seeded, _ := admitFixture(t, "", Options{inlineArrays: override}, [2]string{"lib.go", arrayFreeSeedLib})

	if seeded == nil || len(seeded.keyOrder) != 1 || !strings.HasPrefix(seeded.keyOrder[0], "anon:") {
		var keys []string

		if seeded != nil {
			keys = seeded.keyOrder
		}

		t.Fatalf("the SEEDED array-free struct is not admitted alone (keys %q)", keys)
	}
}

// The pre-pass reads a std stamp as the real conversion does (COORD 2026-11-17 19:34Z): only the convert-set's stamps
// are in memory; any other import's is read where the conversion reads it. lib reinterprets syscall.RawSockaddrInet4
// (array-holding, std's decision) as its own Sa; a std stamp that does not admit it keeps lib's Sa out (the pair rule),
// so main, which admits the identical struct, demands lib#Sa. A pre-pass blind to std stamps saw the pair as foreign,
// admitted Sa, and demanded nothing.
const stdPairLib = `package lib

import (
	"syscall"
	"unsafe"
)

type Sa = struct {
	Family uint16
	Port   uint16
	Addr   [4]byte
	Zero   [8]uint8
}

func Port(sa *syscall.RawSockaddrInet4) uint16 { return (*Sa)(unsafe.Pointer(sa)).Port }
`

const stdPairMain = `package main

import (
	"fmt"
	"unsafe"

	"example.com/app/lib"
)

type S = struct {
	Family uint16
	Port   uint16
	Addr   [4]byte
	Zero   [8]uint8
}

func main() {
	var raw [2]uint64
	s := (*S)(unsafe.Pointer(&raw))
	s.Port = 9
	fmt.Println(s.Port, lib.Port(nil) == 0)
}
`

func TestImporterSeedPrePassReadsAStdStamp(t *testing.T) {
	restore := lookupInlineArrayStamp
	t.Cleanup(func() { lookupInlineArrayStamp = restore })

	lookupInlineArrayStamp = func(importPath string, options Options) (inlineArrayStamp, bool) {
		if importPath == "syscall" {
			return inlineArrayStamp{mode: inlineArraysModeAuto, anonymous: []string{}}, true
		}

		return restore(importPath, options)
	}

	out := convertInlineModuleWith(t, "app", map[string]string{"lib/lib.go": stdPairLib, "main.go": stdPairMain}, "")
	info := readGenerated(t, filepath.Join(out, "lib", "package_info.cs"))

	if !strings.Contains(info, `GoInlineArraySeed("Sa")`) {
		t.Errorf("the pre-pass did not read syscall's stamp: lib's Sa is kept out by the pair rule in the conversion, "+
			"but the pre-pass admitted it and main demanded no seed:\n%s", info)
	}
}

// P3 review 2.2 (COORD 2026-11-20 11:42Z): the seed derivation is a fixed point capped at importerSeedMaxPasses. When the
// cap ends the loop while a pass is still adding seeds, the seeds are not the fixed point, and the demands the next pass
// would have made are dropped. That must be said by name, not used silently. The fixture takes two passes: main admits S,
// so pass 1 seeds q with its identical Tq; q then admits Tq, so pass 2 seeds r with its identical Tr.
const seedChainR = `package r

type Tr = struct {
	A int32
	B [2]int32
}
`

const seedChainQ = `package q

import "example.com/app/r"

type Tq = struct {
	A int32
	B [2]int32
}

var Keep r.Tr
`

const seedChainMain = `package main

import (
	"fmt"
	"unsafe"

	"example.com/app/q"
)

type S = struct {
	A int32
	B [2]int32
}

func main() {
	var raw [2]uint64
	s := (*S)(unsafe.Pointer(&raw))
	s.B[1] = 4
	fmt.Println(s.B[1], q.Keep.A)
}
`

func seedChainFiles() map[string]string {
	return map[string]string{"r/r.go": seedChainR, "q/q.go": seedChainQ, "main.go": seedChainMain}
}

func TestImporterSeedCapWarnsWhenSeedsArePending(t *testing.T) {
	saved := importerSeedMaxPasses
	t.Cleanup(func() { importerSeedMaxPasses = saved })
	importerSeedMaxPasses = 1

	var out string
	stderr := captureStderr(t, func() { out = convertInlineModuleWith(t, "app", seedChainFiles(), "") })

	if !strings.Contains(stderr, "importer-seed derivation stopped") || !strings.Contains(stderr, "example.com/app/q#Tq") {
		t.Errorf("the seed loop stopped at its cap with seeds still being added, and said nothing by name; stderr:\n%s", stderr)
	}

	if info := readGenerated(t, filepath.Join(out, "r", "package_info.cs")); strings.Contains(info, `GoInlineArraySeed("Tr")`) {
		t.Errorf("PRECONDITION: r is seeded although the cap of 1 pass leaves pass 2's demand unmade:\n%s", info)
	}
}

// The control: at the default cap the same chain reaches its fixed point (r is seeded in pass 2) with no warning.
func TestImporterSeedFixedPointNeedsNoWarning(t *testing.T) {
	var out string
	stderr := captureStderr(t, func() { out = convertInlineModuleWith(t, "app", seedChainFiles(), "") })

	if strings.Contains(stderr, "importer-seed derivation stopped") {
		t.Errorf("a derivation that reached its fixed point warns:\n%s", stderr)
	}

	if info := readGenerated(t, filepath.Join(out, "r", "package_info.cs")); !strings.Contains(info, `GoInlineArraySeed("Tr")`) {
		t.Errorf("PRECONDITION: the chain does not take two passes (r is not seeded):\n%s", info)
	}
}

// A struct whose package converts it nowhere, over whose memory another package lays it: libc/stdio's FILE, which libc's
// newFile converts. The importer has nothing to admit itself; it asks stdio to.
const (
	laidOverLib = `package lib

type file = struct {
	Flags int32
	Pad   [4]byte
	Last  int32
}

type FILE = file

type Named struct {
	A   int32
	Buf [3]int16
}

type Plain struct{ A, B int32 }
`
	laidOverMain = `package main

import (
	"fmt"
	"unsafe"

	"example.com/app/lib"
)

func main() {
	var room [8]uint64
	f := (*lib.FILE)(unsafe.Pointer(&room[0]))
	f.Flags, f.Pad[1], f.Last = 1, 2, 3
	n := (*lib.Named)(unsafe.Pointer(&room[3]))
	n.A, n.Buf[2] = 4, 5
	p := (*lib.Plain)(unsafe.Pointer(&room[6]))
	p.B = 6
	fmt.Println(room)
}
`
)

func TestRecurseSeedsAStructThatAnotherPackageLaysOverMemory(t *testing.T) {
	seedsOf := func(files map[string]string, overrides string) string {
		info := readGenerated(t, filepath.Join(convertInlineModuleWith(t, "app", files, overrides), "lib", "package_info.cs"))
		var seeds []string

		for line := range strings.Lines(info) {
			if _, name, ok := strings.Cut(line, `GoInlineArraySeed("`); ok {
				seeds = append(seeds, name[:strings.Index(name, `"`)])
			}
		}

		return strings.Join(seeds, " ")
	}

	for _, c := range []struct{ name, lib, main, flag, want string }{
		{"as it is", "", "", "", "FILE Named"},
		{"turned off", "", "", "-example.com/app/lib", ""},
		// Each of these uses an array of Named in a way that an inline one does not have in the default rule.
		{"its package copies the array", "func Copy(n *Named) [3]int16 { return n.Buf }", "", "", "FILE"},
		{"the importer copies the array", "", "func c(n *lib.Named) [3]int16 { return n.Buf }", "", "FILE"},
		{"the wide rule has the copy", "", "func c(n *lib.Named) [3]int16 { return n.Buf }", "+example.com/app/lib", "FILE Named"},
		// other keeps its array, which the importer stores whole; with Named inline the chain would be refused (GO2CS2010).
		{"seen as one that stays out", "", `type other struct {
	A   int32
	Buf [3]int16
}

func o(n *lib.Named) *other { return (*other)(unsafe.Pointer(n)) }
func s(o *other)            { o.Buf = [3]int16{1} }`, "", "FILE"},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{"lib/lib.go": laidOverLib + c.lib + "\n", "main.go": laidOverMain + c.main + "\n"}

			if got := seedsOf(files, c.flag); got != c.want {
				t.Errorf("lib is seeded with %q, want %q", got, c.want)
			}
		})
	}
}

// Without the seeds the program stops: "cannot read native memory as struct". GO2CS_INLINE_BUILD=1 runs it.
func TestAStructAnotherPackageLaysOverMemoryReadsAsGo(t *testing.T) {
	dotnet := requireInlineBuild(t)
	files := map[string]string{"lib/lib.go": laidOverLib, "main.go": laidOverMain}
	want := goRunInlineModule(t, "app", files)
	out := convertInlineModuleWith(t, "app", files, "")

	if built, err := buildConvertedInlineModule(t, dotnet, out); err != nil {
		t.Fatalf("the converted module does not build: %v\n%s", err, built)
	}

	if got := runConvertedInlineModule(t, dotnet, out); got != want || want == "" {
		t.Fatalf("go2cs differs from go:\n   go: %s\ngo2cs: %s", want, got)
	}
}
