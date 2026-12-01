// typeParamUntypedConst_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Go gives an untyped constant the type of the integer type parameter it meets (COORD's seat after the
// map-index shift, 2026-11-05): `return 1 << n` in a func returning T emitted `1 << (int)(n)`, an int that
// C# will not convert to T (CS0029), and so did `return 1`, `var x T = 7`, `x = 7`, a T argument (`(T)2`,
// CS0030) and a []T element. Only a non-shift binary operator and a T(x) conversion already took golib's
// ConvertToType<T>. The behavioral program TypeParamUntypedConst runs each case; this test pins the forms.

func TestAnUntypedConstantTypedAsATypeParameterIsMaterialized(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/tpconst\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type integer interface{ ~uint8 | ~uint32 | ~int64 }

const five = 5

func one[T integer]() T                { return 1 }
func named[T integer]() T              { return five }
func constShift[T integer]() T         { return 1 << 3 }
func bit[T integer](n uint) T          { return 1 << n }
func bitSigned[T integer](n int) T     { return 1 << n }
func mask[T integer](n uint) T         { return 1<<n - 1 }
func varBit[T integer](n uint) T       { var x T = 1 << n; return x }
func orBit[T integer](x T, n uint) T   { x |= 1 << n; return x }
func assign[T integer]() T             { var x T; x = 7; return x }
func pair[T integer](a, b T) T         { return a + b }
func passConst[T integer](x T) T       { return pair(x, 2) }
func elems[T integer]() []T            { return []T{1, 2} }
func isZero[T integer](x T) bool       { return x == 0 }
func convert[T integer]() T            { return T(4) }

func main() {
	fmt.Println(one[uint8](), named[uint8](), constShift[uint8](), bit[uint8](9), bitSigned[uint8](3), mask[uint8](3))
	fmt.Println(varBit[uint8](3), orBit[uint8](1, 3), assign[uint8](), passConst[uint8](1), elems[uint8](), isZero[uint8](0), convert[uint8]())
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "tpconst", "main.cs"))

	for _, want := range []string{
		"return builtin.ConvertToType<T>(1);",
		"return builtin.ConvertToType<T>(five);",
		"return builtin.ConvertToType<T>(1 << 3);",
		// The shift takes the type parameter's guard, with the materialized constant as its receiver.
		"return builtin.ConvertToType<T>(1).Lsh(n);",
		"return builtin.ConvertToType<T>(1).Lsh((int64)(n));",
		"return builtin.ConvertToType<T>(1).Lsh(n) - builtin.ConvertToType<T>(1);",
		"T x = builtin.ConvertToType<T>(1).Lsh(n);",
		"x |= builtin.ConvertToType<T>(1).Lsh(n);",
		"x = builtin.ConvertToType<T>(7);",
		"return pair(x, builtin.ConvertToType<T>(2));",
		"return [builtin.ConvertToType<T>(1), builtin.ConvertToType<T>(2)];",
		// Controls: the two places that already materialized the constant do so once.
		"return AreEqual(x, builtin.ConvertToType<T>(0));",
		"return builtin.ConvertToType<T>(4);",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("expected %q in the emission:\n%s", want, mainCs)
		}
	}

	if strings.Contains(mainCs, "builtin.ConvertToType<T>(builtin.ConvertToType<T>(") {
		t.Errorf("a constant was materialized twice:\n%s", mainCs)
	}
}

