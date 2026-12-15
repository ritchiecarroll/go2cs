// outputFileNames_test.go - Gbtc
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

// A Go file whose stem lands in the hand-own companion name space (zap's
// zapcore/json_encoder_impl_test.go) is emitted under the collision-escaped stem, and every
// other stem is unchanged; goSourceFileName reads each one back.
func TestGoFileOutputStemEscapesHandOwnNameSpace(t *testing.T) {
	cases := []struct{ goFile, stem string }{
		{"json_encoder_impl_test.go", "json_encoder_Δimpl_test"},
		{"foo_impl.go", "foo_Δimpl"},
		{"z_impl.go", "z_Δimpl"},
		{"Foo_IMPL.go", "Foo_ΔIMPL"},
		{"dir/sub/eds_impl_test.go", "eds_Δimpl_test"},
		// Outside the predicate: unchanged.
		{"impl.go", "impl"},
		{"impl_test.go", "impl_test"},
		{"foo_impl_linux.go", "foo_impl_linux"},
		{"sort_impl_go121.go", "sort_impl_go121"},
		{"simpl.go", "simpl"},
		{"json_encoder.go", "json_encoder"},
		{"json_encoder_test.go", "json_encoder_test"},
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

// The guard: NO converted file name may match a hand-own predicate, in ANY of the instruments that
// hold one -- go2cs-gen's IsConvertedSourceFile (which skips every type in such a file: zap's
// 117 zapcore errors), the corpus deleting instrument, and the behavioral CNR checker. The suffixes
// are READ from those sources, so a predicate widened there without this converter following it
// fails here; and each one must be covered by handOwnCompanionStemSuffixes, or an escape is missing.
func TestConvertedOutputNeverMatchesHandOwnPredicate(t *testing.T) {
	type instrument struct {
		path    string
		pattern *regexp.Regexp
	}

	instruments := []instrument{
		{"../gen/go2cs-gen/Common.cs", regexp.MustCompile(`EndsWith\("(_impl[A-Za-z_]*\.cs)"`)},
		{"../reconvert-deletions.ps1", regexp.MustCompile(`-like '\*(_impl[A-Za-z_]*\.cs)'`)},
		{"../tests/Behavioral/check-tests-no-regression.ps1", regexp.MustCompile(`-like '\*(_impl[A-Za-z_]*\.cs)'`)},
	}

	var suffixes []string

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
			suffix := match[1]
			suffixes = append(suffixes, suffix)

			if !isHandOwnCompanionFileName("x" + suffix) {
				t.Errorf("%s holds hand-own suffix %q, which handOwnCompanionStemSuffixes does not cover", in.path, suffix)
			}
		}
	}

	goFiles := []string{
		"json_encoder_impl_test.go", "foo_impl.go", "z_impl.go", "Foo_IMPL.go", "x_Impl_Test.go",
		"impl.go", "foo_impl_linux.go", "plain.go", "plain_test.go",
	}

	for _, goFile := range goFiles {
		output := goFileOutputStem(goFile) + ".cs"

		if isHandOwnCompanionFileName(output) {
			t.Errorf("%s emits %s, inside the hand-own name space", goFile, output)
		}

		for _, suffix := range suffixes {
			if strings.HasSuffix(strings.ToLower(output), strings.ToLower(suffix)) {
				t.Errorf("%s emits %s, which matches hand-own suffix %q", goFile, output, suffix)
			}
		}
	}
}
