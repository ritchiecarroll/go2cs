// outputFileNames_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A Go file whose stem lands in go2cs-gen's non-converted name space (zap's
// zapcore/json_encoder_impl_test.go, a generated-code repository's table.g.go, a package_info.go) is
// emitted under the collision-escaped stem, and every other stem is unchanged; goSourceFileName reads
// each one back.
func TestGoFileOutputStemEscapesHandOwnNameSpace(t *testing.T) {
	cases := []struct{ goFile, stem string }{
		{"json_encoder_impl_test.go", "json_encoder_Δimpl_test"},
		{"foo_impl.go", "foo_Δimpl"},
		{"z_impl.go", "z_Δimpl"},
		{"Foo_IMPL.go", "Foo_ΔIMPL"},
		{"dir/sub/eds_impl_test.go", "eds_Δimpl_test"},
		{"table.g.go", "table.Δg"},
		{"Table.G.go", "Table.ΔG"},
		{"package_info.go", "Δpackage_info"},
		{"Package_Info.go", "ΔPackage_Info"},
		{"package_test_info.go", "Δpackage_test_info"},
		{"package_info_internal_test.go", "Δpackage_info_internal_test"},
		{"package_info_external_test.go", "Δpackage_info_external_test"},
		{"go2cs_test_host.go", "Δgo2cs_test_host"},
		{"package_init.go", "Δpackage_init"},
		{"Package_Init.go", "ΔPackage_Init"},
		{"sqlite.cgo.go", "sqlite.Δcgo"},
		{"package_init_internal_test.go", "Δpackage_init_internal_test"},
		{"package_init_external_test.go", "Δpackage_init_external_test"},
		// Outside the predicate: unchanged.
		{"impl.go", "impl"},
		{"impl_test.go", "impl_test"},
		{"foo_impl_linux.go", "foo_impl_linux"},
		{"sort_impl_go121.go", "sort_impl_go121"},
		{"simpl.go", "simpl"},
		{"json_encoder.go", "json_encoder"},
		{"json_encoder_test.go", "json_encoder_test"},
		{"g.go", "g"},
		{"foo_g.go", "foo_g"},
		{"table.gen.go", "table.gen"},
		{"package_info_linux.go", "package_info_linux"},
		{"my_package_info.go", "my_package_info"},
		{"go2cs_test_host_test.go", "go2cs_test_host_test"},
		{"package_init_test.go", "package_init_test"},
		{"cgo.go", "cgo"},
		{"x_cgo.go", "x_cgo"},
	}

	for _, c := range cases {
		if got := goFileOutputStem(c.goFile); got != c.stem {
			t.Errorf("goFileOutputStem(%q) = %q, want %q", c.goFile, got, c.stem)
		}

		if got, want := goSourceFileName(c.stem+".cs"), filepath.Base(c.goFile); got != want {
			t.Errorf("goSourceFileName(%q) = %q, want %q", c.stem+".cs", got, want)
		}
	}
}

