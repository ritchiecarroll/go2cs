// arrayOfDimsCycle_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"
	"time"
)

// A named array that reaches itself again through a pointer. arrayOfDims with resolve=underlyingOf
// walked these forever and HUNG the converter. Each variable is the static type one of the three
// underlyingOf producers reads: the nil pointer cargo, the channel element cargo and the slice
// element cargo.
const arrayOfDimsCycleFixture = `package cyc

type A [2]*A                // the trie node shape: type node [256]*node
type B [2]struct{ p *B }    // a struct stops the walk: never looped, the guard does not fire
type C [2]*D                // a two-type cycle
type D [3]*C
type G[T any] [2]*G[T]      // a generic self-reference, compared by types.Identical
type E [4]int               // controls: no cycle anywhere
type F [2]*E

var (
	nilA     *A
	chanA    chan A
	sliceA   []A
	sliceB   []B
	nilC     *C
	chanD    chan D
	sliceGI  []G[int]
	nilF     *F
	chanF    chan F
	sliceE   []E
)
`

func TestArrayOfDimsEndsOnASelfReachingNamedArray(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "cyc.go", arrayOfDimsCycleFixture, 0)

	if err != nil {
		t.Fatal(err)
	}

	config := types.Config{Importer: importer.Default()}
	pkg, err := config.Check("cyc", fset, []*ast.File{file}, nil)

	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		producer func(types.Type) []int64
		want     []int64
	}{
		{"nilA", nilArrayPtrDims, []int64{2}},
		{"chanA", chanElemArrayDims, []int64{2}},
		{"sliceA", sliceElemArrayDims, []int64{2}},
		{"sliceB", sliceElemArrayDims, []int64{2}},
		{"nilC", nilArrayPtrDims, []int64{2, 3}},
		{"chanD", chanElemArrayDims, []int64{3, 2}},
		{"sliceGI", sliceElemArrayDims, []int64{2}},
		// Controls: walks that ended before the guard keep exactly their dims.
		{"nilF", nilArrayPtrDims, []int64{2, 4}},
		{"chanF", chanElemArrayDims, []int64{2, 4}},
		{"sliceE", sliceElemArrayDims, []int64{4}},
	}

	// Every case runs at once under one deadline, so a hang reads as a FAIL rather than a stuck run.
	// A walk that never ends leaks its goroutine; the failing test reports it and the process exit
	// reclaims it. A walk that ends takes microseconds.
	type result struct {
		index int
		dims  []int64
	}

	done := make(chan result, len(cases))

	for i, tc := range cases {
		obj := pkg.Scope().Lookup(tc.name)

		if obj == nil {
			t.Fatalf("fixture has no %s", tc.name)
		}

		go func() { done <- result{i, tc.producer(obj.Type())} }()
	}

	ended := make([]bool, len(cases))
	deadline := time.After(2 * time.Second)

	for range cases {
		select {
		case r := <-done:
			ended[r.index] = true
			tc := cases[r.index]

			if !slices.Equal(r.dims, tc.want) {
				t.Errorf("%s: got %v, want %v", tc.name, r.dims, tc.want)
			}
		case <-deadline:
			for i, tc := range cases {
				if !ended[i] {
					t.Errorf("%s: the dims walk did not end within 2s", tc.name)
				}
			}

			return
		}
	}
}
