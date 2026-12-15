// outputFileNames.go - Gbtc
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
)

// hand-own companion suffixes: a C# file whose stem ends in one of these is HAND-WRITTEN by
// convention (`foo_impl.cs` beside the converted `foo.cs`). go2cs-gen's IsConvertedSourceFile
// (Common.cs) skips every type declared in such a file, and the corpus tooling treats it as a
// file the converter never writes. Matched case-insensitively, as the generator matches them.
var handOwnCompanionStemSuffixes = []string{"_impl_test", "_impl"}

// goFileOutputStem returns the C# file stem go2cs writes the Go source file goFile to: the Go
// stem, except that a stem landing in the hand-own companion name space (zap's
// `json_encoder_impl_test.go`) takes the converter's collision marker on the colliding token,
// `json_encoder_Δimpl_test` -- so its types are generated and it can never overwrite a
// hand-written companion. Drop the Δ to read the Go file name back (goSourceFileName).
func goFileOutputStem(goFile string) string {
	stem := strings.TrimSuffix(filepath.Base(goFile), ".go")

	for _, suffix := range handOwnCompanionStemSuffixes {
		if cut := len(stem) - len(suffix); cut >= 0 && strings.EqualFold(stem[cut:], suffix) {
			// stem[cut] is the '_' that opens the suffix; the Δ goes after it, on the token.
			return stem[:cut+1] + "Δ" + stem[cut+1:]
		}
	}

	return stem
}

// goSourceFileName is goFileOutputStem's inverse: the Go file name a converted C# file
// (`<stem>.cs`) was written from.
func goSourceFileName(csFile string) string {
	stem := strings.TrimSuffix(filepath.Base(csFile), ".cs")

	for _, suffix := range handOwnCompanionStemSuffixes {
		escaped := "_Δ" + suffix[1:]

		if cut := len(stem) - len(escaped); cut >= 0 && strings.EqualFold(stem[cut:], escaped) {
			return stem[:cut+1] + stem[cut+len("_Δ"):] + ".go"
		}
	}

	return stem + ".go"
}

// isHandOwnCompanionFileName reports whether a C# file name falls in the hand-own companion
// name space, by the same rule go2cs-gen's IsConvertedSourceFile applies.
func isHandOwnCompanionFileName(csFile string) bool {
	stem := strings.TrimSuffix(filepath.Base(csFile), ".cs")

	for _, suffix := range handOwnCompanionStemSuffixes {
		if cut := len(stem) - len(suffix); cut >= 0 && strings.EqualFold(stem[cut:], suffix) {
			return true
		}
	}

	return false
}
