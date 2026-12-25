package main

import (
	"fmt"
	"math"
	"time"
)

type Level int
type Name string
type Flag bool
type Rate float64
type Bits uint8

const (
	pre            = "p"
	tpre    string = "tp"
	nm      Name   = "nm"
	yes            = true
	tyes    Flag   = true
	r1      Rate   = 1.5
	u1             = 1.5
	n1             = 7
	c1             = 'x'
	b1      Bits   = 1 << 3
	bb      byte   = 'q'
	rr      rune   = 'r'
	un      uint   = 7
	i32     int32  = 7
	i64     int64  = 7
	u32     uint32 = 7
	u64     uint64 = 7
	f32     float32 = 2.5
	f64     float64 = 2.5
	up      uintptr = 7
	c64     complex64 = 1
	lv0 Level = iota
	lv1
)

func k(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case Name:
		return "Name"
	case bool:
		return "bool"
	case Flag:
		return "Flag"
	case int:
		return "int"
	case int8:
		return "int8"
	case int16:
		return "int16"
	case int32:
		return "int32"
	case int64:
		return "int64"
	case uint:
		return "uint"
	case uint8:
		return "uint8"
	case uint16:
		return "uint16"
	case uint32:
		return "uint32"
	case uint64:
		return "uint64"
	case uintptr:
		return "uintptr"
	case float32:
		return "float32"
	case float64:
		return "float64"
	case Rate:
		return "Rate"
	case Bits:
		return "Bits"
	case Level:
		return "Level"
	case complex64:
		return "complex64"
	case complex128:
		return "complex128"
	case time.Duration:
		return "Duration"
	}
	return fmt.Sprintf("other(%T)", v)
}

func gen[T any](v T) string { return k(v) }

func mx[T int | float64 | uint8](a, b T) T { return max(a, b) }

func main() {
	fmt.Println("str", k(pre+"x"), k(tpre+"x"), k(tpre+tpre), k(nm+"x"), k(pre), k(tpre), k(nm), k(string(nm)+"x"), k(Name("a"+"b")))
	fmt.Println("bool", k(yes && false), k(!yes), k(n1 < 3), k(tyes), k(!tyes), k(tyes && tyes), k(Flag(n1 > 2)), k(n1 == 7 || yes))
	fmt.Println("untyped", k(n1), k(n1+1), k(n1/2), k(n1/2.0), k(n1*1.0), k(u1), k(u1*2), k(c1), k(c1+1), k(1+c1), k('a'-'A'), k(n1<<2), k(-n1), k(^n1), k(+n1), k(1<<10), k(1e3), k(10/4), k(10/4.0), k(2i), k(1+2i))
	fmt.Println("typed", k(b1+1), k(b1|2), k(b1<<1), k(^b1), k(-r1), k(r1*2), k(bb), k(bb-'0'), k(rr+1), k(rr-'0'), k(un+1), k(un-1), k(un<<2), k(^un), k(i32+1), k(-i32), k(i64+1), k(i64<<1), k(u32+1), k(u32<<1), k(^u32), k(u64+1), k(up+1), k(f32*2), k(-f32), k(f64+1), k(c64+1), k(lv0), k(lv1+1), k(-lv1))
	fmt.Println("conv", k(int8(5)), k(-int8(5)), k(uint8(5)<<1), k(int64(5)*2), k(float32(5)/2), k(rune('a')+1), k(uint32(1)<<4), k(uint(1)<<4), k(uintptr(1)*2), k(byte(5)&3), k(int16(5)%2), k(time.Second*2), k(2*time.Second), k(time.Duration(5)+1), k(uint16(math.MaxUint16)-1), k(math.MaxInt64), k(math.Pi*2), k(float32(math.Pi)), k(len("abc")), k(len("abc")+1), k(len([3]int{})), k(real(c64)), k(imag(2i)))
	fmt.Println("generic", gen(bb-1), gen(un+1), gen(pre+"x"), gen(n1+1), gen(c1+1), gen(b1+1), gen(i32+1), gen(uint16(1)+1), gen(-int8(1)), gen(u1*2), gen[byte](n1+1), gen(int16(4)/2))
	fmt.Println("minmax", k(max(1, 2)), k(max(1, 2.5)), k(min(bb, 3)), k(max(int8(1), 2)), k(max(1, 'a')), k(mx(1, 2)), k(mx(uint8(1), 2)), k(min("a", "b")), k(max(u32, 9)))
	var u8v uint8 = 3
	var i16v int16 = 3
	var sh = 2
	fmt.Println("vars", k(u8v+1), k(u8v*u8v), k(-i16v), k(i16v<<1), k(u8v>>1), k(^u8v), k(u8v&^1), k(u8v+bb), k(i16v/2), k(i16v%2), k(1<<sh), k(uint8(1)<<sh), k(int16(1)<<sh), k(bb<<sh), k(bb>>sh), k(u8v-'0'), k((u8v+1)), k(+u8v))
	arr := []any{bb + 1, uint16(2) * 2, -int8(3), pre + "z", n1 + 1}
	for _, a := range arr {
		fmt.Print(k(a), " ")
	}
	fmt.Println()
	m := map[string]any{"a": bb + 1, "b": pre + "z"}
	fmt.Println(k(m["a"]), k(m["b"]), m["a"] == any(byte('r')), m["b"] == any("pz"))
	var e any = pre + "z"
	fmt.Println(e == "pz", e.(string))
	x := pre + "x"
	y := bb + 1
	z := []byte{bb + 1, bb - 1}
	fmt.Println(k(x), k(y), z, k(z[0]))
	fmt.Printf("%T %T %T %v %c %q %x\n", bb+1, pre+"x", uint16(1)+1, bb+1, bb+1, bb+1, int8(-1)-1)
	fmt.Printf("%v %d %x %08b\n", uint8(255)-1, uint8(5)<<4, -int8(16), uint8(1)<<3)
	func() { defer func() { r := recover(); fmt.Println(k(r)) }(); panic(pre + "x") }()
	func() { defer func() { r := recover(); fmt.Println(k(r)) }(); panic(bb + 1) }()
	func() { defer func(v any) { fmt.Println(k(v)) }(bb + 1) }()
	idx := 1
	fmt.Println("abc"[idx], k("abc"[idx]), "abc"[1], k("abc"[1]))
}
