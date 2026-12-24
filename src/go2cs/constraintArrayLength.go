// constraintArrayLength.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// A CONSTRAINT THAT NAMES ONE ARRAY LENGTH says what no C# type does: with `[T ~[5]int]`, or `[T []int | [5]int]`, an
// unnamed array type argument has length 5 and no other, so the zero value of a T can be built wherever generic code or a
// generic struct holds one, and no array-dims companion has to carry the length (arrayDimsCompanion.go):
//
//	T zero = GoArrayZero.Of<T>(5);
//	internal T val = GoArrayZero.Of<T>(5);     // a field: go2cs-gen's constructors keep this initializer
//
// golib builds the array for an unnamed array T only: a slice's zero stays nil and a named array knows its own length.

// constraintArrayDims returns the dims every unnamed array type argument of the type parameter t has, outermost first,
// or nil when t is no type parameter, when its type set names no array, arrays of several lengths, or anything beside its
// terms, or when an element is known only as a type argument itself (`~[2]E`), whose own length the dims cannot say.
func (v *Visitor) constraintArrayDims(t types.Type) []int64 {
	typeParam, isParam := types.Unalias(t).(*types.TypeParam)

	if !isParam || !typeParamMayBeUnnamedArray(typeParam) {
		return nil
	}

	var dims []int64

	for _, term := range typeParamTermTypes(typeParam) {
		array, isArray := term.Underlying().(*types.Array)

		if !isArray {
			continue
		}

		termDims, elem := unnamedArrayDims(array)

		// `[A ~[2]B, B ~[3]int]`: an A of unnamed arrays has the lengths of both.
		termDims = append(termDims, v.constraintArrayDims(elem)...)

		if params, _ := v.unsizedZeroParams(elem); len(params) > 0 || dims != nil && !slices.Equal(dims, termDims) {
			return nil
		}

		dims = termDims
	}

	return dims
}

// unnamedArrayDims returns the lengths of an array and of the unnamed arrays its elements are, outermost first, and the
// element they end at.
func unnamedArrayDims(array *types.Array) (dims []int64, elem types.Type) {
	for {
		dims, elem = append(dims, array.Len()), array.Elem()

		inner, isArray := types.Unalias(elem).(*types.Array)

		if !isArray {
			return dims, elem
		}

		array = inner
	}
}

// constraintArrayDimsArgs renders constraintArrayDims as an argument list, `2, 3`, or "".
func (v *Visitor) constraintArrayDimsArgs(t types.Type) string {
	dims := v.constraintArrayDims(t)
	args := make([]string, len(dims))

	for i, dim := range dims {
		args[i] = strconv.FormatInt(dim, 10)
	}

	return strings.Join(args, ", ")
}

// constraintArrayZero renders the zero value of a type parameter whose constraint names one array length, or "".
func (v *Visitor) constraintArrayZero(t types.Type) string {
	if args := v.constraintArrayDimsArgs(t); args != "" {
		return fmt.Sprintf("GoArrayZero.Of<%s>(%s)", v.getCSharpTypeName(t), args)
	}

	return ""
}
