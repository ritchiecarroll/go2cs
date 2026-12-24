// typeLiteralConstraint_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards exprIsTypeConstraint for a type literal that stands alone in a constraint: a slice is a term, as the behavioral
// row TypeLiteralConstraint runs it, and an array keeps the compile error, CS0527. A generic struct's field of a type
// parameter with an array for its argument is an array of length 0 in a keyed literal and in make, with no message.

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAnArrayAloneInAConstraintIsNoTerm(t *testing.T) {
	const source = `package main

type Bytes interface{ []byte }
type Quad interface{ [4]byte }
type Holder interface{ struct{ A [2]int } }
type Point interface{ struct{ X, Y int } }

func main() {}
`

	text := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "literals", map[string]string{"main.go": source}), "main.cs"))

	for name, isTerm := range map[string]bool{"Bytes": true, "Point": true, "Quad": false, "Holder": false} {
		declaration := text[strings.Index(text, "partial interface "+name):]
		declaration = declaration[:strings.Index(declaration, "{")]

		if hasBase := strings.Contains(declaration, " :"); hasBase == isTerm {
			t.Errorf("%s: a term of the constraint is %v, want %v:\n%s", name, !hasBase, isTerm, declaration)
		}
	}
}
