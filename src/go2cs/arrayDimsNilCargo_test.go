// arrayDimsNilCargo_test.go - Gbtc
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
)

// One variable per shape. The variable's type is the nil's target type, which is all
// nilArrayPtrDims reads. Each want is the flat dims list golib's abi Elem rule consumes, as
// reflect.TypeOf((T)(nil)) needs it.
const nilArrayPtrDimsFixture = `package dims

type named [3]int32
type stop struct{ a [4]int32 }
type cyc [2]*cyc
type definedPtr *[4]int32

var (
	ptrArray          *[4]int32
	ptrArrayArray     *[2][3]int32
	ptrSliceArray     *[][4]int32
	ptrMapArray       *map[string][4]int32
	ptrMapPtrArray    *map[string]*[4]int32
	ptrArrayPtrArray  *[4]*[4]int32
	ptrArrayPtrSlice  *[4]*[]int32
	ptrChanArray      *chan [5]byte
	ptrSliceNamed     *[]named
	ptrNamed          *named
	ptrStop           *[]stop
	ptrMapKeyOnly     *map[[4]int32]int
	ptrSliceInt       *[]int
	ptrCycle          *cyc
	ptrDefined        definedPtr
	notAPointer       [4]int32
)
`

func TestNilArrayPtrDimsWalksTheElementChain(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "dims.go", nilArrayPtrDimsFixture, 0)

	if err != nil {
		t.Fatal(err)
	}

	config := types.Config{Importer: importer.Default()}
	pkg, err := config.Check("dims", fset, []*ast.File{file}, nil)

	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		want []int64
	}{
		{"ptrArray", []int64{4}},
		{"ptrArrayArray", []int64{2, 3}},
		{"ptrSliceArray", []int64{4}},
		{"ptrMapArray", []int64{4}},
		{"ptrMapPtrArray", []int64{4}},
		{"ptrArrayPtrArray", []int64{4, 4}},
		{"ptrArrayPtrSlice", []int64{4}},
		{"ptrChanArray", []int64{5}},
		// A named array is seen through Underlying: its emission's own length is never read back for
		// a nil.
		{"ptrSliceNamed", []int64{3}},
		{"ptrNamed", []int64{3}},
		// A named NON-array stops the walk: its own descriptor carries its fields' dims.
		{"ptrStop", nil},
		// Elem() of a map is its value, so the key's array is not walked.
		{"ptrMapKeyOnly", nil},
		{"ptrSliceInt", nil},
		// A named array that reaches itself is taken once. The unguarded walk never ends.
		{"ptrCycle", []int64{2}},
		// A DEFINED pointer emits as a wrapper struct with no NilBoxOfDims (see the file header).
		{"ptrDefined", nil},
		{"notAPointer", nil},
	}

	for _, tc := range cases {
		obj := pkg.Scope().Lookup(tc.name)

		if obj == nil {
			t.Fatalf("fixture has no %s", tc.name)
		}

		if got := nilArrayPtrDims(obj.Type()); !slices.Equal(got, tc.want) {
			t.Errorf("%s (%s): got %v, want %v", tc.name, obj.Type(), got, tc.want)
		}
	}

	if got := nilArrayPtrDims(nil); got != nil {
		t.Errorf("nil type: got %v, want nil", got)
	}
}

// One variable per shape for the KEY slot. The want is the key's flat dims list, as
// reflect.TypeOf((T)(nil)).Elem()...Key() needs it, or nil where the key slot cannot reach.
const nilArrayPtrKeyDimsFixture = `package dims

type quad [4]int32
type namedMap map[[2]int32]bool

var (
	ptrMapKey       *map[[2]int32]bool
	ptrPtrMapKey    **map[[3]byte]string
	ptrMapKeyQuad   *map[[2]quad]int
	ptrMapKeyNested *map[[2][3]int8]int
	ptrMapValueOnly *map[string][4]int32
	ptrSliceMapKey  *[]map[[2]int32]bool
	ptrMapKeyField  *map[struct{ A [3]byte }]bool
	ptrNamedMap     *namedMap
	notAPointer     map[[2]int32]bool
)
`

func TestNilArrayPtrKeyDimsReachesTheFirstMapThroughPointers(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "dims.go", nilArrayPtrKeyDimsFixture, 0)

	if err != nil {
		t.Fatal(err)
	}

	config := types.Config{Importer: importer.Default()}
	pkg, err := config.Check("dims", fset, []*ast.File{file}, nil)

	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		want []int64
	}{
		{"ptrMapKey", []int64{2}},
		// A pointer hands the key slot down to the pointer it points at.
		{"ptrPtrMapKey", []int64{3}},
		// The key's own walk sees through a named array, as nilPointeeDims does.
		{"ptrMapKeyQuad", []int64{2, 4}},
		{"ptrMapKeyNested", []int64{2, 3}},
		// No array in the key: nothing for the slot (the value's lengths ride the flat list).
		{"ptrMapValueOnly", nil},
		// A slice descriptor carries no key slot, so a map under it is out of reach.
		{"ptrSliceMapKey", nil},
		// A key whose array is a struct field is off the key's own walk.
		{"ptrMapKeyField", nil},
		// A defined map is a go2cs-gen wrapper, not map<K, V>: not walked.
		{"ptrNamedMap", nil},
		{"notAPointer", nil},
	}

	for _, tc := range cases {
		obj := pkg.Scope().Lookup(tc.name)

		if obj == nil {
			t.Fatalf("fixture has no %s", tc.name)
		}

		if got := nilArrayPtrKeyDims(obj.Type()); !slices.Equal(got, tc.want) {
			t.Errorf("%s (%s): got %v, want %v", tc.name, obj.Type(), got, tc.want)
		}
	}
}
