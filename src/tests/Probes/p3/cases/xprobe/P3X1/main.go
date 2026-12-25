// Review probe: generics of another package whose bodies read the value through package unsafe, or hand it to packages
// the program does not import.
package main

import (
	"fmt"
	"time"
	"unsafe"

	"go2cs/P3X1/lib"
)

type own int16

func (o own) String() string { return fmt.Sprint("own", int(o)) }

type pair struct{ a, b int64 }

func (p pair) String() string { return fmt.Sprint("pair", p.a, p.b) }

func main() {
	d := 3 * time.Second
	m := time.March
	w := time.Tuesday
	fmt.Println("01", lib.Size(d), lib.Size(m), lib.Size(w), lib.Size(own(7)), lib.Size(pair{1, 2}))
	fmt.Println("02", lib.Bits(d), lib.Bits(m), lib.Bits(pair{5, 6}))
	fmt.Println("03", lib.First([]time.Duration{d, 2 * d}), lib.First([]pair{{7, 8}}))
	fmt.Println("04", lib.Lit(d), lib.Lit(own(1)))
	fmt.Println("05", lib.Helper(d), lib.Helper(own(2)))
	fmt.Println("06", lib.ViaUtil(d), lib.ViaUtil(own(3)))
	fmt.Println("07", lib.ViaDeep(d), lib.ViaDeep(own(4)))
	fmt.Println("08", lib.ViaPtr(d), lib.ViaPtr(own(5)))
	fmt.Println("09", lib.Named(d), lib.Named(m))
	fmt.Println("10", lib.Paren(d), lib.Paren(pair{9, 10}))
	fmt.Println("11", lib.Many(d, d, d), lib.Many(own(1), own(2)))
	fmt.Println("12", lib.Write(d, int64(time.Minute)), d, lib.Write(m, 5), m)
	fmt.Println("13", lib.SliceOf(d), lib.SliceOf(own(6)))
	fmt.Println("14", lib.AddOff([]time.Duration{d, 2 * d}), lib.AddOff([]pair{{1, 2}, {3, 4}}))
	fmt.Println("15", lib.Other(d), lib.Other(own(8)))
	fmt.Println("16", lib.Shown(d), lib.Shown(own(9)), lib.Shown(m))
	fmt.Println("17", lib.Doubled(d), lib.Doubled(own(10)))
	fmt.Println("18", lib.Kinded(d), lib.Kinded(own(11)), lib.Kinded(w))
	fmt.Println("19", lib.Both(d), lib.Both(own(12)), lib.Both(m))
	fmt.Println("20", lib.DotSize(d), lib.DotSize(own(13)), lib.DotSize(m))
	fmt.Println("21", lib.DotBits(d), lib.DotBits(m))
	fmt.Println("22", unsafe.Sizeof(d), unsafe.Sizeof(m), unsafe.Sizeof(own(0)), unsafe.Sizeof(pair{}))
	f := lib.Size[time.Duration]
	g := lib.Shown[time.Month]
	fmt.Println("23", f(d), g(m))
}
