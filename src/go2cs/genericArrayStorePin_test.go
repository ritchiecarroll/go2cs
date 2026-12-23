// genericArrayStorePin_test.go - Gbtc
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

const genericArrayStoreFixture = `package gas

func set[T any](p *T, v T) { *p = v }

func fill[T any](s []T, v T) { s[0] = v }

func setArray[T ~[2]int](p *T, v T) { *p = v }

func Use() (a [2]int) {
	set(&a, [2]int{8, 9})
	fill([][2]int{a}, a)
	setArray(&a, [2]int{5, 5})
	return
}
`

// TestGenericArrayStoreReplacesTheStorage pins the emission behind the Known issues entry "A generic function that stores
// an array leaves an earlier slice of it on the old values": a store through an unconstrained type parameter puts the new
// value's storage in place, where one constrained to an array copies into the storage that is there, as Go does. When the
// first two forms change, compare the entry's example with go run again, and retire the entry if Go's answer is given.
func TestGenericArrayStoreReplacesTheStorage(t *testing.T) {
	emitted := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "gas", map[string]string{"gas.go": genericArrayStoreFixture}), "gas.cs"))

	for _, want := range []string{
		"set<T>(ref T p, T v) { p = v.ΔCopy(); }",
		"fill<T>(slice<T> s, T v) { s[0] = v.ΔCopy(); }",
		"{ global::go.golib.GoValueAssign.CopyInto(ref p, v); }",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("missing %s", want)
		}
	}

	if t.Failed() {
		t.Log(emitted)
	}
}
