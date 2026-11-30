// packageInitChain_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the <PackageInitializers> section of package_info.cs (applyPackageInitChainSection): a second conversion over
// its own output writes the same file, a file written with an earlier wording of the section's comment loses that
// comment rather than keeping it beside the new one, the section before it keeps its marker, and a package that stops
// emitting the chain loses the whole section.
package main

import (
	"strings"
	"testing"
)

func TestPackageInitChainSectionIsRebuiltInPlace(t *testing.T) {
	savedEmits, savedMain := packageEmitsInitChain, packageInitChainMain
	t.Cleanup(func() { packageEmitsInitChain, packageInitChainMain = savedEmits, savedMain })

	skeleton := []string{
		"public static partial class main_package",
		"{",
		"    // <TypeAccessibility>",
		"    // </TypeAccessibility>",
		"",
		"    // <ImportInitializers>",
		"    // </ImportInitializers>",
		"}",
	}

	count := func(lines []string, text string) int {
		return strings.Count(strings.Join(lines, "\n"), text)
	}

	for _, main := range []bool{true, false} {
		packageEmitsInitChain, packageInitChainMain = true, main

		once := applyPackageInitChainSection(append([]string(nil), skeleton...), false)
		twice := applyPackageInitChainSection(append([]string(nil), once...), false)

		if strings.Join(once, "\n") != strings.Join(twice, "\n") {
			t.Fatalf("main=%v: a second conversion changed the file:\n%s\n---\n%s", main, strings.Join(once, "\n"), strings.Join(twice, "\n"))
		}

		if count(once, "<PackageInitializers>") != 1 || count(once, "// </TypeAccessibility>") != 1 {
			t.Fatalf("main=%v: want one section after the TypeAccessibility marker:\n%s", main, strings.Join(once, "\n"))
		}

		// An earlier wording of the comment: replace the prose lines with other text of a different length.
		var older []string

		for _, line := range once {
			if isPackageInitChainProse(line) {
				continue
			}

			if strings.Contains(line, "<PackageInitializers>") {
				older = older[:len(older)-1] // the blank line between the prose and the marker
				older = append(older, "    // An older comment.", "", line)
				continue
			}

			older = append(older, line)
		}

		rebuilt := applyPackageInitChainSection(older, false)

		if count(rebuilt, "An older comment") != 0 || strings.Join(rebuilt, "\n") != strings.Join(once, "\n") {
			t.Fatalf("main=%v: the older comment was kept:\n%s", main, strings.Join(rebuilt, "\n"))
		}

		packageEmitsInitChain = false
		retired := applyPackageInitChainSection(append([]string(nil), once...), false)

		if strings.Join(retired, "\n") != strings.Join(skeleton, "\n") {
			t.Fatalf("main=%v: retiring the section left:\n%s", main, strings.Join(retired, "\n"))
		}
	}
}
