// An untyped constant expression may pass through a value no 64-bit type holds: (1 << 100) >> 98 is 4.
// C# has no literal and no operator for that step, so the converter folds such an expression to Go's
// value. Where every step fits in 64 bits the operators stay as written.
package main

import "fmt"

const big = 1 << 100
const k64 = 1 << 64

func show(tag string, v any) { fmt.Printf("%s %T %v\n", tag, v, v) }

func main() {
	var x8 uint8 = 4
	fmt.Println("b1", (1<<100)>>98, (1<<64)>>60, (1<<64)%1000, (1<<65-1)&0xff)
	fmt.Println("b2", big>>98, k64>>60, k64%1000, (k64*2-1)&0xff)
	fmt.Println("b3", (1<<70)/(1<<68), (1<<64)-(1<<64-5), 1<<64>>64, (1<<80)>>70<<2)
	fmt.Println("b4", uint64(1<<64-1), uint64((1<<64)>>1), int64((1<<64)>>2), uint8((1<<100)>>98))
	var u uint64 = 1<<64 - 1
	var v2 = uint64(1<<63) + (1<<64)>>2
	fmt.Println("b5", u, v2)
	const local = (1 << 64) >> 62
	fmt.Println("b7", local, -(1<<64)>>60, ^(1<<64)>>60)
	fmt.Println("b8", (1<<64)/3%7, (1<<64+3)^(1<<64), (1<<64|5)&^(1<<64))
	fmt.Println("b10", (1<<63)>>62, 1<<63>>1)
	var buf [(1 << 100) >> 98]int
	xs := []int{1, 2, 3, 4, 5}
	fmt.Println("g2", len(buf), xs[(1<<70)>>69], 1<<((1<<70)>>68), x8&((1<<64-1)>>60))
	var v32 uint32 = 0xff
	var vi = 7
	fmt.Println("g3", v32&((1<<64)>>40-1), vi+(1<<100)>>98, vi == (1<<70)>>68, float64(vi)+(1<<70)>>68)
	show("g4", (1<<100)>>98)
	show("g5", int8((1<<100)>>98))
	show("g6", big>>98)
	var sh uint = 3
	var ish int = 1.0 << sh
	fmt.Println("g9", ish, uint8(1.0)<<sh)
	switch vi {
	case (1 << 70) >> 68:
		fmt.Println("g10 hit")
	case 7:
		fmt.Println("g10 seven")
	}
}