// The guard: NO converted file name may fall where an instrument treats a C# file as NOT converted.
// go2cs-gen's IsConvertedSourceFile skips every type in such a file (zap's 117 zapcore errors; a
// table.g.go's types), and a converted package_info.go clobbers the metadata file. The generator's
// predicate is READ whole -- every EndsWith and every Equals in its body -- and must EQUAL the
// converter's two lists, so a predicate widened there without this converter following it fails
// here. The hand-own instruments (the corpus deleting instrument, the CNR checker and the census
// tools) hold a subset, and each of their suffixes must be covered.
func TestConvertedOutputNeverMatchesHandOwnPredicate(t *testing.T) {
	common, err := os.ReadFile("../gen/go2cs-gen/Common.cs")
	if err != nil {
		t.Fatalf("read Common.cs: %v", err)
	}

	// IsConvertedSourceFile holds what a file declares; the names are in IsUnmarkedSourceFile, which it asks first.
	if !regexp.MustCompile(`static bool IsConvertedSourceFile\([^)]*\) => IsUnmarkedSourceFile\(syntaxTree\) &&`).Match(common) {
		t.Fatalf("Common.cs: IsConvertedSourceFile does not ask IsUnmarkedSourceFile first -- re-point this guard")
	}

	body := regexp.MustCompile(`(?s)static bool IsUnmarkedSourceFile\(.*?\n    \}`).FindString(string(common))
	if body == "" {
		t.Fatalf("Common.cs: no IsUnmarkedSourceFile body -- the predicate moved; re-point this guard")
	}

	var genSuffixes, genStems []string

	for _, match := range regexp.MustCompile(`EndsWith\("([^"]+)\.cs"`).FindAllStringSubmatch(body, -1) {
		genSuffixes = append(genSuffixes, match[1])
	}

	for _, match := range regexp.MustCompile(`Equals\("([^"]+)\.cs"`).FindAllStringSubmatch(body, -1) {
		genStems = append(genStems, match[1])
	}

	sameSet := func(a, b []string) bool {
		a, b = append([]string(nil), a...), append([]string(nil), b...)
		slices.Sort(a)
		slices.Sort(b)

		return slices.Equal(a, b)
	}

	if !sameSet(genSuffixes, nonConvertedStemSuffixes) {
		t.Errorf("IsConvertedSourceFile rejects suffixes %q; nonConvertedStemSuffixes holds %q", genSuffixes, nonConvertedStemSuffixes)
	}

	if !sameSet(genStems, nonConvertedStems) {
		t.Errorf("IsConvertedSourceFile rejects stems %q; nonConvertedStems holds %q", genStems, nonConvertedStems)
	}

	// The names the converter writes itself, READ from their writers: a new synthetic file, or a
	// renamed one, without this list following it fails here.
	readWriter := func(path string, pattern *regexp.Regexp) []string {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}

		var names []string

		for _, match := range pattern.FindAllStringSubmatch(string(source), -1) {
			names = append(names, match[1])
		}

		if len(names) == 0 {
			t.Fatalf("%s: no converter-written name found by %s -- the writer moved; re-point this guard", path, pattern)
		}

		return names
	}

	writtenStems := readWriter("initOrderOperations.go", regexp.MustCompile(`const PackageInitFileName = "([^"]+)\.cs"`))
	writtenSuffixes := readWriter("cgoRoute.go", regexp.MustCompile(`packageName\+"(\.[A-Za-z]+)\.cs"`))

	// The -tests initializer's name is FORMATTED, not literal: read the format and the variant kinds
	// it is formatted with, and expand them.
	formats := readWriter("testConversion.go", regexp.MustCompile(`initFileName := fmt\.Sprintf\("([^"]+)\.cs", variantKind\)`))
	kinds := readWriter("testConversion.go", regexp.MustCompile(`variantKind :?= "([a-z]+)"`))

	for _, format := range formats {
		for _, kind := range kinds {
			writtenStems = append(writtenStems, fmt.Sprintf(format, kind))
		}
	}

	if !sameSet(writtenStems, converterWrittenStems) {
		t.Errorf("the converter writes stems %q; converterWrittenStems holds %q", writtenStems, converterWrittenStems)
	}

	if !sameSet(writtenSuffixes, converterWrittenStemSuffixes) {
		t.Errorf("the converter writes suffixes %q; converterWrittenStemSuffixes holds %q", writtenSuffixes, converterWrittenStemSuffixes)
	}

	type instrument struct {
		path    string
		pattern *regexp.Regexp
	}

	instruments := []instrument{
		{"../reconvert-deletions.ps1", regexp.MustCompile(`-like '\*(_impl[A-Za-z_]*\.cs)'`)},
		{"../tests/Behavioral/check-tests-no-regression.ps1", regexp.MustCompile(`-like '\*(_impl[A-Za-z_]*\.cs)'`)},
		{"refVerdictPublication.go", regexp.MustCompile(`HasSuffix\([^,]+, "(_impl[A-Za-z_]*\.cs)"\)`)},
		{"refLoweringCensus.go", regexp.MustCompile(`HasSuffix\([^,]+, "(_impl[A-Za-z_]*\.cs)"\)`)},
		{"internal/commentcensus/census.go", regexp.MustCompile(`HasSuffix\([^,]+, "(_impl[A-Za-z_]*\.cs)"\)`)},
		{"../handown-baseline.ps1", regexp.MustCompile(`EndsWith\('(_impl[A-Za-z_]*\.cs)'\)`)},
	}

	for _, in := range instruments {
		source, err := os.ReadFile(in.path)
		if err != nil {
			t.Fatalf("read %s: %v", in.path, err)
		}

		found := in.pattern.FindAllStringSubmatch(string(source), -1)
		if len(found) == 0 {
			t.Fatalf("%s: no hand-own suffix found by %s -- the predicate moved; re-point this guard", in.path, in.pattern)
		}

		for _, match := range found {
			if !isNonConvertedFileName("x" + match[1]) {
				t.Errorf("%s holds hand-own suffix %q, which nonConvertedStemSuffixes does not cover", in.path, match[1])
			}
		}
	}

	goFiles := []string{
		"json_encoder_impl_test.go", "foo_impl.go", "z_impl.go", "Foo_IMPL.go", "x_Impl_Test.go",
		"table.g.go", "Table.G.go", "package_info.go", "PACKAGE_INFO.go", "package_test_info.go",
		"package_info_internal_test.go", "package_info_external_test.go", "go2cs_test_host.go",
		"package_init.go", "Package_Init.go", "sqlite.cgo.go",
		"package_init_internal_test.go", "package_init_external_test.go",
		"impl.go", "foo_impl_linux.go", "plain.go", "plain_test.go", "g.go",
	}

	for _, goFile := range goFiles {
		output := goFileOutputStem(goFile) + ".cs"

		if isNonConvertedFileName(output) {
			t.Errorf("%s emits %s, inside the generator's non-converted name space", goFile, output)
		}

		if isConverterWrittenFileName(output) {
			t.Errorf("%s emits %s, a name the converter writes itself", goFile, output)
		}

		lower := strings.ToLower(output)

		for _, suffix := range genSuffixes {
			if strings.HasSuffix(lower, strings.ToLower(suffix)+".cs") {
				t.Errorf("%s emits %s, which IsConvertedSourceFile rejects by suffix %q", goFile, output, suffix)
			}
		}

		for _, stem := range genStems {
			if lower == strings.ToLower(stem)+".cs" {
				t.Errorf("%s emits %s, which IsConvertedSourceFile rejects by name", goFile, output)
			}
		}
	}
}

