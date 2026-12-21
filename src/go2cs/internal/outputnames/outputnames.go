// outputnames.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Package outputnames is THE definition of which C# file go2cs writes a Go source file to. The
// converter (src/go2cs/outputFileNames.go) and the comment census (internal/commentcensus) both name
// through it, the census to read a converted file's Go source back.
package outputnames

import (
	"path/filepath"
	"strings"
)

// go2cs-gen's IsConvertedSourceFile (Common.cs) decides which C# files hold CONVERTED code, and it
// skips every type declared in a file it rejects. It rejects a file by NAME in two ways, mirrored
// here exactly (TestConvertedOutputNeverMatchesHandOwnPredicate reads the predicate and requires it):
//
//   - a stem SUFFIX: `foo_impl.cs` / `foo_impl_test.cs` are hand-written companions by convention,
//     and `foo.g.cs` is generated output;
//   - an exact STEM: the converter's own metadata files (package_info.cs and its test variants) and
//     the -tests host.
//
// Both are matched case-insensitively, as the generator matches them.
var NonConvertedStemSuffixes = []string{"_impl_test", "_impl", ".g"}

var NonConvertedStems = []string{
	"package_info",
	"package_test_info",
	"package_info_internal_test",
	"package_info_external_test",
	"go2cs_test_host",
}

// The converter ITSELF writes files beside the converted ones, under names a Go file could also
// convert to; the converter's file then replaces the converted one and its declarations are gone
// (package_init.go: CS0103). Mirrored from the writers (TestConvertedOutputNeverMatchesHandOwnPredicate
// reads them):
//
//   - a stem SUFFIX: `<package>.cgo.cs`, the cgo bindings file (cgoRoute.go);
//   - an exact STEM: `package_init.cs`, the ordered package initializer (initOrderOperations.go),
//     and its -tests variants `package_init_internal_test.cs` / `package_init_external_test.cs`
//     (testConversion.go, built by Sprintf from the variant kind).
var ConverterWrittenStemSuffixes = []string{".cgo"}

var ConverterWrittenStems = []string{"package_init", "package_init_internal_test", "package_init_external_test"}

// reservedStems and reservedStemSuffixes are every name a converted file must not take: the
// generator's non-converted names and the converter's own.
var (
	reservedStems        = append(append([]string(nil), NonConvertedStems...), ConverterWrittenStems...)
	reservedStemSuffixes = append(append([]string(nil), NonConvertedStemSuffixes...), ConverterWrittenStemSuffixes...)
)

// CollisionMarker is the converter's collision-avoidance marker (getCollisionAvoidanceIdentifier).
const CollisionMarker = "Δ"

// OutputStem returns the C# file stem go2cs writes the Go source file goFile to: the Go
// stem, except that a stem landing in a reserved name -- the generator's non-converted names or a
// file the converter writes itself -- takes the collision marker, so its types are generated and it
// can never overwrite a hand-written companion, a metadata file or the converter's own output:
//
//   - a suffix match marks the suffix's token, after the separator that opens it -- zap's
//     `json_encoder_impl_test.go` is `json_encoder_Δimpl_test`, `table.g.go` is `table.Δg`;
//   - an exact match marks the whole stem -- `package_info.go` is `Δpackage_info`.
//
// Drop the Δ to read the Go file name back (GoSourceFileName).
func OutputStem(goFile string) string {
	stem := strings.TrimSuffix(filepath.Base(goFile), ".go")

	for _, exact := range reservedStems {
		if strings.EqualFold(stem, exact) {
			return CollisionMarker + stem
		}
	}

	for _, suffix := range reservedStemSuffixes {
		if cut := len(stem) - len(suffix); cut >= 0 && strings.EqualFold(stem[cut:], suffix) {
			// stem[cut] is the separator that opens the suffix; the marker goes after it.
			return stem[:cut+1] + CollisionMarker + stem[cut+1:]
		}
	}

	return stem
}

// GoSourceFileName is OutputStem's inverse: the Go file name a converted C# file
// (`<stem>.cs`) was written from.
func GoSourceFileName(csFile string) string {
	stem := strings.TrimSuffix(filepath.Base(csFile), ".cs")

	if rest, ok := strings.CutPrefix(stem, CollisionMarker); ok {
		for _, exact := range reservedStems {
			if strings.EqualFold(rest, exact) {
				return rest + ".go"
			}
		}
	}

	for _, suffix := range reservedStemSuffixes {
		escaped := suffix[:1] + CollisionMarker + suffix[1:]

		if cut := len(stem) - len(escaped); cut >= 0 && strings.EqualFold(stem[cut:], escaped) {
			return stem[:cut+1] + stem[cut+1+len(CollisionMarker):] + ".go"
		}
	}

	return stem + ".go"
}

// IsNonConvertedFileName reports whether a C# file name falls in the generator's non-converted
// name space, by the same rule go2cs-gen's IsConvertedSourceFile applies to a file name.
func IsNonConvertedFileName(csFile string) bool {
	stem := strings.TrimSuffix(filepath.Base(csFile), ".cs")

	for _, exact := range NonConvertedStems {
		if strings.EqualFold(stem, exact) {
			return true
		}
	}

	for _, suffix := range NonConvertedStemSuffixes {
		if cut := len(stem) - len(suffix); cut >= 0 && strings.EqualFold(stem[cut:], suffix) {
			return true
		}
	}

	return false
}

// IsConverterWrittenFileName reports whether a C# file name is one the converter writes itself.
func IsConverterWrittenFileName(csFile string) bool {
	stem := strings.TrimSuffix(filepath.Base(csFile), ".cs")

	for _, exact := range ConverterWrittenStems {
		if strings.EqualFold(stem, exact) {
			return true
		}
	}

	for _, suffix := range ConverterWrittenStemSuffixes {
		if cut := len(stem) - len(suffix); cut >= 0 && strings.EqualFold(stem[cut:], suffix) {
			return true
		}
	}

	return false
}