// The same holds for a type set that mixes integer and float kinds, or holds only floats (COORD 2026-11-28, item 1
// of 12:14:55Z): Go types the constant AS the parameter, and golib's ConvertToType<T> has an overload for every
// constant such a set admits. Before, only an all-integer set took the wrap, so `v * 3` with T ~int32 | ~float64
// stayed `v * 3` (CS0019). And `var x T = 2` declared `any x` for any numeric T, since a type parameter's underlying
// type is its constraint interface. The behavioral program NamedNumericOperatorConstraint runs each case.
func TestAnUntypedConstantTypedAsAMixedOrFloatTypeParameterIsMaterialized(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/tpmixed\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type mixed interface{ ~int32 | ~float64 }

type floaty interface{ ~float32 | ~float64 }

type integer interface{ ~uint8 | ~int64 }

type cplx interface{ ~complex64 | ~complex128 }

type wide interface{ ~int64 | ~float64 }

type integer64 interface{ ~int64 | ~uint64 }

const big = 1 << 40

func scaled[T mixed](v T) T          { return v * 3 }
func negated[T mixed](v T) T         { return 0 - v }
func one[T mixed]() T                { return 1 }
func positive[T mixed](v T) bool     { return v > 0 }
func add[T mixed](a, b T) T          { return a + b }
func passConst[T mixed](v T) T       { return add(v, 5) }
func varConst[T mixed]() T           { var step T = 2; return step }
func half[T floaty](v T) T           { return v * 0.5 }
func nonzero[T floaty](v T) bool     { return v != 0 }
func varInteger[T integer]() T       { var step T = 7; return step }
func cplxOne[T cplx](v T) T          { return v * 2 }
func strVar[T ~string]() T           { var s T = "a"; return s }
func shifted[T wide](v T) T          { return v + 1<<40 }
func signBit[T wide]() T             { return 1 << 31 }
func narrowed[T wide]() T            { return 1 << 40 >> 20 }
func ulp[T wide](v T) T              { return v / (1 << 53) }
func named[T wide]() T               { return big }
func lit[T wide]() T                 { return 3000000000 }
func nine[T mixed]() T               { return T(9) }
func halved[T floaty](v T) T         { return v * T(0.5) }
func narrowConv[T integer64]() T     { return T(1 << 40 >> 20) }
func scaledF[T floaty]() T           { return (1 << 40) / 1e6 }
func timesF[T wide]() T              { return 1 << 40 * 1.5 }
func unit[T floaty](v T) T           { return v / (1 << 64) }
func below[T floaty](v T) bool       { return v < 1<<70 }
func tripled[T floaty](v T) T        { return v + ((0.1 + 0.2) * 10) }

func main() {
	fmt.Println(scaled(int32(2)), negated(1.5), one[int32](), positive(-1.0), passConst(int32(1)), varConst[float64]())
	fmt.Println(half(float32(3)), nonzero(0.0), varInteger[uint8](), cplxOne(complex64(1)), strVar[string]())
	fmt.Println(shifted(int64(1)), signBit[float64](), narrowed[int64](), ulp(1.0), named[int64](), lit[int64](), nine[float64]())
	fmt.Println(halved(float32(5)), narrowConv[uint64](), scaledF[float32](), timesF[float64]())
	fmt.Println(unit(1.0), below(float32(2)), tripled(1.0))
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "tpmixed", "main.cs"))

	for _, want := range []string{
		"return v * builtin.ConvertToType<T>(3);",
		"return builtin.ConvertToType<T>(0) - v;",
		"return builtin.ConvertToType<T>(1);",
		"return v > builtin.ConvertToType<T>(0);",
		"return add(v, builtin.ConvertToType<T>(5));",
		"T step = builtin.ConvertToType<T>(2);",
		"return v * builtin.ConvertToType<T>(0.5D);",
		"return !AreEqual(v, builtin.ConvertToType<T>(0));",
		// An integer set's var takes the same declaration.
		"T step = builtin.ConvertToType<T>(7);",
		// A constant EXPRESSION goes in folded: C# would compute `1 << 40` in int and read 256, and `1 << 31` as
		// -2147483648. A literal and a named constant keep their form, since C# gives each its exact value.
		"return v + builtin.ConvertToType<T>(1099511627776L);",
		"return builtin.ConvertToType<T>(2147483648L);",
		"return builtin.ConvertToType<T>(1099511627776L >> 20);",
		"return v / builtin.ConvertToType<T>(9007199254740992L);",
		"return builtin.ConvertToType<T>(big);",
		"return builtin.ConvertToType<T>(unchecked((nint)3000000000L));",
		// A constant converted to the parameter takes the same materialization, and so does an integer set's.
		"return builtin.ConvertToType<T>(9);",
		"return v * builtin.ConvertToType<T>(0.5D);",
		"return builtin.ConvertToType<T>(1099511627776L >> 20);",
		// A float operator form folds too; an integral one renders as its integer.
		"return builtin.ConvertToType<T>(1.099511627776e+06D);",
		"return builtin.ConvertToType<T>(1649267441664L);",
		// A value past 64 bits fits only a float set, and folds as a double: C# reads `1 << 64` as 1 and `1 << 70`
		// as 64. A float form whose value is an integer folds to that integer even inside int32: a double computes
		// (0.1 + 0.2) * 10 as 3.0000000000000004, where Go's constant is 3.
		"return v / builtin.ConvertToType<T>(18446744073709551616D);",
		"return v < builtin.ConvertToType<T>(1180591620717411303424D);",
		"return v + builtin.ConvertToType<T>(3);",
		// A complex set has no ConvertToType overload, so its constant stays as it was. A ~string set's constant
		// takes golib's StringToType<T>, and its variable is a T, not an `any` (the ~string row, BOARD 2026-11-28).
		"return v * 2;",
		`T s = builtin.StringToType<T>("a"u8);`,
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("expected %q in the emission:\n%s", want, mainCs)
		}
	}

	for _, refused := range []string{"any step", "(T)5", "builtin.ConvertToType<T>(builtin.ConvertToType<T>(", "(T)9",
		"(T)0.5D", "ConvertToType<T>(1 << 40)", "ConvertToType<T>(1 << 31)", "ConvertToType<T>(1 << 53)",
		"ConvertToType<T>(1 << 64)", "ConvertToType<T>(1 << 70)", "0.1D + 0.2D"} {
		if strings.Contains(mainCs, refused) {
			t.Errorf("unexpected %q in the emission:\n%s", refused, mainCs)
		}
	}
}