// The harnesses pair a .go with its .cs and .cs.target, and the converter's file name is theirs to
// follow: hosted behavioral-full went RED on "target mismatch: table_impl.cs" when the runner still
// derived table_impl.cs while the converter wrote table_Δimpl.cs. Every harness derives the name from
// ONE definition, src/tests/ConvertedFileNames.cs. This guard reads that file and requires the
// converter's suffix list and marker. It also refuses any harness site that derives a .cs from a .go
// by extension change instead.
func TestHarnessFileNamesFollowTheConverter(t *testing.T) {
	shared, err := os.ReadFile("../tests/ConvertedFileNames.cs")
	if err != nil {
		t.Fatalf("read the harness definition: %v", err)
	}

	for _, list := range []struct {
		name      string
		converter []string
	}{
		{"NonConvertedStemSuffixes", nonConvertedStemSuffixes},
		{"NonConvertedStems", nonConvertedStems},
		{"ConverterWrittenStemSuffixes", converterWrittenStemSuffixes},
		{"ConverterWrittenStems", converterWrittenStems},
	} {
		literal := regexp.MustCompile(list.name + ` = \[([^\]]*)\]`).FindStringSubmatch(string(shared))
		if literal == nil {
			t.Fatalf("ConvertedFileNames.cs: no %s list -- re-point this guard", list.name)
		}

		var harness []string

		for _, quoted := range regexp.MustCompile(`"([^"]*)"`).FindAllStringSubmatch(literal[1], -1) {
			harness = append(harness, quoted[1])
		}

		if strings.Join(harness, ",") != strings.Join(list.converter, ",") {
			t.Errorf("ConvertedFileNames.cs %s %q differ from the converter's %q", list.name, harness, list.converter)
		}
	}

	if !strings.Contains(string(shared), `CollisionMarker = "Δ"`) {
		t.Errorf("ConvertedFileNames.cs does not spell the converter's collision marker Δ")
	}

	sites := []string{
		"../tests/Behavioral/BehavioralRunner/Program.cs",
		"../tests/Behavioral/BehavioralTests/BehavioralTestBase.cs",
		"../tests/Behavioral/BehavioralTests/TargetComparisonTests.cs",
		"../tests/Performance/PerformanceRunner/Program.cs",
		"../tools/UpdateTestTargets/Program.cs",
	}

	byExtension := regexp.MustCompile(`ChangeExtension\([^)]*"\.cs"\)|GetFileNameWithoutExtension\([^)]*\)\}?\.cs|Replace\(\s*"\.go"\s*,\s*"\.cs"\s*\)`)

	// Every harness C# file is read, not a list of known ones: a NEW harness that pairs by extension
	// is the case this guard exists for. A directory holding a go.mod is a converted Go program
	// (a behavioral row, a performance case), not harness code, and is skipped with build output.
	for _, root := range []string{"../tests", "../tools"} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if entry.IsDir() {
				switch entry.Name() {
				case "bin", "obj", "Generated", ".vs":
					return filepath.SkipDir
				}

				if _, statErr := os.Stat(filepath.Join(path, "go.mod")); statErr == nil {
					return filepath.SkipDir
				}

				return nil
			}

			if filepath.Ext(path) != ".cs" || entry.Name() == "ConvertedFileNames.cs" {
				return nil
			}

			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}

			for i, line := range strings.Split(string(source), "\n") {
				if byExtension.MatchString(line) {
					t.Errorf("%s:%d derives a .cs from a .go by extension; use ConvertedFileNames.CsFileFor: %s", filepath.ToSlash(path), i+1, strings.TrimSpace(line))
				}
			}

			return nil
		})

		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}

	// The known pairing sites must still pair through the shared definition; a site that stopped
	// pairing at all would pass the scan above vacuously.
	for _, site := range sites {
		source, err := os.ReadFile(site)
		if err != nil {
			t.Fatalf("read %s: %v", site, err)
		}

		if !strings.Contains(string(source), "ConvertedFileNames.CsFileFor(") {
			t.Errorf("%s pairs no file through ConvertedFileNames.CsFileFor -- re-point this guard", site)
		}
	}
}
