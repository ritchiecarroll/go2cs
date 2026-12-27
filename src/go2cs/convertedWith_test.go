// convertedWith_test.go - Gbtc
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
	"slices"
	"strconv"
	"strings"
	"testing"

	"go2cs/internal/releasestamp"
)

// go.lib's GoCheckConvertedWith target reads three things this converter writes: the property, the marker of a generated
// Directory.Build.targets, and the attribute that tells 1.26.12.1's from an older one. They live in two languages, so a
// rename on one side would leave the check reading nothing, with no error. This holds the two sides together.
func TestGoLibReadsWhatTheConverterRecords(t *testing.T) {
	path := filepath.Join("..", "core", "golib", "buildTransitive", "go.lib.targets")
	contents, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	marker := strings.TrimSuffix(strings.TrimPrefix(generatedBuildFileMarker, "<!-- "), " -->")

	for what, want := range map[string]string{
		"the record":                "$(" + convertedWithProperty + ")",
		"the converted project":     "$(" + inputDigestProperty + ")",
		"the generated file marker": "Contains('" + marker + "')",
		"the 1.26.12.1 attribute":   "Contains('" + strings.ReplaceAll(unrecordedTargetsTrait, `"`, "&quot;") + "')",
	} {
		if !strings.Contains(string(contents), want) {
			t.Errorf("%s does not read %s as %s", path, what, want)
		}
	}
}

// A project this converter writes must pass the check of the go.lib it is built with: a break floor above the converter's
// own stamp would stop every fresh conversion and tell its owner to convert again.
func TestTheBreakFloorIsNotAboveThisConverter(t *testing.T) {
	contents, err := os.ReadFile(filepath.Join("..", "core", "golib", "buildTransitive", "go.lib.targets"))

	if err != nil {
		t.Fatal(err)
	}

	floor := regexp.MustCompile(`<GoBreakFloor>([0-9.]+)</GoBreakFloor>`).FindStringSubmatch(string(contents))

	if floor == nil {
		t.Fatal("go.lib.targets states no <GoBreakFloor>")
	}

	stamp := strings.TrimSuffix(converterStamp(), releasestamp.DevelopmentSuffix)
	numbers := func(version string) (parts []int) {
		for _, part := range strings.Split(version, ".") {
			n, err := strconv.Atoi(part)

			if err != nil {
				t.Fatalf("%q is no version: %v", version, err)
			}

			parts = append(parts, n)
		}

		return parts
	}

	if slices.Compare(numbers(stamp), numbers(floor[1])) < 0 {
		t.Errorf("GoBreakFloor is %s and this converter records %s: go.lib would refuse what it converts", floor[1], converterStamp())
	}
}
