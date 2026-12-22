// dotImportAssign_test.go - Gbtc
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

// TestDotImportedVariableIsAssigned holds that an assignment to a variable of a dot-imported package stores in that
// variable. `var Count = 5;` builds, and the store is lost.
func TestDotImportedVariableIsAssigned(t *testing.T) {
	emitted := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "dia", map[string]string{
		"lib/lib.go": "package lib\n\nvar Count int\n\nvar Err error\n",
		"dia.go": `package dia

import . "example.com/dia/lib"

func pair() (int, error) { return 7, nil }

func set() {
	Count = 5
	Count += 2
	Count, Err = pair()
	for Count = range 3 {
	}
	if Count = 6; Count > 2 {
		Err = nil
	}
}

func declare() int {
	Count := 8
	Count = 9
	return Count
}
`}), "dia.cs"))

	for _, want := range []string{"    Count = 5;", "    Count += 2;", "    (Count, Err) = pair();", "    Count = 6;", "    nint Count = 8;", "    Count = 9;"} {
		if !strings.Contains(emitted, want) {
			t.Errorf("missing %q", want)
		}
	}

	if n := strings.Count(emitted, "var Count") + strings.Count(emitted, "nint Count"); n != 1 || strings.Contains(emitted, "var Err") {
		t.Errorf("%d declarations of Count, want declare's alone", n)
	}

	if t.Failed() {
		t.Log(emitted)
	}
}

// TestDotImportedVariableAddress holds that a pointer to a variable of a dot-imported package, or into one, leads to that
// variable, as `lib.ᏑCount` does for a qualified name. `Ꮡ(Count)` builds, and points to a copy.
func TestDotImportedVariableAddress(t *testing.T) {
	emitted := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "dva", map[string]string{
		"lib/lib.go": `package lib

type Pt struct{ X int }

func (p *Pt) Tag() *Pt { return p }

var (
	Count int
	Names []string
	Where Pt
	Arr   [3]Pt
	// Tag shares its name with a method.
	Tag int
)
`,
		"dva.go": `package dva

import . "example.com/dva/lib"

func take() (*int, *[]string, *Pt, *int, *Pt, *int, *int) {
	return &Count, &Names, &Where, &Where.X, &Arr[1], &Arr[2].X, &Tag
}

func methodValue() func() *Pt { return Where.Tag }

func local() *int {
	Count := 1
	return &Count
}
`}), "dva.cs"))

	for _, want := range []string{
		"return (ᏑCount, ᏑNames, ᏑWhere, ᏑWhere.ᏑX, ᏑArr.at<lib.Pt>(1), ᏑArr.at<lib.Pt>(2).ᏑX, ᏑTag);",
		"return ᏑWhere.Tag;",
		"ref var Count = ref heap<nint>(1, out var ᏑCount);",
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("missing %q", want)
		}
	}

	if t.Failed() {
		t.Log(emitted)
	}
}
