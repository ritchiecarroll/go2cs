// fieldDimsCargo.go - Gbtc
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
	"unicode/utf8"
)

// A Go array's LENGTH is part of its type and the managed emission cannot hold it -- `[2]string`
// and `[3]string` are one `array<@string>` -- so the length travels as descriptor cargo from
// whichever source knew it (see emitGoArrayDimsAttribute and arrayZeroValueArgs). For a struct
// FIELD that source has always been the field's own ZERO VALUE: the converter emits `= new(2)` and
// GoReflect.FieldArrayDims measures it off a cached zero instance of the declaring struct.
//
// That route reaches an array the field IS. It reaches nothing an array is BEHIND:
//
//   - `N *[3]float64` -- the zero instance's field is a nil `ж<array<float64>>`, and a nil pointer
//     has no pointee to measure. Every pointer depth is the same case (`***[3]int`).
//   - `Marr map[[2]string][2]*float64` -- the zero instance's field is a nil map, and even a
//     populated one reveals nothing: a map ENTRY is a value, and Key()/Elem() answer for the TYPE.
//
// Both are ordinary shapes at a DECODE TARGET, which is exactly a struct nothing has populated yet:
// encoding/gob reaches both through `reflect.Type.Field(i)` while filling a fresh value, reads
// `t.Len()` off the array it lands on (compatibleType, decode.go:1058) and off `mtyp.Key()` /
// `mtyp.Elem()` (decodeMap), and rejects the wire when the length answers 0. So the datum has to be
// IN the emitted C#, which is the same conclusion the func-parameter position reached: a type-only
// position has no value and no initializer, and an attribute is what is left.
//
// Two attributes, named for the accessor each feeds:
//
//   - `[GoArrayDims(...)]` -- what `Elem()` hands down. The meaning is unchanged from the parameter
//     position and from the descriptor's own carried dims: an array's own tail, a POINTER's
//     pointee, a MAP's element. One stamp covers any pointer depth, because a pointer hands its
//     cargo down UNSHIFTED at every hop.
//   - `[GoMapKeyDims(...)]` -- what `Key()` hands down, a map type's second accessor and the one
//     with no slot in the rule above.
//
// What is deliberately NOT stamped, and why:
//
//   - a field that IS an array. Its `= new(N)` initializer already carries the length, through a
//     route that also survives a copy; stamping it would duplicate the datum and churn every
//     array-bearing struct in the corpus for nothing.
//   - a DEFINED array or map type (`type Board [3]int`, `type Set map[[2]string]bool`), for the
//     reason a defined CHANNEL type carries no direction: its managed form is a go2cs-gen wrapper
//     rather than `array<T>`/`map<K,V>`. An ALIAS for one IS its target and is stamped
//     (types.Unalias resolves it). This is the same one-sentence boundary the chan-direction cargo
//     draws -- aliases resolve, defined types do not.
//   - a second level of KEY -- `map[K]map[[2]string]V` -- or a func field's parameters. The cargo has
//     exactly one Key() slot, so a second level has nowhere to live, and no measured consumer asks (the
//     r39d rule). The array under a second container (`[][][2]int`, `map[K][][2]int`) IS stamped: the
//     Elem() slot is a flat list. The one exception for a key is the KEY of the first map
//     a slice, array or channel field's element chain reaches (`[]map[[2]int]bool`): the container
//     has no key of its own, so its Key() slot carries that map's (elementChainMapKeyDims), as a
//     defined container's declaration does, because without it reflect panicked on Key().Len().

