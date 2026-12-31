// FloatToIntegerConversion guards a float converted to an integer type, written as golib's `trunc<int64>(f)`. A value that
// does not fit, and NaN, convert as gc converts them on the machine the program runs on: Go leaves that to the compiler, and
// a C# cast gives another value. A package or function that has a `trunc` of its own gets `builtin.trunc`. reflect's
// Convert converts the same way.
package main

import (
	"fmt"
	"math"
	"reflect"
	"time"
)

type celsius float64
type ratio float32
type level int32
type mask uint8
type span time.Duration

func defined(c celsius, r ratio) (int, level, mask, time.Duration, span, uint32) {
	return int(c), level(c), mask(r), time.Duration(c + 1), span(r), uint32(r)
}

func ownTrunc(f float64) (int, uint8) {
	trunc := math.Trunc
	return int(trunc(f)), uint8(f)
}

func reflected(f float64, types ...reflect.Type) string {
	out := ""
	for _, t := range types {
		out += fmt.Sprint(reflect.ValueOf(f).Convert(t).Interface(), " ")
	}
	return out
}

func main() {
	values := []float64{0.5, 3.99, -3.99, -1, 300, -129.5, 5e9, -5e9, 9.3e18, 1.9e19, 1e300, math.Inf(1), math.Inf(-1), math.NaN()}

	for _, f := range values {
		fmt.Println(f, "signed", int(f), int8(f), int16(f), int32(f), int64(f), rune(f))
		fmt.Println(f, "unsigned", uint(f), uint8(f), uint16(f), uint32(f), uint64(f), uintptr(f), byte(f))
		fmt.Println(f, "float32", int64(float32(f)), uint32(float32(f)), int8(float32(f)))
		fmt.Print(f, " defined ")
		fmt.Println(defined(celsius(f), ratio(f)))
		fmt.Print(f, " own trunc ")
		fmt.Println(ownTrunc(f))
		fmt.Println(f, "in expressions", int64(f*2+1), uint8(f)+1, uint32(-f), values[int(f)&1], 1<<uint(int8(f)&7))
		fmt.Println(f, "reflect", reflected(f, reflect.TypeFor[int64](), reflect.TypeFor[int16](), reflect.TypeFor[uint8](),
			reflect.TypeFor[uint32](), reflect.TypeFor[uint64](), reflect.TypeFor[level]()))
	}
}
