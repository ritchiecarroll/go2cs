// floatToIntegerConversion_test.go - Gbtc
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

// A float converted to an integer type is golib's trunc, whatever the two types are. A constant, an integer source, a float
// target and a type parameter are not its business and keep what they had.
func TestFloatToIntegerConversionIsTrunc(t *testing.T) {
	mainCs := convertTypeParamArrayProbe(t, "floattoint", `package main

import "time"

type celsius float64
type ratio float32
type heat celsius
type tagged[T any] float64
type level int32
type stage level
type step time.Duration
type index[T any] uint16

func basics(f float64, g float32) (int, int8, uint32, uint64, uintptr, byte, rune) {
	return int(f), int8(g), uint32(f), uint64(-f), uintptr(f + 1), byte(f), rune(g)
}

func sources(c celsius, r ratio, h heat, t tagged[int]) (int64, uint8, uint16, uint) {
	return int64(c), uint8(r), uint16(h), uint(t)
}

func targets(c celsius) (level, stage, time.Duration, step, index[string]) {
	return level(c), stage(c), time.Duration(c), step(c), index[string](c)
}

func shadowed(f float64) int {
	trunc := f
	return int(trunc)
}

func grouped(f float64, i int) (int, int64, time.Duration) {
	return int((f + 1)), int64((f + 1) * (f - 1)), time.Duration(float64(i) * f)
}

func others[T ~int | ~float64](n int, f float32, v T) (int64, float64, int, uint8, T) {
	return int64(n), float64(f), int(v), uint8(2.0), T(f)
}

func main() {
	basics(1, 2)
	sources(1, 2, 3, 4)
	targets(1)
	shadowed(1)
	grouped(1, 2)
	others[int](1, 2, 3)
}
`)

	for _, want := range []string{
		"return (trunc<nint>(f), trunc<int8>(g), trunc<uint32>(f), trunc<uint64>(-f), trunc<uintptr>(f + 1D), trunc<byte>(f), trunc<rune>(g));",
		"return (trunc<int64>(c), trunc<uint8>(r), trunc<uint16>(h), trunc<nuint>(t));",
		"return ((level)trunc<int32>(c), (stage)trunc<int32>(c), (time.Duration)trunc<int64>(c), (step)trunc<int64>(c), (index<@string>)trunc<uint16>(c));",
		"return builtin.trunc<nint>(trunc);",
		"return (trunc<nint>(f + 1D), trunc<int64>((f + 1D) * (f - 1D)), (time.Duration)trunc<int64>((float64)i * f));",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %q in\n%s", want, mainCs)
		}
	}

	if others := unitFunction(t, mainCs, "others"); strings.Contains(others, "trunc") {
		t.Errorf("a conversion that is not from a float to an integer type took trunc:\n%s", others)
	}
}