// fieldCargoDims returns the array dims a struct field of type t must carry so the reflection
// bridge can answer for the arrays its type reaches through a hop with no value to measure:
// elemDims is what Elem() hands down, keyDims what Key() does. Both are empty for a field whose
// type reaches no such array.
func fieldCargoDims(t types.Type) (elemDims []int64, keyDims []int64) {
	if t == nil {
		return nil, nil
	}

	resolved := types.Unalias(t)
	behindPointer := false

	// A pointer of ANY depth is one hop as far as the cargo is concerned: each Elem() hands the
	// dims down unshifted, so `***[3]int` and `*[3]int` carry the identical stamp.
	for {
		pointer, isPointer := resolved.(*types.Pointer)

		if !isPointer {
			break
		}

		behindPointer = true
		resolved = types.Unalias(pointer.Elem())
	}

	switch core := resolved.(type) {
	case *types.Array:
		// Only a POINTEE needs the stamp; a field that is itself an array is carried by the
		// `= new(N)` initializer the generated parameterless constructor runs -- unless a ZERO
		// length sits above an inner array. `new(0, () => new(1042))` builds no element, so the zero
		// instance measures [0] and every length below it is lost (modernc libc's TBF_ctx.FPS,
		// `[0][1042]TBF_word`, which left the struct's Go layout unproven). That field carries its
		// own dims, and GoReflect.FieldArrayDims reads a stamp before it measures. A POINTER inside
		// the chain is the same case one level over: `[4]*[4]int` builds four nil pointers, so the
		// zero instance measures [4] and the length behind the pointer is lost. The initializer
		// builds exactly goArrayDims's nested arrays, so a chain longer than that is stamped.
		if dims := fieldElemDims(core); behindPointer || zeroLengthAboveAnArray(dims) || len(dims) > len(goArrayDims(core)) {
			elemDims = dims
		}

		keyDims = elementChainMapKeyDims(core.Elem())
	case *types.Map:
		elemDims = fieldElemDims(core.Elem())
		keyDims = fieldElemDims(core.Key())
	case *types.Slice:
		// The map ELEMENT's case again, for the same reason and with the same remedy: a slice's
		// element is a TYPE-only position. An empty or nil `[][6]uint8` has no element to measure,
		// and a populated one does not help -- Elem() answers for the TYPE, not for whichever
		// element happened to be present. So the length has to be in the emitted C#.
		//
		// Without this case `[][6]uint8` and `[][8]uint8` reach the bridge carrying no dims, key
		// identically, and intern as ONE canonical reflect.Type. That defeats DeepEqual's own
		// `if v1.Type() != v2.Type()` guard and makes it answer TRUE for two values of different Go
		// types -- a wrong answer, not a wrong name. See docs/phase4/DESIGN-descriptor-cargo.md.
		//
		// An array under a second container (`[][][2]float64`, a GeoJSON polygon) is on the same flat list: each
		// Elem() hands it down unshifted until the array consumes it.
		elemDims = fieldElemDims(core.Elem())

		keyDims = elementChainMapKeyDims(core.Elem())
	case *types.Chan:
		// And once more, one accessor over: a channel's element is a type-only position too, so
		// `chan [3]int` loses its element's length exactly as the slice field did.
		elemDims = fieldElemDims(core.Elem())
		keyDims = elementChainMapKeyDims(core.Elem())
	}

	return elemDims, keyDims
}

// elementChainMapKeyDims returns the KEY dims of the first map a slice, array or channel field's element chain
// reaches through unnamed slices, arrays, channels and pointers (`F []map[[2]int]bool`, `A [2]map[[4]int]bool`,
// `N [][]map[[5]int]bool`), or nil when the chain reaches no map or that map's key holds no unnamed array. A
// container has no key of its own, so its Key() slot is free to carry the key of the map below it: golib hands it
// down through each Elem() (abi.Elem) until the map consumes it. The walk stops at a named type, which carries its
// own (a defined container's key dims, definedContainerKeyDims), and at the first map, whose own key the slot is: a
// map in that map's VALUE is the second level the slot cannot hold.
func elementChainMapKeyDims(elem types.Type) []int64 {
	if key := elementChainMapKey(elem); key != nil {
		return fieldElemDims(key)
	}

	return nil
}

// elementChainMapKey returns the key type of the first map elem's chain of unnamed slices, arrays, channels and
// pointers reaches, or nil when it reaches a named type or anything else first.
func elementChainMapKey(elem types.Type) types.Type {
	t := elem

	for range 64 {
		switch e := types.Unalias(t).(type) {
		case *types.Array:
			t = e.Elem()
		case *types.Slice:
			t = e.Elem()
		case *types.Pointer:
			t = e.Elem()
		case *types.Chan:
			t = e.Elem()
		case *types.Map:
			return e.Key()
		default:
			return nil
		}
	}

	return nil
}

// zeroLengthAboveAnArray reports whether a zero length appears anywhere but the innermost position
// of dims: the shape whose zero value has no element from which the inner lengths could be measured.
func zeroLengthAboveAnArray(dims []int64) bool {
	for _, dim := range dims[:max(len(dims)-1, 0)] {
		if dim == 0 {
			return true
		}
	}

	return false
}

