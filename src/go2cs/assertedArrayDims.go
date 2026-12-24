// assertedArrayDims.go - Gbtc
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
	"strings"
)

// THE LENGTHS OF AN ASSERTED TYPE. A Go array's length is part of its type, and C# spells every `[N]E` as the one
// `array<E>`, so an assertion's C# type test matched any length: `v.([4]int)` of a [3]int succeeded, and `v.([][2]int)`
// of a [][3]int did. The assertion states the lengths, `v._<array<nint>>(4)`, and golib asks the value
// (builtin.SizedAssertions.cs, GoReflect.AssertedDims.cs).

// assertedDims returns the lengths of every unnamed array on t's element chain, outermost first, through slices,
// pointers, channels and map values, and those of the KEY of the first map the chain reaches. The chain ends at a named
// type, whose C# type is its own identity, and at anything else: a struct's fields, a func's signature (assertedSigArg)
// and a type parameter's own lengths are not on it. A map key behind a second map is not stated either.
func assertedDims(t types.Type) (dims []int64, keyDims []int64) {
	if t == nil {
		return nil, nil
	}

	if key := elementChainMapKey(t); key != nil {
		keyDims, _ = assertedDims(key)
	}

	for range 64 {
		switch e := types.Unalias(t).(type) {
		case *types.Array:
			dims = append(dims, e.Len())
			t = e.Elem()
		case *types.Slice:
			t = e.Elem()
		case *types.Pointer:
			t = e.Elem()
		case *types.Chan:
			t = e.Elem()
		case *types.Map:
			t = e.Elem()
		default:
			return dims, keyDims
		}
	}

	return dims, keyDims
}

// assertedDimsArgs renders the length arguments of an assertion to t, `2, 3` or `keyDims: [2], 3`, or "" when t has
// none. A type parameter that carries an array-dims companion passes its lengths, `Tᴀ.Dims`.
func (v *Visitor) assertedDimsArgs(t types.Type) string {
	if t == nil {
		return ""
	}

	if companion := v.arrayDimsCompanionFor(t); companion != "" {
		return companion + ".Dims"
	}

	// A type parameter whose constraint names one array length (constraintArrayLength.go): the lengths where the type
	// argument is an array, and none where it is a slice.
	if dims := v.constraintArrayDimsArgs(t); dims != "" {
		return fmt.Sprintf("GoArrayZero.DimsOf<%s>(%s)", v.getCSharpTypeName(t), dims)
	}

	dims, keyDims := assertedDims(t)
	var args []string

	if len(keyDims) > 0 {
		args = append(args, "keyDims: ["+renderDimsList(keyDims)+"]")
	}

	if len(dims) > 0 {
		args = append(args, renderDimsList(dims))
	}

	return strings.Join(args, ", ")
}

// assertedSigArg renders the signature lengths argument of an assertion to an unnamed func type, `"func([3])"`
// (golib's GoSigDims text), or "" when its signature holds no array.
func assertedSigArg(t types.Type) string {
	if t == nil {
		return ""
	}

	if sig := paramSigDims(t); sig != "" {
		return fmt.Sprintf("%q", sig)
	}

	return ""
}

// isPlainArrayLabel reports whether a type-switch label is an unnamed array whose one length is all it states: its
// type pattern tests `x.Length` in the guard.
func isPlainArrayLabel(t types.Type) bool {
	if t == nil {
		return false
	}

	if _, isArray := types.Unalias(t).(*types.Array); !isArray {
		return false
	}

	dims, keyDims := assertedDims(t)

	return len(dims) == 1 && len(keyDims) == 0
}
