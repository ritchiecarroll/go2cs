// Constant arithmetic that Go evaluates exactly and that the C# compiler refuses when it is written
// out operator by operator: a step that overflows the C# type the literals take (CS0220), a 64-bit
// step against a narrower target (CS0266), a shift whose left operand is a float literal (CS0019), and
// a named string concatenation assigned to an interface (CS0029), and a constant right shift whose
// literal does not fit the shift's type, which was cast to it first (CS0221). Beside each, the forms C#
// accepts, which keep the Go text.
package main

import "fmt"

type Name string

type M uint32

type D int64

type S8 int8

const nm Name = "nm"

type stringer interface{ String() string }

func (n Name) String() string { return "N:" + string(n) }

var min int64 = -(1 << 63)
var h uint64 = 0xffffffff * 0xffffffff
var sum uint64 = 4000000000 + 4000000000
var x uint32 = (1 << 64) >> 40
var fl = 1.0 << 3
var m2 int64 = -1 << 63
var top uint64 = 1<<64 - 1
var topu uint = 1<<64 - 1
var i64max int64 = 1<<63 - 1
var prod int64 = 3000000000 * 3
var u32 uint32 = 1<<32 - 1
var mixed uint64 = 1<<63 + 1<<62
var negs int32 = -(1 << 31)
var d uint64 = (1 << 70) / (1 << 10)
var fbig float64 = 1 << 100
var u16 uint16 = (1 << 20) >> 5
var sh8 uint8 = 1.0 << 3

func main() {
	fmt.Println("c1", min, h, sum, x, fl)
	fmt.Println("c2", m2, top, topu, i64max, prod, u32, mixed, negs, d, fbig, u16, sh8)
	fmt.Println("b6", 1.0<<3, 1<<3.0, float64(1<<70>>68))
	fmt.Println("b9", 0xffffffff*0xffffffff>>32, 4000000000+4000000000-4000000000)
	fmt.Println("b10", (1<<62)*4>>62)
	var m M = (1 << 64) >> 40
	var dn D = -(1 << 63)
	var f32 float32 = (1 << 70) >> 68
	var r32 rune = (1 << 70) >> 68
	var s8 int8 = (1 << 100) >> 98
	var q16 uint16 = (1 << 100) >> 90
	var sn S8 = (1 << 100) >> 98
	fmt.Println("g1", m, dn, f32, r32, s8, q16, sn)
	var w32 uint32 = 4000000000 + 4000000000 - 4000000000
	var u32b uint32 = 0xffffffff + 1 - 1
	var i64 int64 = 0x7fffffff + 1 - 1
	var u8v uint8 = 200 + 100 - 250
	fmt.Println("g7", w32, u32b, i64, u8v, 0x7fffffff+1-1, 0xffffffff-1, uint64(0xffffffff*0xffffffff))
	var w64 uint64 = 5 - 10 + 20
	var keep uint64 = 0xffffffff - 1
	var keep2 uint64 = 1<<32 - 1
	var neg int64 = -(1 << 40)
	fmt.Println("g8", w64, keep, keep2, neg, -(1 << 62), -1<<63, 1.0<<3, -2.0<<2, 2e3<<1, 1<<3.0)
	const lc = (1 << 64) >> 62
	var tb = [...]int64{(1 << 64) >> 62, -(1 << 63), lc}
	fmt.Println("g11", tb, complex(float64((1<<70)>>68), 0))
	var hi int16 = 0x12345678 >> 16
	var hu uint16 = 0x12345678 >> 16
	var h8 int8 = 0x7F00 >> 8
	var hn int8 = -0x7F00 >> 8
	fmt.Println("g12", hi, hu, h8, hn, int16(0x12345678>>16), uint16(0x12345678>>16), int8('\u4e16'>>9), int8(300>>40))
	var ub uint8 = -(-0x4000000000000000 >> 60)
	const u8c uint8 = 3
	var mn uint8 = max(u8c+1, 2)
	fmt.Println("g13", ub, mn, 0x4000000000000000&0xff, -0x4000000000000000&0xff)
	var st stringer = nm + "s"
	fmt.Println("e10", st.String())
}