// fieldElemDims returns the array lengths a container field hands down through Elem(): every length its element chain
// holds, in order, through the slices, maps, channels and pointers between two arrays (`[][5][]map[K][5]V` is [5, 5]),
// which is the list a creation site records (containerElemDims), so a field and a value name one type. A chain that
// ends in a type parameter answers the lengths of its first run of arrays.
func fieldElemDims(elem types.Type) []int64 {
	if dims := elementChainArrayDims(elem); len(dims) > 0 {
		return dims
	}

	return elementArrayDims(elem)
}

// elementArrayDims returns the dims a CONTAINER's element position must carry -- the array the
// element is, or the array a pointer chain from it reaches. A pointer hands its cargo down
// unshifted at every hop, so `[]*[3]int` and `[][3]int` carry the identical stamp and each accessor
// takes back its own share on the way out.
//
// It stops at one container; fieldElemDims walks the further ones (elementChainArrayDims).
func elementArrayDims(elem types.Type) []int64 {
	resolved := types.Unalias(elem)

	for {
		pointer, isPointer := resolved.(*types.Pointer)

		if !isPointer {
			break
		}

		resolved = types.Unalias(pointer.Elem())
	}

	if array, isArray := resolved.(*types.Array); isArray {
		return arrayOfDims(array, types.Unalias)
	}

	return nil
}

// emitFieldDims renders the descriptor cargo a struct field declaration carries, or "" for each part the
// field's type does not reach: the element dims as the dims comment written directly before the field's
// type (`internal /*[3]*/ ж<array<nint>> p;`, dimsComment), and the map KEY dims as the dims comment written
// directly before the map's KEY type argument (`internal map</*[2]*/ array<@string>, nint> m;`,
// withMapKeyDims). go2cs-gen records both on the struct (docs/PLAN-marker-comment-parity.md, 5.4 and
// section 11).
func emitFieldDims(t types.Type) (keyComment, elemComment string) {
	elemDims, keyDims := fieldCargoDims(t)

	if len(keyDims) > 0 {
		keyComment = dimsComment(keyDims)
	}

	if len(elemDims) > 0 {
		elemComment = dimsComment(elemDims)
	}

	return keyComment, elemComment
}

// withMapKeyDims writes keyComment directly before the KEY type argument of the first `map<` in a field's C# type
// (`ж<map</*[2]*/ array<@string>, nint>>`), the one position go2cs-gen reads it from. ok is false when the type
// spells no map, which an alias's name would not; the caller keeps the [GoMapKeyDims] attribute then.
func withMapKeyDims(typeName string, keyComment string) (string, bool) {
	for start := 0; start < len(typeName); {
		index := strings.Index(typeName[start:], "map<")

		if index < 0 {
			break
		}

		index += start

		if previous, _ := utf8.DecodeLastRuneInString(typeName[:index]); index == 0 || !isIdentifierRune(previous) {
			return typeName[:index+len("map<")] + keyComment + typeName[index+len("map<"):], true
		}

		start = index + len("map<")
	}

	return typeName, false
}

// renderDimsList renders array dimensions as C# attribute arguments, outermost first.
func renderDimsList(dims []int64) string {
	values := make([]string, len(dims))

	for i, dim := range dims {
		values[i] = fmt.Sprintf("%d", dim)
	}

	return strings.Join(values, ", ")
}

// withSliceKeyDims wraps an unnamed slice CREATION whose element chain reaches a map with an unnamed array key in
// GoReflect.WithElemKeyDims, recording that key's lengths on the new backing (withSliceElemDims calls it, outside any
// WithElemDims wrap), so an empty slice names the descriptor a struct field of its type carries
// (P1-FIELD-ELEM-MAPKEY-DIMS). Every other expression is answered unchanged. A named slice answers its key off its
// own stamp and never reaches here.
func withSliceKeyDims(exprResult string, t types.Type) string {
	sliceType, isSlice := types.Unalias(t).(*types.Slice)

	if !isSlice {
		return exprResult
	}

	if keyDims := chainMapKeyDims(sliceType.Elem()); len(keyDims) > 0 {
		return "GoReflect.WithElemKeyDims(" + exprResult + ", " + nintLiteralArgs(keyDims) + ")"
	}

	return exprResult
}
