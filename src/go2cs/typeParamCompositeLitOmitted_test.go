// typeParamCompositeLitOmitted_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"strings"
	"testing"
)

// TestArrayLiteralOfATypeParameterSizesOrRefusesWhatItLeavesOut guards omittedArrayZeros. Such a literal did not build through
// 1.26.12.1, so where it leaves out the zero of an unnamed array type argument, it must have the length or refuse by name:
// a length-0 array in its place is a wrong answer in silence. So it was for an empty literal, which built.
func TestArrayLiteralOfATypeParameterSizesOrRefusesWhatItLeavesOut(t *testing.T) {
	mainCs := convertTypeParamArrayProbe(t, "omittedelements", `package main

type wrap[T any] struct {
	n int
	v T
}

type pair[T any] [2]T

type box[T any] struct{ v T }

func first[A ~[2]T, T any](x T) A          { return A{x} }
func none[A ~[2]T, T any]() A              { return A{} }
func listed[A ~[2][2]T, T any]() A         { return A{{}, {}} }
func structs[A ~[2]wrap[T], T any](x T) A  { return A{{1, x}} }
func filled[A ~[2]wrap[T], T any](x T) A   { return A{{1, x}, {v: x}} }
func field[A ~[2]wrap[T], T any](x T) A    { return A{{1, x}, {n: 2}} }
func pairs[A ~[2]pair[T], T any](x T) A    { return A{{x, x}} }
func sliced[A ~[2][]T, T any](x T) A       { return A{{1: x}} }
func numbers[A ~[2]wrap[T], T ~int](x T) A { return A{{1, x}} }

type methods[A ~[2]T, D ~[2][2]T, T any] struct{}

func (methods[A, D, T]) part(x T) A   { return A{x} }
func (methods[A, D, T]) nested(x T) D { return D{{x}} }
func (methods[A, D, T]) empty() A     { return A{} }
func (methods[A, D, T]) listed() D    { return D{{}, {}} }

func main() {
	x := [2]int{1, 2}
	_ = first[[2][2]int](x)
	_ = none[[2][2]int]()
	_ = listed[[2][2][2]int]()
	_ = structs[[2]wrap[[2]int]](x)
	_ = filled[[2]wrap[[2]int]](x)
	_ = field[[2]wrap[[2]int]](x)
	_ = pairs[[2]pair[[2]int]](x)
	_ = sliced[[2][][2]int](x)
	_ = numbers[[2]wrap[int]](1)
	m := methods[[2][2]int, [2][2][2]int, [2]int]{}
	_, _, _, _ = m.part(x), m.nested(x), m.empty(), m.listed()
}
`)

	const (
		sized   = "GoArrayZero.Of<T, Tᴀ>()"
		held    = "builtin.RefuseUnsized<T, A>("
		refuses = "efuseUnsized"
	)

	for _, arm := range []struct {
		function string
		want     []string
		refuse   []string
	}{
		{"first", []string{sized}, []string{refuses}},
		{"none", []string{sized, "refuseUnsized: Tᴀ.Dims.Length == 0)"}, nil},
		// The companion is empty where an exported generic function calls this one with a parameter of its own.
		{"listed", []string{sized, "refuseUnsized: Tᴀ.Dims.Length == 0)"}, nil},
		{"structs", []string{held, ", true);"}, nil},
		{"filled", nil, []string{refuses}},
		{"field", []string{held, ", true);"}, nil},
		{"pairs", []string{held, ", true);"}, nil},
		{"sliced", []string{held, ", Tᴀ.Dims.Length == 0);"}, nil},
		{"numbers", nil, []string{refuses}},
		// golib's ArrayToType gives the element that is left out the length of the one that is there.
		{"part⁔", nil, []string{refuses, sized}},
		{"nested⁔", nil, []string{refuses, sized}},
		{"empty⁔", []string{"refuseUnsized: true)"}, []string{sized}},
		{"listed⁔", []string{"refuseUnsized: true)"}, []string{sized}},
	} {
		body := unitFunction(t, mainCs, arm.function)

		for _, want := range arm.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s: want %q in\n%s", arm.function, want, body)
			}
		}

		for _, refuse := range arm.refuse {
			if strings.Contains(body, refuse) {
				t.Errorf("%s: do not want %q in\n%s", arm.function, refuse, body)
			}
		}
	}
}
