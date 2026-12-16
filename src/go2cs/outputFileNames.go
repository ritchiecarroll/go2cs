// outputFileNames.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import "go2cs/internal/outputnames"

// The converter's output file names are defined ONCE, in internal/outputnames, which the comment
// census also reads through; these names keep the converter's call sites and guards unchanged.
var (
	nonConvertedStemSuffixes = outputnames.NonConvertedStemSuffixes
	nonConvertedStems        = outputnames.NonConvertedStems

	converterWrittenStemSuffixes = outputnames.ConverterWrittenStemSuffixes
	converterWrittenStems        = outputnames.ConverterWrittenStems
)

// goFileOutputStem returns the C# file stem go2cs writes the Go source file goFile to
// (outputnames.OutputStem).
func goFileOutputStem(goFile string) string { return outputnames.OutputStem(goFile) }

// goSourceFileName reads the Go file name back from a converted C# file name
// (outputnames.GoSourceFileName).
func goSourceFileName(csFile string) string { return outputnames.GoSourceFileName(csFile) }

// isNonConvertedFileName reports whether a C# file name falls where go2cs-gen does not treat a file
// as converted (outputnames.IsNonConvertedFileName).
func isNonConvertedFileName(csFile string) bool { return outputnames.IsNonConvertedFileName(csFile) }

// isConverterWrittenFileName reports whether a C# file name is one the converter writes itself
// (outputnames.IsConverterWrittenFileName).
func isConverterWrittenFileName(csFile string) bool {
	return outputnames.IsConverterWrittenFileName(csFile)
}
