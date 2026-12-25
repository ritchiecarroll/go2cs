// Generated: a variable of each integer type against constant arithmetic of literals.
package main

import "fmt"

type U64 uint64
type UP uintptr
type U32 uint32
type U16 uint16
type B8 uint8
type I64 int64
type I32 int32
type I16 int16
type I8 int8

func show(id int, f func() string) { fmt.Printf("%04d %s\n", id, f()) }

func u0001() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := ((1<<31 - 1) * 2) - x
	return fmt.Sprint(r)
}

func u0002() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<3 - 1
	return fmt.Sprint(r)
}

func u0003() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u0004() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ ^7
	return fmt.Sprint(r)
}

func u0005() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<3 - 1&^x
	return fmt.Sprint(r)
}

func u0006() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<15 - 1) - x
	return fmt.Sprint(r)
}

func u0007() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 6/2
	return fmt.Sprint(r)
}

func u0009() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 1 << 32
	return fmt.Sprint(r)
}

func u0011() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<16 - 1
	return fmt.Sprint(x)
}

func u0012() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 3 * 5
	return fmt.Sprint(x)
}

func u0014() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (7)
	return fmt.Sprint(r)
}

func u0015() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u0016() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0x7F&^0x0F
	return fmt.Sprint(r)
}

func u0017() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<5 - 1<<2&^x
	return fmt.Sprint(r)
}

func u0018() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 6 / 2
	return fmt.Sprint(x)
}

func u0019() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1 << 31
	return fmt.Sprint(x)
}

func u0023() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0xF0 | 0x0F
	return fmt.Sprint(r)
}

func u0024() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<31 - 1
	return fmt.Sprint(x)
}

func u0026() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (255 % 16)
	return fmt.Sprint(r)
}

func u0027() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<7 - 1
	return fmt.Sprint(r)
}

func u0028() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (7)
	return fmt.Sprint(r)
}

func u0030() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u0031() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<8 - 1)
	return fmt.Sprint(r)
}

func u0032() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0034() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0036() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<3 - 1&^x
	return fmt.Sprint(r)
}

func u0037() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1 << 31
	return fmt.Sprint(x)
}

func u0038() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u0040() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFFFFFFFF)
	return fmt.Sprint(r)
}

func u0041() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u0043() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= -(1 << 7)
	return fmt.Sprint(x)
}

func u0045() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & (1<<31 - 1) * 2
	return fmt.Sprint(r)
}

func u0047() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (0xFF)
	return fmt.Sprint(r)
}

func u0048() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= (7)
	return fmt.Sprint(x)
}

func u0051() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (7) &^ x
	return fmt.Sprint(r)
}

func u0052() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<63 - 1
	return fmt.Sprint(x)
}

func u0056() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 0xFF
	return fmt.Sprint(x)
}

func u0057() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u0059() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u0060() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<8 - 1
	return fmt.Sprint(x)
}

func u0062() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 7
	return fmt.Sprint(x)
}

func u0063() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & (1<<31 - 1) * 2
	return fmt.Sprint(r)
}

func u0064() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 7
	return fmt.Sprint(x)
}

func u0065() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0066() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 3 * 5
	return fmt.Sprint(x)
}

func u0068() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 3*5
	return fmt.Sprint(r)
}

func u0069() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u0070() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 255 % 16
	return fmt.Sprint(x)
}

func u0071() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (255 % 16)
	return fmt.Sprint(r)
}

func u0072() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 6 / 2
	return fmt.Sprint(x)
}

func u0073() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<3 - 1) &^ x
	return fmt.Sprint(r)
}

func u0075() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0xF0|0x0F
	return fmt.Sprint(r)
}

func u0077() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<15 | 1<<3)
	return fmt.Sprint(r)
}

func u0081() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<7-1
	return fmt.Sprint(r)
}

func u0082() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u0083() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 255 % 16
	return fmt.Sprint(x)
}

func u0084() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<7 - 1
	return fmt.Sprint(r)
}

func u0087() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += (1<<3 - 1)
	return fmt.Sprint(x)
}

func u0089() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (7)
	return fmt.Sprint(r)
}

func u0091() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<7 - 1)
	return fmt.Sprint(r)
}

func u0092() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 3 * 5
	return fmt.Sprint(x)
}

func u0093() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0094() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<16 - 1
	return fmt.Sprint(x)
}

func u0096() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (255 % 16)
	return fmt.Sprint(r)
}

func u0097() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & (1<<31 - 1) * 2
	return fmt.Sprint(r)
}

func u0099() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<8 - 1&^x
	return fmt.Sprint(r)
}

func u0101() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := -(1 << 7) &^ x
	return fmt.Sprint(r)
}

func u0102() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 255%16
	return fmt.Sprint(r)
}

func u0103() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0xF0 | 0x0F
	return fmt.Sprint(r)
}

func u0104() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<63 - 1)
	return fmt.Sprint(r)
}

func u0105() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 7
	return fmt.Sprint(r)
}

func u0106() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u0107() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 7
	return fmt.Sprint(r)
}

func u0109() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (6 / 2) - x
	return fmt.Sprint(r)
}

func u0110() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0xFF << 8
	return fmt.Sprint(x)
}

func u0111() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0113() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<8 - 1)
	return fmt.Sprint(r)
}

func u0115() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<7 - 1
	return fmt.Sprint(r)
}

func u0116() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<15 | 1<<3)
	return fmt.Sprint(r)
}

func u0117() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<7-1
	return fmt.Sprint(r)
}

func u0118() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0xFF << 8
	return fmt.Sprint(x)
}

func u0119() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<64-1
	return fmt.Sprint(r)
}

func u0120() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 7
	return fmt.Sprint(r)
}

func u0121() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<15 - 1
	return fmt.Sprint(x)
}

func u0122() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<63 - 1)
	return fmt.Sprint(r)
}

func u0123() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (7)
	return fmt.Sprint(r)
}

func u0124() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<5 - 1<<2
	return fmt.Sprint(r)
}

func u0125() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0126() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= (7)
	return fmt.Sprint(x)
}

func u0129() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<31 - 1) - x
	return fmt.Sprint(r)
}

func u0131() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0132() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 7
	return fmt.Sprint(r)
}

func u0134() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<40 - 1
	return fmt.Sprint(x)
}

func u0135() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<64 - 1
	return fmt.Sprint(x)
}

func u0137() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<8 - 1
	return fmt.Sprint(r)
}

func u0139() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= (7)
	return fmt.Sprint(x)
}

func u0142() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u0143() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<8 - 1
	return fmt.Sprint(x)
}

func u0144() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 6 / 2 &^ x
	return fmt.Sprint(r)
}

func u0145() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<3 - 1
	return fmt.Sprint(x)
}

func u0146() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<15 - 1) - x
	return fmt.Sprint(r)
}

func u0147() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 6 / 2
	return fmt.Sprint(r)
}

func u0148() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u0149() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (7)
	return fmt.Sprint(r)
}

func u0150() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= (7)
	return fmt.Sprint(x)
}

func u0151() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 255 % 16
	return fmt.Sprint(x)
}

func u0152() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<32 - 1
	return fmt.Sprint(x)
}

func u0153() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 3 * 5
	return fmt.Sprint(x)
}

func u0154() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (7)
	return fmt.Sprint(r)
}

func u0155() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u0156() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 3 * 5
	return fmt.Sprint(x)
}

func u0157() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0158() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0x7F&^0x0F
	return fmt.Sprint(r)
}

func u0160() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<7 - 1)
	return fmt.Sprint(r)
}

func u0162() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 7
	return fmt.Sprint(x)
}

func u0163() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<16 - 1)
	return fmt.Sprint(r)
}

func u0165() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u0167() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 6 / 2
	return fmt.Sprint(x)
}

func u0168() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (-(1 << 7))
	return fmt.Sprint(r)
}

func u0169() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= (7)
	return fmt.Sprint(x)
}

func u0171() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<8 - 1
	return fmt.Sprint(r)
}

func u0173() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= (7)
	return fmt.Sprint(x)
}

func u0175() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (0xFF)
	return fmt.Sprint(r)
}

func u0176() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<15 - 1
	return fmt.Sprint(r)
}

func u0177() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 0xF0|0x0F
	return fmt.Sprint(r)
}

func u0178() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0179() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u0185() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u0186() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 255 % 16
	return fmt.Sprint(x)
}

func u0188() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<8 - 1&^x
	return fmt.Sprint(r)
}

func u0189() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<7 - 1)
	return fmt.Sprint(r)
}

func u0190() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 255%16
	return fmt.Sprint(r)
}

func u0191() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 7
	return fmt.Sprint(r)
}

func u0193() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0196() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 7
	return fmt.Sprint(r)
}

func u0197() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (6 / 2)
	return fmt.Sprint(r)
}

func u0198() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (255 % 16)
	return fmt.Sprint(r)
}

func u0199() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u0201() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 0xFFFF
	return fmt.Sprint(r)
}

func u0207() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == -1
	return fmt.Sprint(r)
}

func u0208() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= -1
	return fmt.Sprint(x)
}

func u0209() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u0210() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < -(1 << 7)
	return fmt.Sprint(r)
}

func u0211() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u0212() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & ^7
	return fmt.Sprint(r)
}

func u0214() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<15 - 1
	return fmt.Sprint(x)
}

func u0215() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<16-1
	return fmt.Sprint(r)
}

func u0216() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<7 - 1
	return fmt.Sprint(r)
}

func u0217() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&0xF0 | 0x0F
	return fmt.Sprint(r)
}

func u0218() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u0219() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (0xFFFFFFFF)
	return fmt.Sprint(r)
}

func u0220() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (7)
	return fmt.Sprint(r)
}

func u0221() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (6 / 2)
	return fmt.Sprint(r)
}

func u0222() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 3 * 5
	return fmt.Sprint(x)
}

func u0225() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<15 - 1
	return fmt.Sprint(x)
}

func u0226() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0228() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0xFFFF
	return fmt.Sprint(x)
}

func u0229() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<15-1
	return fmt.Sprint(r)
}

func u0231() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xF0 | 0x0F&^x
	return fmt.Sprint(r)
}

func u0232() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == (7)
	return fmt.Sprint(r)
}

func u0234() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0xFFFFFFFF
	return fmt.Sprint(r)
}

func u0235() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<31 - 1)
	return fmt.Sprint(r)
}

func u0236() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<8 - 1
	return fmt.Sprint(x)
}

func u0237() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 0x7F &^ 0x0F
	return fmt.Sprint(r)
}

func u0238() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0241() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<4 + 1<<2) - x
	return fmt.Sprint(r)
}

func u0242() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<31 - 1
	return fmt.Sprint(x)
}

func u0243() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 255 % 16
	return fmt.Sprint(x)
}

func u0244() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (6 / 2)
	return fmt.Sprint(r)
}

func u0245() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0246() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<40 - 1
	return fmt.Sprint(x)
}

func u0247() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<7 - 1)
	return fmt.Sprint(r)
}

func u0249() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (6 / 2)
	return fmt.Sprint(r)
}

func u0250() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (255 % 16)
	return fmt.Sprint(r)
}

func u0251() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<7 - 1)
	return fmt.Sprint(r)
}

func u0252() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (0xFF)
	return fmt.Sprint(r)
}

func u0253() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1 << 32
	return fmt.Sprint(x)
}

func u0254() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u0255() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<8 - 1
	return fmt.Sprint(x)
}

func u0256() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 7
	return fmt.Sprint(r)
}

func u0258() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (6 / 2)
	return fmt.Sprint(r)
}

func u0259() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 3 * 5
	return fmt.Sprint(r)
}

func u0260() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<8-1
	return fmt.Sprint(r)
}

func u0264() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 3 * 5
	return fmt.Sprint(x)
}

func u0267() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<3 - 1
	return fmt.Sprint(x)
}

func u0268() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (3 * 5)
	return fmt.Sprint(r)
}

func u0270() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 7
	return fmt.Sprint(x)
}

func u0271() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<31 - 1)
	return fmt.Sprint(r)
}

func u0272() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u0274() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<15 - 1
	return fmt.Sprint(x)
}

func u0275() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<31-1
	return fmt.Sprint(r)
}

func u0276() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<32 - 1)
	return fmt.Sprint(r)
}

func u0278() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0xFFFFFFFF
	return fmt.Sprint(r)
}

func u0279() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1 << 31)
	return fmt.Sprint(r)
}

func u0280() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 3 * 5
	return fmt.Sprint(x)
}

func u0281() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<31 - 1
	return fmt.Sprint(x)
}

func u0282() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xF0 | 0x0F&^x
	return fmt.Sprint(r)
}

func u0284() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u0285() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 7
	return fmt.Sprint(x)
}

func u0286() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 0xFF
	return fmt.Sprint(r)
}

func u0287() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u0288() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<32 - 1
	return fmt.Sprint(r)
}

func u0289() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<8 - 1)
	return fmt.Sprint(r)
}

func u0291() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u0292() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<31 - 1
	return fmt.Sprint(r)
}

func u0293() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<64 - 1)
	return fmt.Sprint(r)
}

func u0295() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<32
	return fmt.Sprint(r)
}

func u0296() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u0298() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0299() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u0302() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u0304() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 6 / 2
	return fmt.Sprint(x)
}

func u0305() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<15 - 1
	return fmt.Sprint(r)
}

func u0306() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<31 - 1
	return fmt.Sprint(x)
}

func u0307() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u0308() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0309() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (3 * 5)
	return fmt.Sprint(r)
}

func u0310() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u0311() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 7
	return fmt.Sprint(x)
}

func u0312() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFF << 8)
	return fmt.Sprint(r)
}

func u0314() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u0315() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<63-1
	return fmt.Sprint(r)
}

func u0316() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += (1<<31 - 1) * 2
	return fmt.Sprint(x)
}

func u0318() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u0320() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<40 - 1
	return fmt.Sprint(x)
}

func u0321() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u0322() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 3 * 5
	return fmt.Sprint(x)
}

func u0323() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u0325() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0326() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u0327() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (3 * 5)
	return fmt.Sprint(r)
}

func u0329() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (0xFFFFFFFF)
	return fmt.Sprint(r)
}

func u0331() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xFF)
	return fmt.Sprint(r)
}

func u0332() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 0xFFFF
	return fmt.Sprint(r)
}

func u0335() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0xFFFF
	return fmt.Sprint(x)
}

func u0336() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<7 - 1)
	return fmt.Sprint(r)
}

func u0337() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (255 % 16) - x
	return fmt.Sprint(r)
}

func u0338() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u0339() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<15 - 1
	return fmt.Sprint(x)
}

func u0340() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u0341() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 7
	return fmt.Sprint(r)
}

func u0343() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 0xFF
	return fmt.Sprint(r)
}

func u0345() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (255 % 16)
	return fmt.Sprint(r)
}

func u0348() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u0349() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 7
	return fmt.Sprint(x)
}

func u0350() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u0351() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<7 - 1)
	return fmt.Sprint(r)
}

func u0352() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1 << 63)
	return fmt.Sprint(r)
}

func u0353() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (^7)
	return fmt.Sprint(r)
}

func u0355() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u0356() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 255 % 16
	return fmt.Sprint(r)
}

func u0357() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<5-1<<2
	return fmt.Sprint(r)
}

func u0358() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<31 - 1&^x
	return fmt.Sprint(r)
}

func u0359() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u0360() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u0361() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<40 - 1) - x
	return fmt.Sprint(r)
}

func u0362() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<40 - 1
	return fmt.Sprint(r)
}

func u0363() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 7
	return fmt.Sprint(x)
}

func u0365() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<31 - 1
	return fmt.Sprint(r)
}

func u0366() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u0367() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 3*5
	return fmt.Sprint(r)
}

func u0368() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u0369() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0xFF)
	return fmt.Sprint(r)
}

func u0371() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == (7)
	return fmt.Sprint(r)
}

func u0372() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 3 * 5
	return fmt.Sprint(x)
}

func u0375() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= -(1 << 7)
	return fmt.Sprint(x)
}

func u0376() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 3 * 5 &^ x
	return fmt.Sprint(r)
}

func u0378() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<8 - 1
	return fmt.Sprint(x)
}

func u0379() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 3*5
	return fmt.Sprint(r)
}

func u0381() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 7
	return fmt.Sprint(x)
}

func u0382() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0xFF
	return fmt.Sprint(x)
}

func u0383() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 6/2
	return fmt.Sprint(r)
}

func u0386() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u0387() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0x7F &^ 0x0F) - x
	return fmt.Sprint(r)
}

func u0388() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= ((1<<31 - 1) * 2)
	return fmt.Sprint(r)
}

func u0390() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<63 - 1
	return fmt.Sprint(x)
}

func u0391() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 7
	return fmt.Sprint(r)
}

func u0392() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= (7)
	return fmt.Sprint(x)
}

func u0393() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<7-1
	return fmt.Sprint(r)
}

func u0394() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (-1)
	return fmt.Sprint(r)
}

func u0396() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<8 - 1
	return fmt.Sprint(x)
}

func u0397() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0xFFFF) - x
	return fmt.Sprint(r)
}

func u0398() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += -1
	return fmt.Sprint(x)
}

func u0399() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (7) - x
	return fmt.Sprint(r)
}

func u0402() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u0403() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u0404() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u0405() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<8 - 1
	return fmt.Sprint(x)
}

func u0407() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0410() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 1 << 31
	return fmt.Sprint(r)
}

func u0411() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (6 / 2)
	return fmt.Sprint(r)
}

func u0412() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += (7)
	return fmt.Sprint(x)
}

func u0413() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= (1<<31 - 1) * 2
	return fmt.Sprint(x)
}

func u0415() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<15|1<<3
	return fmt.Sprint(r)
}

func u0417() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0418() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<32 - 1)
	return fmt.Sprint(r)
}

func u0419() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<64 - 1)
	return fmt.Sprint(r)
}

func u0420() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u0421() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<15-1
	return fmt.Sprint(r)
}

func u0423() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0xFF << 8
	return fmt.Sprint(x)
}

func u0424() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u0426() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<15-1
	return fmt.Sprint(r)
}

func u0427() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (3 * 5)
	return fmt.Sprint(r)
}

func u0428() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0429() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 0xFF << 8
	return fmt.Sprint(r)
}

func u0430() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u0433() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 255 % 16
	return fmt.Sprint(r)
}

func u0434() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u0435() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u0437() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * ((1<<31 - 1) * 2)
	return fmt.Sprint(r)
}

func u0438() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0439() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u0440() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<40 - 1
	return fmt.Sprint(r)
}

func u0441() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u0442() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 7
	return fmt.Sprint(r)
}

func u0443() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<3 - 1&^x
	return fmt.Sprint(r)
}

func u0444() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0446() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (255 % 16)
	return fmt.Sprint(r)
}

func u0449() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u0450() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<7-1
	return fmt.Sprint(r)
}

func u0453() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 3 * 5
	return fmt.Sprint(r)
}

func u0454() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1 << 32
	return fmt.Sprint(x)
}

func u0455() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0xFFFFFFFF
	return fmt.Sprint(r)
}

func u0456() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < (7)
	return fmt.Sprint(r)
}

func u0457() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= -1
	return fmt.Sprint(x)
}

func u0458() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & (7)
	return fmt.Sprint(r)
}

func u0459() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < ^7
	return fmt.Sprint(r)
}

func u0460() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u0461() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<40 - 1)
	return fmt.Sprint(r)
}

func u0462() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u0463() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<31 - 1
	return fmt.Sprint(r)
}

func u0464() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1 << 32
	return fmt.Sprint(x)
}

func u0465() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= ^7
	return fmt.Sprint(x)
}

func u0467() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 255%16
	return fmt.Sprint(r)
}

func u0469() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&0xF0 | 0x0F
	return fmt.Sprint(r)
}

func u0470() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<63 - 1&^x
	return fmt.Sprint(r)
}

func u0471() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u0472() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (3 * 5)
	return fmt.Sprint(r)
}

func u0473() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0xFF << 8)
	return fmt.Sprint(r)
}

func u0474() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0480() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u0481() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0482() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 255 % 16 &^ x
	return fmt.Sprint(r)
}

func u0484() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u0485() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0486() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (7)
	return fmt.Sprint(r)
}

func u0488() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u0490() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0493() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / ((1<<31 - 1) * 2)
	return fmt.Sprint(r)
}

func u0494() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 3 * 5
	return fmt.Sprint(x)
}

func u0495() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (7)
	return fmt.Sprint(r)
}

func u0496() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0497() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (3 * 5)
	return fmt.Sprint(r)
}

func u0498() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<15 | 1<<3)
	return fmt.Sprint(r)
}

func u0499() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0502() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<8 - 1)
	return fmt.Sprint(r)
}

func u0503() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 255 % 16
	return fmt.Sprint(x)
}

func u0504() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 7
	return fmt.Sprint(x)
}

func u0505() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 6 / 2
	return fmt.Sprint(x)
}

func u0506() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (7)
	return fmt.Sprint(r)
}

func u0507() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<31 - 1)
	return fmt.Sprint(r)
}

func u0508() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<31 - 1)
	return fmt.Sprint(r)
}

func u0509() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 0xFF << 8
	return fmt.Sprint(r)
}

func u0512() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<31
	return fmt.Sprint(r)
}

func u0515() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0xFF << 8) - x
	return fmt.Sprint(r)
}

func u0516() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<3 - 1
	return fmt.Sprint(x)
}

func u0517() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (6 / 2)
	return fmt.Sprint(r)
}

func u0519() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 7
	return fmt.Sprint(x)
}

func u0520() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 255 % 16
	return fmt.Sprint(r)
}

func u0521() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<5 - 1<<2
	return fmt.Sprint(r)
}

func u0522() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<31 - 1)
	return fmt.Sprint(r)
}

func u0523() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<63 - 1)
	return fmt.Sprint(r)
}

func u0524() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 7
	return fmt.Sprint(r)
}

func u0525() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0x7F &^ 0x0F) - x
	return fmt.Sprint(r)
}

func u0527() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= -1
	return fmt.Sprint(x)
}

func u0528() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (6 / 2)
	return fmt.Sprint(r)
}

func u0529() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<16 - 1
	return fmt.Sprint(r)
}

func u0531() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1 << 32
	return fmt.Sprint(x)
}

func u0532() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 1 << 31
	return fmt.Sprint(r)
}

func u0533() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0xFFFF
	return fmt.Sprint(x)
}

func u0534() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (7)
	return fmt.Sprint(r)
}

func u0535() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0537() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<7 - 1) - x
	return fmt.Sprint(r)
}

func u0538() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0539() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u0540() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1 << 32)
	return fmt.Sprint(r)
}

func u0541() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0542() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0xFF << 8
	return fmt.Sprint(x)
}

func u0543() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (-(1 << 7))
	return fmt.Sprint(r)
}

func u0545() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1 << 63) - x
	return fmt.Sprint(r)
}

func u0546() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u0547() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<5 - 1<<2
	return fmt.Sprint(r)
}

func u0549() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<32 - 1)
	return fmt.Sprint(r)
}

func u0552() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<7 - 1)
	return fmt.Sprint(r)
}

func u0555() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u0556() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (3 * 5)
	return fmt.Sprint(r)
}

func u0557() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u0558() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<63
	return fmt.Sprint(r)
}

func u0559() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 1 << 31
	return fmt.Sprint(r)
}

func u0560() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 3*5
	return fmt.Sprint(r)
}

func u0562() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 255%16
	return fmt.Sprint(r)
}

func u0565() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0566() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<3 - 1
	return fmt.Sprint(x)
}

func u0567() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (7)
	return fmt.Sprint(r)
}

func u0568() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u0570() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == (1<<31-1)*2
	return fmt.Sprint(r)
}

func u0572() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (3 * 5)
	return fmt.Sprint(r)
}

func u0573() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<31 - 1)
	return fmt.Sprint(r)
}

func u0574() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u0575() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u0576() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFF << 8)
	return fmt.Sprint(r)
}

func u0577() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<63
	return fmt.Sprint(r)
}

func u0578() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u0580() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u0581() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (7)
	return fmt.Sprint(r)
}

func u0582() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 0xFFFF
	return fmt.Sprint(x)
}

func u0583() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= (7)
	return fmt.Sprint(x)
}

func u0585() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 1 << 32
	return fmt.Sprint(r)
}

func u0586() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := ^7 &^ x
	return fmt.Sprint(r)
}

func u0587() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (0xFF << 8)
	return fmt.Sprint(r)
}

func u0588() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u0590() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<8 - 1&^x
	return fmt.Sprint(r)
}

func u0592() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u0593() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<31-1
	return fmt.Sprint(r)
}

func u0596() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 3 * 5
	return fmt.Sprint(r)
}

func u0597() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0598() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u0599() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (-(1 << 7))
	return fmt.Sprint(r)
}

func u0600() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<8 - 1)
	return fmt.Sprint(r)
}

func u0601() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1 << 31) - x
	return fmt.Sprint(r)
}

func u0603() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0604() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0606() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == -(1 << 7)
	return fmt.Sprint(r)
}

func u0608() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u0609() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<31 - 1)
	return fmt.Sprint(r)
}

func u0610() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += (7)
	return fmt.Sprint(x)
}

func u0611() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<15 - 1
	return fmt.Sprint(x)
}

func u0612() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0613() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<15 - 1
	return fmt.Sprint(x)
}

func u0614() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xFFFFFFFF &^ x
	return fmt.Sprint(r)
}

func u0615() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (7)
	return fmt.Sprint(r)
}

func u0617() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<8 - 1
	return fmt.Sprint(x)
}

func u0618() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u0620() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<7 - 1
	return fmt.Sprint(r)
}

func u0622() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<31 - 1) * 2
	return fmt.Sprint(r)
}

func u0623() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 0xFF << 8
	return fmt.Sprint(x)
}

func u0624() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 0xFF
	return fmt.Sprint(r)
}

func u0626() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<40 - 1)
	return fmt.Sprint(r)
}

func u0628() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0xFFFF
	return fmt.Sprint(x)
}

func u0629() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == (1<<31-1)*2
	return fmt.Sprint(r)
}

func u0631() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<3 - 1
	return fmt.Sprint(x)
}

func u0632() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 3 * 5
	return fmt.Sprint(x)
}

func u0633() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<64 - 1)
	return fmt.Sprint(r)
}

func u0634() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<4 + 1<<2&^x
	return fmt.Sprint(r)
}

func u0635() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0xFF) - x
	return fmt.Sprint(r)
}

func u0637() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0638() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (7)
	return fmt.Sprint(r)
}

func u0639() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ -1
	return fmt.Sprint(r)
}

func u0640() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ -1
	return fmt.Sprint(r)
}

func u0641() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u0642() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<64 - 1
	return fmt.Sprint(x)
}

func u0643() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<63 - 1
	return fmt.Sprint(r)
}

func u0645() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<8 - 1
	return fmt.Sprint(x)
}

func u0646() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u0648() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^0xF0 | 0x0F
	return fmt.Sprint(r)
}

func u0650() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<4+1<<2
	return fmt.Sprint(r)
}

func u0651() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<16 - 1) - x
	return fmt.Sprint(r)
}

func u0652() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0xFFFF)
	return fmt.Sprint(r)
}

func u0653() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<8 - 1)
	return fmt.Sprint(r)
}

func u0654() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 255 % 16
	return fmt.Sprint(x)
}

func u0655() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 6 / 2
	return fmt.Sprint(x)
}

func u0656() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<32
	return fmt.Sprint(r)
}

func u0657() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (6 / 2)
	return fmt.Sprint(r)
}

func u0659() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u0663() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 7
	return fmt.Sprint(r)
}

func u0664() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u0666() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 7
	return fmt.Sprint(x)
}

func u0667() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u0668() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<32 - 1)
	return fmt.Sprint(r)
}

func u0670() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ ^7
	return fmt.Sprint(r)
}

func u0671() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0xFFFF
	return fmt.Sprint(r)
}

func u0672() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (-1)
	return fmt.Sprint(r)
}

func u0674() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u0675() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0xFF) - x
	return fmt.Sprint(r)
}

func u0676() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u0677() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1 << 63
	return fmt.Sprint(x)
}

func u0678() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<63 - 1
	return fmt.Sprint(x)
}

func u0679() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<3-1
	return fmt.Sprint(r)
}

func u0681() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<15 - 1
	return fmt.Sprint(x)
}

func u0682() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<63 - 1
	return fmt.Sprint(r)
}

func u0683() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (7) - x
	return fmt.Sprint(r)
}

func u0684() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u0685() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u0686() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 0xFF << 8
	return fmt.Sprint(r)
}

func u0687() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFF)
	return fmt.Sprint(r)
}

func u0688() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<32 - 1
	return fmt.Sprint(r)
}

func u0689() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<40 - 1
	return fmt.Sprint(x)
}

func u0690() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<8 - 1)
	return fmt.Sprint(r)
}

func u0691() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<3 - 1
	return fmt.Sprint(r)
}

func u0692() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u0693() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<3 - 1
	return fmt.Sprint(x)
}

func u0694() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u0695() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0698() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u0700() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 6 / 2
	return fmt.Sprint(x)
}

func u0701() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 7
	return fmt.Sprint(x)
}

func u0702() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 0x7F &^ 0x0F
	return fmt.Sprint(r)
}

func u0704() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<16 - 1
	return fmt.Sprint(x)
}

func u0705() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<15 - 1
	return fmt.Sprint(x)
}

func u0706() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<63 - 1)
	return fmt.Sprint(r)
}

func u0707() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0708() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<7 - 1
	return fmt.Sprint(r)
}

func u0709() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u0710() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0xFF<<8
	return fmt.Sprint(r)
}

func u0711() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (3 * 5)
	return fmt.Sprint(r)
}

func u0713() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<7 - 1) - x
	return fmt.Sprint(r)
}

func u0714() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u0715() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += (1<<3 - 1)
	return fmt.Sprint(x)
}

func u0716() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 1 << 31
	return fmt.Sprint(r)
}

func u0718() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 7
	return fmt.Sprint(x)
}

func u0719() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 0xFF << 8
	return fmt.Sprint(r)
}

func u0720() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (7)
	return fmt.Sprint(r)
}

func u0722() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= (7)
	return fmt.Sprint(x)
}

func u0723() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u0724() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 3 * 5
	return fmt.Sprint(r)
}

func u0725() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0726() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xFF << 8)
	return fmt.Sprint(r)
}

func u0727() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<7 - 1
	return fmt.Sprint(x)
}

func u0728() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (0xFF)
	return fmt.Sprint(r)
}

func u0729() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 1 << 63
	return fmt.Sprint(r)
}

func u0731() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0xFFFF
	return fmt.Sprint(x)
}

func u0732() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 255%16
	return fmt.Sprint(r)
}

func u0733() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<8 - 1
	return fmt.Sprint(x)
}

func u0734() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<8 - 1)
	return fmt.Sprint(r)
}

func u0736() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 3 * 5
	return fmt.Sprint(r)
}

func u0737() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u0738() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (3 * 5)
	return fmt.Sprint(r)
}

func u0739() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 6 / 2
	return fmt.Sprint(x)
}

func u0740() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 7
	return fmt.Sprint(x)
}

func u0741() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 255 % 16
	return fmt.Sprint(r)
}

func u0742() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u0744() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 3 * 5
	return fmt.Sprint(x)
}

func u0745() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<8 - 1)
	return fmt.Sprint(r)
}

func u0746() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0xF0|0x0F
	return fmt.Sprint(r)
}

func u0747() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<63 - 1
	return fmt.Sprint(x)
}

func u0748() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<8 - 1
	return fmt.Sprint(r)
}

func u0749() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<8 - 1
	return fmt.Sprint(r)
}

func u0751() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xFFFF
	return fmt.Sprint(x)
}

func u0752() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 3*5
	return fmt.Sprint(r)
}

func u0753() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u0755() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<15 | 1<<3)
	return fmt.Sprint(r)
}

func u0756() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u0757() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<7-1
	return fmt.Sprint(r)
}

func u0758() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | -(1 << 7)
	return fmt.Sprint(r)
}

func u0760() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFF)
	return fmt.Sprint(r)
}

func u0761() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0xFF
	return fmt.Sprint(x)
}

func u0762() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<15 - 1
	return fmt.Sprint(x)
}

func u0764() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<3 - 1
	return fmt.Sprint(x)
}

func u0765() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (3 * 5)
	return fmt.Sprint(r)
}

func u0766() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u0767() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<63 - 1
	return fmt.Sprint(x)
}

func u0768() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<8-1
	return fmt.Sprint(r)
}

func u0770() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 0x7F&^0x0F
	return fmt.Sprint(r)
}

func u0771() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<3-1
	return fmt.Sprint(r)
}

func u0773() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 7
	return fmt.Sprint(x)
}

func u0775() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 0xFFFF
	return fmt.Sprint(x)
}

func u0776() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u0777() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u0778() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<5-1<<2
	return fmt.Sprint(r)
}

func u0779() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<16 - 1
	return fmt.Sprint(x)
}

func u0780() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<64 - 1
	return fmt.Sprint(r)
}

func u0781() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (-(1 << 7))
	return fmt.Sprint(r)
}

func u0782() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 0xFF
	return fmt.Sprint(r)
}

func u0783() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u0784() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0x7F &^ 0x0F) - x
	return fmt.Sprint(r)
}

func u0785() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0786() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0787() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1 << 32)
	return fmt.Sprint(r)
}

func u0788() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<7 - 1
	return fmt.Sprint(x)
}

func u0789() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFF << 8)
	return fmt.Sprint(r)
}

func u0790() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0791() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (7) - x
	return fmt.Sprint(r)
}

func u0792() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xFF &^ x
	return fmt.Sprint(r)
}

func u0793() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<63 - 1
	return fmt.Sprint(x)
}

func u0795() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<31 - 1)
	return fmt.Sprint(r)
}

func u0796() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u0798() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (0xFFFF)
	return fmt.Sprint(r)
}

func u0799() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0xFF
	return fmt.Sprint(x)
}

func u0800() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u0801() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<63 - 1
	return fmt.Sprint(r)
}

func u0802() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xFFFF &^ x
	return fmt.Sprint(r)
}

func u0803() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<16 - 1
	return fmt.Sprint(r)
}

func u0804() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<5 - 1<<2
	return fmt.Sprint(r)
}

func u0805() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 1 << 63
	return fmt.Sprint(r)
}

func u0806() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u0807() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u0809() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0812() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u0813() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<31 - 1
	return fmt.Sprint(x)
}

func u0814() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1 << 31
	return fmt.Sprint(x)
}

func u0817() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u0819() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 1 << 63
	return fmt.Sprint(r)
}

func u0820() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u0821() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<15 | 1<<3)
	return fmt.Sprint(r)
}

func u0822() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 7
	return fmt.Sprint(x)
}

func u0824() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= (7)
	return fmt.Sprint(x)
}

func u0825() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (3 * 5)
	return fmt.Sprint(r)
}

func u0826() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0829() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 0xFF<<8
	return fmt.Sprint(r)
}

func u0830() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<32 - 1
	return fmt.Sprint(x)
}

func u0831() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<3 - 1&^x
	return fmt.Sprint(r)
}

func u0832() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u0833() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<8 - 1)
	return fmt.Sprint(r)
}

func u0834() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<3 - 1
	return fmt.Sprint(x)
}

func u0837() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0839() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 6 / 2
	return fmt.Sprint(x)
}

func u0840() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (6 / 2)
	return fmt.Sprint(r)
}

func u0842() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (3 * 5)
	return fmt.Sprint(r)
}

func u0843() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0846() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (-(1 << 7))
	return fmt.Sprint(r)
}

func u0847() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<16 - 1)
	return fmt.Sprint(r)
}

func u0848() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<15|1<<3
	return fmt.Sprint(r)
}

func u0850() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<64 - 1
	return fmt.Sprint(r)
}

func u0851() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (^7)
	return fmt.Sprint(r)
}

func u0852() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0xFFFFFFFF)
	return fmt.Sprint(r)
}

func u0856() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (7)
	return fmt.Sprint(r)
}

func u0859() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<31 - 1) - x
	return fmt.Sprint(r)
}

func u0862() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (3 * 5)
	return fmt.Sprint(r)
}

func u0863() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<32 - 1
	return fmt.Sprint(x)
}

func u0864() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u0865() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | ^7
	return fmt.Sprint(r)
}

func u0866() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 7
	return fmt.Sprint(x)
}

func u0867() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<31 - 1)
	return fmt.Sprint(r)
}

func u0869() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 6 / 2 &^ x
	return fmt.Sprint(r)
}

func u0870() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<8 - 1)
	return fmt.Sprint(r)
}

func u0871() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0x7F&^0x0F
	return fmt.Sprint(r)
}

func u0872() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0xFFFF
	return fmt.Sprint(x)
}

func u0874() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0875() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (255 % 16)
	return fmt.Sprint(r)
}

func u0876() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u0877() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<31 - 1)
	return fmt.Sprint(r)
}

func u0878() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0xFFFF
	return fmt.Sprint(x)
}

func u0879() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0xFF << 8
	return fmt.Sprint(x)
}

func u0881() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u0882() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<15 | 1<<3)
	return fmt.Sprint(r)
}

func u0883() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0885() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<40 - 1
	return fmt.Sprint(x)
}

func u0886() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0887() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0xF0 | 0x0F) - x
	return fmt.Sprint(r)
}

func u0889() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<8 - 1)
	return fmt.Sprint(r)
}

func u0890() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<4 + 1<<2) - x
	return fmt.Sprint(r)
}

func u0891() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0x7F &^ 0x0F &^ x
	return fmt.Sprint(r)
}

func u0892() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u0894() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<7 - 1
	return fmt.Sprint(x)
}

func u0895() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 255 % 16
	return fmt.Sprint(r)
}

func u0896() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<63 - 1
	return fmt.Sprint(r)
}

func u0897() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xFF &^ x
	return fmt.Sprint(r)
}

func u0898() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 7
	return fmt.Sprint(x)
}

func u0899() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<7 - 1)
	return fmt.Sprint(r)
}

func u0900() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1 << 63)
	return fmt.Sprint(r)
}

func u0903() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0x7F&^0x0F
	return fmt.Sprint(r)
}

func u0905() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (7)
	return fmt.Sprint(r)
}

func u0906() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 3*5
	return fmt.Sprint(r)
}

func u0908() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0909() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 3*5
	return fmt.Sprint(r)
}

func u0911() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<16 - 1)
	return fmt.Sprint(r)
}

func u0912() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<16 - 1)
	return fmt.Sprint(r)
}

func u0913() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (6 / 2)
	return fmt.Sprint(r)
}

func u0914() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0915() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (7)
	return fmt.Sprint(r)
}

func u0916() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<5 - 1<<2
	return fmt.Sprint(r)
}

func u0917() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (0xFFFFFFFF)
	return fmt.Sprint(r)
}

func u0918() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u0919() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1 << 63) - x
	return fmt.Sprint(r)
}

func u0920() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (7)
	return fmt.Sprint(r)
}

func u0921() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<15 - 1
	return fmt.Sprint(x)
}

func u0922() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (255 % 16)
	return fmt.Sprint(r)
}

func u0924() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<7 - 1
	return fmt.Sprint(x)
}

func u0927() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<3 - 1
	return fmt.Sprint(x)
}

func u0928() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= (7)
	return fmt.Sprint(x)
}

func u0929() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0xFF
	return fmt.Sprint(r)
}

func u0930() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ -(1 << 7)
	return fmt.Sprint(r)
}

func u0932() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<31 - 1
	return fmt.Sprint(x)
}

func u0934() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xFF)
	return fmt.Sprint(r)
}

func u0936() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u0937() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xFF << 8)
	return fmt.Sprint(r)
}

func u0938() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0xF0 | 0x0F
	return fmt.Sprint(r)
}

func u0939() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0xFF
	return fmt.Sprint(x)
}

func u0940() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xFF)
	return fmt.Sprint(r)
}

func u0941() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u0942() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<3-1
	return fmt.Sprint(r)
}

func u0943() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<40 - 1
	return fmt.Sprint(r)
}

func u0944() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u0945() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<15 - 1
	return fmt.Sprint(x)
}

func u0946() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1 << 32)
	return fmt.Sprint(r)
}

func u0947() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 1 << 31
	return fmt.Sprint(r)
}

func u0949() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<15 - 1
	return fmt.Sprint(x)
}

func u0951() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<7 - 1
	return fmt.Sprint(r)
}

func u0952() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 3 * 5
	return fmt.Sprint(x)
}

func u0953() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<16 - 1
	return fmt.Sprint(x)
}

func u0954() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0955() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<7 - 1)
	return fmt.Sprint(r)
}

func u0957() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<15 - 1)
	return fmt.Sprint(r)
}

func u0958() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0xFFFFFFFF)
	return fmt.Sprint(r)
}

func u0959() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= ^7
	return fmt.Sprint(x)
}

func u0960() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 7
	return fmt.Sprint(r)
}

func u0961() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u0963() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<3 - 1) - x
	return fmt.Sprint(r)
}

func u0965() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u0967() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= ^7
	return fmt.Sprint(x)
}

func u0968() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<7 - 1
	return fmt.Sprint(x)
}

func u0970() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0973() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<32 - 1
	return fmt.Sprint(x)
}

func u0974() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u0976() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0xFF << 8
	return fmt.Sprint(x)
}

func u0977() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= -(1 << 7)
	return fmt.Sprint(x)
}

func u0978() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 0x7F &^ 0x0F
	return fmt.Sprint(r)
}

func u0979() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<31 - 1
	return fmt.Sprint(x)
}

func u0982() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<32 - 1
	return fmt.Sprint(x)
}

func u0983() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u0984() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<8 - 1
	return fmt.Sprint(x)
}

func u0986() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < -1
	return fmt.Sprint(r)
}

func u0987() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (-1)
	return fmt.Sprint(r)
}

func u0989() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0xFFFF)
	return fmt.Sprint(r)
}

func u0990() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<8 - 1
	return fmt.Sprint(r)
}

func u0993() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<8 - 1
	return fmt.Sprint(r)
}

func u0994() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 255 % 16
	return fmt.Sprint(x)
}

func u0997() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<3 - 1)
	return fmt.Sprint(r)
}

func u0999() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0xFF
	return fmt.Sprint(x)
}

func u1001() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0xF0 | 0x0F
	return fmt.Sprint(r)
}

func u1002() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<31 - 1)
	return fmt.Sprint(r)
}

func u1003() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (6 / 2)
	return fmt.Sprint(r)
}

func u1004() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (255 % 16)
	return fmt.Sprint(r)
}

func u1006() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (255 % 16)
	return fmt.Sprint(r)
}

func u1007() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<7 - 1)
	return fmt.Sprint(r)
}

func u1008() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0xFFFF
	return fmt.Sprint(r)
}

func u1009() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u1010() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 7 &^ x
	return fmt.Sprint(r)
}

func u1012() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<4 + 1<<2&^x
	return fmt.Sprint(r)
}

func u1013() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (6 / 2)
	return fmt.Sprint(r)
}

func u1014() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 6 / 2
	return fmt.Sprint(x)
}

func u1015() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xFF
	return fmt.Sprint(x)
}

func u1016() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (3 * 5) - x
	return fmt.Sprint(r)
}

func u1018() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1020() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xFFFF &^ x
	return fmt.Sprint(r)
}

func u1021() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (7) &^ x
	return fmt.Sprint(r)
}

func u1022() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & (1<<31 - 1) * 2
	return fmt.Sprint(r)
}

func u1023() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<4 + 1<<2&^x
	return fmt.Sprint(r)
}

func u1024() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u1025() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0xFF << 8
	return fmt.Sprint(x)
}

func u1026() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= (1<<31 - 1) * 2
	return fmt.Sprint(x)
}

func u1028() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<8 - 1
	return fmt.Sprint(r)
}

func u1029() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<15 | 1<<3)
	return fmt.Sprint(r)
}

func u1030() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < -(1 << 7)
	return fmt.Sprint(r)
}

func u1031() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (7)
	return fmt.Sprint(r)
}

func u1032() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<7 - 1
	return fmt.Sprint(r)
}

func u1034() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<31 - 1)
	return fmt.Sprint(r)
}

func u1035() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 6 / 2
	return fmt.Sprint(r)
}

func u1036() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<63 - 1
	return fmt.Sprint(r)
}

func u1037() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 6 / 2
	return fmt.Sprint(x)
}

func u1038() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<63 - 1
	return fmt.Sprint(x)
}

func u1039() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0xFF << 8
	return fmt.Sprint(x)
}

func u1042() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u1043() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (3 * 5)
	return fmt.Sprint(r)
}

func u1044() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<32 - 1
	return fmt.Sprint(r)
}

func u1045() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1048() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFFFF)
	return fmt.Sprint(r)
}

func u1050() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<8 - 1)
	return fmt.Sprint(r)
}

func u1051() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<32 - 1
	return fmt.Sprint(x)
}

func u1053() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<15 - 1
	return fmt.Sprint(x)
}

func u1055() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<3 - 1
	return fmt.Sprint(x)
}

func u1058() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1 << 63
	return fmt.Sprint(x)
}

func u1059() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0xFFFFFFFF)
	return fmt.Sprint(r)
}

func u1060() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0xFFFFFFFF)
	return fmt.Sprint(r)
}

func u1061() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 3 * 5
	return fmt.Sprint(x)
}

func u1062() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (7)
	return fmt.Sprint(r)
}

func u1063() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xFF << 8
	return fmt.Sprint(x)
}

func u1064() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u1065() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (7)
	return fmt.Sprint(r)
}

func u1066() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (0xFF << 8)
	return fmt.Sprint(r)
}

func u1067() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<8 - 1
	return fmt.Sprint(x)
}

func u1068() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<3 - 1
	return fmt.Sprint(r)
}

func u1069() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<3-1
	return fmt.Sprint(r)
}

func u1070() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<40 - 1
	return fmt.Sprint(r)
}

func u1071() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u1073() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<40 - 1
	return fmt.Sprint(x)
}

func u1074() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<3 - 1
	return fmt.Sprint(x)
}

func u1075() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1076() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= (1<<31 - 1) * 2
	return fmt.Sprint(x)
}

func u1078() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<64 - 1
	return fmt.Sprint(r)
}

func u1080() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (255 % 16)
	return fmt.Sprint(r)
}

func u1082() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0xF0 | 0x0F
	return fmt.Sprint(r)
}

func u1083() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFF)
	return fmt.Sprint(r)
}

func u1084() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1 << 63
	return fmt.Sprint(x)
}

func u1085() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<63 - 1)
	return fmt.Sprint(r)
}

func u1086() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 7
	return fmt.Sprint(x)
}

func u1087() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1 << 63)
	return fmt.Sprint(r)
}

func u1088() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 7
	return fmt.Sprint(x)
}

func u1089() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<31 - 1
	return fmt.Sprint(x)
}

func u1090() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<31 - 1
	return fmt.Sprint(r)
}

func u1091() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u1092() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<32 - 1)
	return fmt.Sprint(r)
}

func u1093() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 0xFF
	return fmt.Sprint(r)
}

func u1094() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 1 << 32
	return fmt.Sprint(r)
}

func u1095() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1096() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 7
	return fmt.Sprint(r)
}

func u1098() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 3 * 5 &^ x
	return fmt.Sprint(r)
}

func u1099() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<31 - 1) - x
	return fmt.Sprint(r)
}

func u1100() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 7 &^ x
	return fmt.Sprint(r)
}

func u1104() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<31 - 1) - x
	return fmt.Sprint(r)
}

func u1106() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (6 / 2)
	return fmt.Sprint(r)
}

func u1107() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u1108() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u1109() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (7) - x
	return fmt.Sprint(r)
}

func u1110() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 0xFF<<8
	return fmt.Sprint(r)
}

func u1112() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= (1<<31 - 1) * 2
	return fmt.Sprint(x)
}

func u1113() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u1115() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1 << 63
	return fmt.Sprint(x)
}

func u1116() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= (7)
	return fmt.Sprint(x)
}

func u1119() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<7 - 1
	return fmt.Sprint(x)
}

func u1120() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 255 % 16
	return fmt.Sprint(x)
}

func u1121() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 6 / 2
	return fmt.Sprint(x)
}

func u1122() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := -(1 << 7) &^ x
	return fmt.Sprint(r)
}

func u1123() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<16 - 1
	return fmt.Sprint(x)
}

func u1125() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<8 - 1
	return fmt.Sprint(x)
}

func u1127() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<32
	return fmt.Sprint(r)
}

func u1129() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<32 - 1
	return fmt.Sprint(x)
}

func u1130() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0xFF)
	return fmt.Sprint(r)
}

func u1131() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<15 - 1&^x
	return fmt.Sprint(r)
}

func u1133() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0xFFFFFFFF)
	return fmt.Sprint(r)
}

func u1135() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (7) &^ x
	return fmt.Sprint(r)
}

func u1136() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1 << 32)
	return fmt.Sprint(r)
}

func u1138() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 3 * 5
	return fmt.Sprint(x)
}

func u1139() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<31 - 1
	return fmt.Sprint(r)
}

func u1140() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= ^7
	return fmt.Sprint(x)
}

func u1141() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (7)
	return fmt.Sprint(r)
}

func u1142() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 6 / 2
	return fmt.Sprint(x)
}

func u1143() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<31 - 1)
	return fmt.Sprint(r)
}

func u1144() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 255 % 16
	return fmt.Sprint(x)
}

func u1145() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= -(1 << 7)
	return fmt.Sprint(x)
}

func u1146() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<16-1
	return fmt.Sprint(r)
}

func u1148() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (6 / 2)
	return fmt.Sprint(r)
}

func u1149() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (6 / 2)
	return fmt.Sprint(r)
}

func u1150() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (7)
	return fmt.Sprint(r)
}

func u1151() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 0xFF << 8
	return fmt.Sprint(x)
}

func u1152() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= (1<<31 - 1) * 2
	return fmt.Sprint(x)
}

func u1154() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (^7)
	return fmt.Sprint(r)
}

func u1158() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 255%16
	return fmt.Sprint(r)
}

func u1159() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFF)
	return fmt.Sprint(r)
}

func u1160() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0xFF)
	return fmt.Sprint(r)
}

func u1161() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u1162() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1163() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFF << 8)
	return fmt.Sprint(r)
}

func u1164() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0xF0 | 0x0F
	return fmt.Sprint(r)
}

func u1165() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1 << 31)
	return fmt.Sprint(r)
}

func u1166() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<15 | 1<<3&^x
	return fmt.Sprint(r)
}

func u1167() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1 << 32
	return fmt.Sprint(x)
}

func u1170() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0xFF
	return fmt.Sprint(r)
}

func u1172() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 255%16
	return fmt.Sprint(r)
}

func u1173() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (3 * 5) - x
	return fmt.Sprint(r)
}

func u1175() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<5 - 1<<2
	return fmt.Sprint(r)
}

func u1176() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u1178() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 255 % 16
	return fmt.Sprint(x)
}

func u1180() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1 << 31 &^ x
	return fmt.Sprint(r)
}

func u1181() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1 << 32)
	return fmt.Sprint(r)
}

func u1182() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<3 - 1
	return fmt.Sprint(x)
}

func u1183() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (255 % 16)
	return fmt.Sprint(r)
}

func u1184() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1185() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFF << 8)
	return fmt.Sprint(r)
}

func u1188() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 6/2
	return fmt.Sprint(r)
}

func u1190() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u1191() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<32 - 1
	return fmt.Sprint(x)
}

func u1192() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u1193() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (6 / 2)
	return fmt.Sprint(r)
}

func u1195() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u1196() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<16 - 1
	return fmt.Sprint(r)
}

func u1197() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 1 << 32
	return fmt.Sprint(r)
}

func u1198() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u1201() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0xFFFFFFFF) - x
	return fmt.Sprint(r)
}

func u1202() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<63 - 1
	return fmt.Sprint(x)
}

func u1204() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < (7)
	return fmt.Sprint(r)
}

func u1205() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1206() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 1 << 63
	return fmt.Sprint(r)
}

func u1207() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<16 - 1
	return fmt.Sprint(r)
}

func u1208() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1209() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1212() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (0xFF)
	return fmt.Sprint(r)
}

func u1213() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1214() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (7)
	return fmt.Sprint(r)
}

func u1215() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u1216() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u1217() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u1218() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<40 - 1
	return fmt.Sprint(r)
}

func u1219() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 0xFF
	return fmt.Sprint(r)
}

func u1222() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (255 % 16)
	return fmt.Sprint(r)
}

func u1223() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<40 - 1
	return fmt.Sprint(r)
}

func u1225() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<8 - 1
	return fmt.Sprint(r)
}

func u1228() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (3 * 5)
	return fmt.Sprint(r)
}

func u1229() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<3-1
	return fmt.Sprint(r)
}

func u1230() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 255 % 16
	return fmt.Sprint(x)
}

func u1231() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 3*5
	return fmt.Sprint(r)
}

func u1232() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<16 - 1
	return fmt.Sprint(x)
}

func u1233() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 7
	return fmt.Sprint(x)
}

func u1234() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<63 - 1
	return fmt.Sprint(r)
}

func u1235() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<16-1
	return fmt.Sprint(r)
}

func u1236() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 1 << 32
	return fmt.Sprint(r)
}

func u1240() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<63 - 1)
	return fmt.Sprint(r)
}

func u1241() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<64 - 1
	return fmt.Sprint(r)
}

func u1242() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (0xFF << 8)
	return fmt.Sprint(r)
}

func u1243() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u1244() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xF0 | 0x0F&^x
	return fmt.Sprint(r)
}

func u1245() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<63
	return fmt.Sprint(r)
}

func u1246() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<3-1
	return fmt.Sprint(r)
}

func u1247() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<7 - 1
	return fmt.Sprint(x)
}

func u1248() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<63 - 1
	return fmt.Sprint(r)
}

func u1249() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u1250() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1251() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<8 - 1)
	return fmt.Sprint(r)
}

func u1255() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 6 / 2
	return fmt.Sprint(x)
}

func u1256() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0x7F&^0x0F
	return fmt.Sprint(r)
}

func u1257() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<32 - 1)
	return fmt.Sprint(r)
}

func u1259() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 0xFFFFFFFF
	return fmt.Sprint(r)
}

func u1260() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1261() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<15 - 1
	return fmt.Sprint(r)
}

func u1263() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (7)
	return fmt.Sprint(r)
}

func u1264() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 6/2
	return fmt.Sprint(r)
}

func u1265() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<63 - 1)
	return fmt.Sprint(r)
}

func u1266() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<32 - 1) - x
	return fmt.Sprint(r)
}

func u1267() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1271() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<64 - 1
	return fmt.Sprint(x)
}

func u1273() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<5 - 1<<2&^x
	return fmt.Sprint(r)
}

func u1277() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1278() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<63
	return fmt.Sprint(r)
}

func u1279() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u1282() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<3 - 1
	return fmt.Sprint(x)
}

func u1283() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<15 - 1)
	return fmt.Sprint(r)
}

func u1284() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0xFF << 8
	return fmt.Sprint(x)
}

func u1285() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u1286() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<64 - 1
	return fmt.Sprint(x)
}

func u1287() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ ((1<<31 - 1) * 2)
	return fmt.Sprint(r)
}

func u1289() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<3 - 1&^x
	return fmt.Sprint(r)
}

func u1290() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1291() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (3 * 5)
	return fmt.Sprint(r)
}

func u1292() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<3 - 1
	return fmt.Sprint(r)
}

func u1293() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<32 - 1
	return fmt.Sprint(x)
}

func u1296() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<64 - 1
	return fmt.Sprint(x)
}

func u1298() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (7)
	return fmt.Sprint(r)
}

func u1299() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u1300() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u1301() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 3*5
	return fmt.Sprint(r)
}

func u1302() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (6 / 2)
	return fmt.Sprint(r)
}

func u1303() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&0xF0 | 0x0F
	return fmt.Sprint(r)
}

func u1304() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 3 * 5
	return fmt.Sprint(r)
}

func u1308() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<7 - 1)
	return fmt.Sprint(r)
}

func u1309() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0xFFFF
	return fmt.Sprint(x)
}

func u1311() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0x7F&^0x0F
	return fmt.Sprint(r)
}

func u1312() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (3 * 5)
	return fmt.Sprint(r)
}

func u1313() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & (1<<31 - 1) * 2
	return fmt.Sprint(r)
}

func u1314() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<5 - 1<<2&^x
	return fmt.Sprint(r)
}

func u1315() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u1316() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u1317() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (^7)
	return fmt.Sprint(r)
}

func u1318() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<3 - 1) &^ x
	return fmt.Sprint(r)
}

func u1319() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 6 / 2
	return fmt.Sprint(x)
}

func u1320() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<63 - 1)
	return fmt.Sprint(r)
}

func u1321() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := ((1<<31 - 1) * 2) - x
	return fmt.Sprint(r)
}

func u1323() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1325() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0xFF
	return fmt.Sprint(x)
}

func u1327() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u1328() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += (7)
	return fmt.Sprint(x)
}

func u1329() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u1330() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<15 - 1)
	return fmt.Sprint(r)
}

func u1331() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xFF &^ x
	return fmt.Sprint(r)
}

func u1332() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u1335() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<15 - 1
	return fmt.Sprint(r)
}

func u1336() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u1338() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<15 - 1)
	return fmt.Sprint(r)
}

func u1340() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1 << 31
	return fmt.Sprint(x)
}

func u1343() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<7 - 1)
	return fmt.Sprint(r)
}

func u1344() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<40 - 1) - x
	return fmt.Sprint(r)
}

func u1348() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<31 - 1)
	return fmt.Sprint(r)
}

func u1349() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 7
	return fmt.Sprint(x)
}

func u1351() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ ((1<<31 - 1) * 2)
	return fmt.Sprint(r)
}

func u1352() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1353() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0xFFFF
	return fmt.Sprint(x)
}

func u1354() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u1355() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (7)
	return fmt.Sprint(r)
}

func u1356() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1358() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<64 - 1
	return fmt.Sprint(r)
}

func u1359() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 255%16
	return fmt.Sprint(r)
}

func u1360() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u1361() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<7 - 1
	return fmt.Sprint(r)
}

func u1363() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u1366() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 6 / 2
	return fmt.Sprint(x)
}

func u1369() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<3 - 1
	return fmt.Sprint(r)
}

func u1370() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u1372() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & ^7
	return fmt.Sprint(r)
}

func u1374() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (7) &^ x
	return fmt.Sprint(r)
}

func u1375() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u1376() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u1378() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (255 % 16)
	return fmt.Sprint(r)
}

func u1379() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u1380() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<16 - 1
	return fmt.Sprint(x)
}

func u1381() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= (1<<31 - 1) * 2
	return fmt.Sprint(x)
}

func u1383() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 6 / 2
	return fmt.Sprint(x)
}

func u1384() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0xFF) - x
	return fmt.Sprint(r)
}

func u1385() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<3-1
	return fmt.Sprint(r)
}

func u1386() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<5 - 1<<2
	return fmt.Sprint(r)
}

func u1387() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xF0 | 0x0F&^x
	return fmt.Sprint(r)
}

func u1388() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<16 - 1)
	return fmt.Sprint(r)
}

func u1389() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u1391() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u1393() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<16 - 1
	return fmt.Sprint(r)
}

func u1394() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0xFFFF)
	return fmt.Sprint(r)
}

func u1395() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<15-1
	return fmt.Sprint(r)
}

func u1397() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 7
	return fmt.Sprint(x)
}

func u1398() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u1399() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFFFF)
	return fmt.Sprint(r)
}

func u1401() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 255%16
	return fmt.Sprint(r)
}

func u1402() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= -1
	return fmt.Sprint(x)
}

func u1403() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u1406() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<7 - 1)
	return fmt.Sprint(r)
}

func u1407() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1 << 32
	return fmt.Sprint(x)
}

func u1408() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<32 - 1
	return fmt.Sprint(r)
}

func u1409() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= (7)
	return fmt.Sprint(x)
}

func u1410() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 6 / 2
	return fmt.Sprint(r)
}

func u1411() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<32 - 1
	return fmt.Sprint(x)
}

func u1412() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 255%16
	return fmt.Sprint(r)
}

func u1414() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 255 % 16
	return fmt.Sprint(x)
}

func u1415() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u1416() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 7
	return fmt.Sprint(x)
}

func u1417() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0xFFFFFFFF) - x
	return fmt.Sprint(r)
}

func u1419() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 7
	return fmt.Sprint(r)
}

func u1423() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 3 * 5 &^ x
	return fmt.Sprint(r)
}

func u1424() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (7)
	return fmt.Sprint(r)
}

func u1425() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<16 - 1
	return fmt.Sprint(r)
}

func u1427() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<64 - 1
	return fmt.Sprint(x)
}

func u1429() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1 << 31)
	return fmt.Sprint(r)
}

func u1430() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u1431() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1 << 31
	return fmt.Sprint(x)
}

func u1432() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<3 - 1) - x
	return fmt.Sprint(r)
}

func u1433() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<8 - 1
	return fmt.Sprint(x)
}

func u1435() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<7-1
	return fmt.Sprint(r)
}

func u1436() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= -(1 << 7)
	return fmt.Sprint(x)
}

func u1437() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 7
	return fmt.Sprint(r)
}

func u1438() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0x7F&^0x0F
	return fmt.Sprint(r)
}

func u1439() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | (7)
	return fmt.Sprint(r)
}

func u1442() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ -1
	return fmt.Sprint(r)
}

func u1443() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= (7)
	return fmt.Sprint(x)
}

func u1444() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u1445() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u1448() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1449() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<32 - 1
	return fmt.Sprint(x)
}

func u1450() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<7 - 1)
	return fmt.Sprint(r)
}

func u1451() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<5 - 1<<2
	return fmt.Sprint(r)
}

func u1454() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u1455() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (3 * 5)
	return fmt.Sprint(r)
}

func u1456() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (-1)
	return fmt.Sprint(r)
}

func u1458() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0xFF << 8) - x
	return fmt.Sprint(r)
}

func u1460() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<40 - 1
	return fmt.Sprint(r)
}

func u1461() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1463() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u1464() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1 << 32)
	return fmt.Sprint(r)
}

func u1465() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1466() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<7 - 1
	return fmt.Sprint(x)
}

func u1467() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 1 << 63
	return fmt.Sprint(r)
}

func u1469() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<63-1
	return fmt.Sprint(r)
}

func u1471() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (6 / 2)
	return fmt.Sprint(r)
}

func u1473() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0xFFFF
	return fmt.Sprint(r)
}

func u1474() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u1475() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<63 - 1
	return fmt.Sprint(x)
}

func u1476() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 3*5
	return fmt.Sprint(r)
}

func u1477() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (255 % 16)
	return fmt.Sprint(r)
}

func u1478() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 0xFF
	return fmt.Sprint(r)
}

func u1479() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1 << 32
	return fmt.Sprint(x)
}

func u1480() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1 << 31
	return fmt.Sprint(x)
}

func u1481() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1482() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (0xFFFF)
	return fmt.Sprint(r)
}

func u1483() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == -1
	return fmt.Sprint(r)
}

func u1485() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (7)
	return fmt.Sprint(r)
}

func u1486() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 6 / 2
	return fmt.Sprint(x)
}

func u1487() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u1488() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0xFF
	return fmt.Sprint(x)
}

func u1490() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<15 - 1)
	return fmt.Sprint(r)
}

func u1491() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xFF &^ x
	return fmt.Sprint(r)
}

func u1492() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<31 - 1
	return fmt.Sprint(x)
}

func u1493() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (0xFFFF)
	return fmt.Sprint(r)
}

func u1494() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xFF)
	return fmt.Sprint(r)
}

func u1496() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<63 - 1
	return fmt.Sprint(r)
}

func u1497() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & (7)
	return fmt.Sprint(r)
}

func u1498() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | (7)
	return fmt.Sprint(r)
}

func u1499() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0x7F &^ 0x0F &^ x
	return fmt.Sprint(r)
}

func u1500() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (^7)
	return fmt.Sprint(r)
}

func u1501() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= -(1 << 7)
	return fmt.Sprint(x)
}

func u1503() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<7 - 1)
	return fmt.Sprint(r)
}

func u1504() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (6 / 2)
	return fmt.Sprint(r)
}

func u1505() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1 << 32)
	return fmt.Sprint(r)
}

func u1507() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<32 - 1
	return fmt.Sprint(r)
}

func u1508() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<15 - 1)
	return fmt.Sprint(r)
}

func u1511() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 7
	return fmt.Sprint(x)
}

func u1512() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1 << 31
	return fmt.Sprint(x)
}

func u1515() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u1516() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 6/2
	return fmt.Sprint(r)
}

func u1518() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (3 * 5)
	return fmt.Sprint(r)
}

func u1519() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<64 - 1
	return fmt.Sprint(x)
}

func u1520() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u1521() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<8 - 1
	return fmt.Sprint(x)
}

func u1522() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xFF << 8 &^ x
	return fmt.Sprint(r)
}

func u1523() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 255 % 16
	return fmt.Sprint(x)
}

func u1524() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<40 - 1
	return fmt.Sprint(x)
}

func u1525() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<31 - 1
	return fmt.Sprint(x)
}

func u1527() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u1528() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xFFFF)
	return fmt.Sprint(r)
}

func u1529() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u1530() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (0xFF << 8)
	return fmt.Sprint(r)
}

func u1531() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<63 - 1
	return fmt.Sprint(x)
}

func u1532() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<64 - 1
	return fmt.Sprint(r)
}

func u1533() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<16 - 1)
	return fmt.Sprint(r)
}

func u1534() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<8 - 1) - x
	return fmt.Sprint(r)
}

func u1535() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 255%16
	return fmt.Sprint(r)
}

func u1536() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u1537() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (0xFFFF)
	return fmt.Sprint(r)
}

func u1539() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 6 / 2
	return fmt.Sprint(x)
}

func u1540() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0xFFFF
	return fmt.Sprint(x)
}

func u1541() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0xFF
	return fmt.Sprint(x)
}

func u1542() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (255 % 16)
	return fmt.Sprint(r)
}

func u1543() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<16 - 1
	return fmt.Sprint(x)
}

func u1544() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xFF
	return fmt.Sprint(x)
}

func u1545() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<40 - 1
	return fmt.Sprint(x)
}

func u1546() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<16 - 1
	return fmt.Sprint(x)
}

func u1547() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<15 - 1
	return fmt.Sprint(r)
}

func u1550() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 3 * 5
	return fmt.Sprint(x)
}

func u1552() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<15 - 1
	return fmt.Sprint(r)
}

func u1553() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<40 - 1)
	return fmt.Sprint(r)
}

func u1554() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 6 / 2
	return fmt.Sprint(x)
}

func u1555() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u1557() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<5 - 1<<2&^x
	return fmt.Sprint(r)
}

func u1558() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & -(1 << 7)
	return fmt.Sprint(r)
}

func u1559() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<5 - 1<<2) - x
	return fmt.Sprint(r)
}

func u1562() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<40 - 1
	return fmt.Sprint(r)
}

func u1563() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<15 - 1
	return fmt.Sprint(r)
}

func u1564() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u1565() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0xFF
	return fmt.Sprint(x)
}

func u1567() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<8 - 1&^x
	return fmt.Sprint(r)
}

func u1569() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xFF)
	return fmt.Sprint(r)
}

func u1570() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1571() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0xFF
	return fmt.Sprint(x)
}

func u1572() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (6 / 2)
	return fmt.Sprint(r)
}

func u1573() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 6/2
	return fmt.Sprint(r)
}

func u1576() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 3*5
	return fmt.Sprint(r)
}

func u1578() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u1579() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0xFFFF
	return fmt.Sprint(x)
}

func u1580() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & (7)
	return fmt.Sprint(r)
}

func u1581() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0xFFFF
	return fmt.Sprint(r)
}

func u1582() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<8 - 1
	return fmt.Sprint(r)
}

func u1583() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (6 / 2)
	return fmt.Sprint(r)
}

func u1585() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<31 - 1
	return fmt.Sprint(x)
}

func u1586() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 7
	return fmt.Sprint(x)
}

func u1587() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<15 - 1
	return fmt.Sprint(r)
}

func u1588() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<15 - 1&^x
	return fmt.Sprint(r)
}

func u1589() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<32
	return fmt.Sprint(r)
}

func u1590() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (7)
	return fmt.Sprint(r)
}

func u1591() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 7
	return fmt.Sprint(r)
}

func u1594() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0xFFFFFFFF
	return fmt.Sprint(r)
}

func u1595() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (6 / 2)
	return fmt.Sprint(r)
}

func u1597() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<3 - 1
	return fmt.Sprint(x)
}

func u1598() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 3 * 5
	return fmt.Sprint(x)
}

func u1599() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == -1
	return fmt.Sprint(r)
}

func u1601() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<32 - 1
	return fmt.Sprint(x)
}

func u1603() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 255 % 16
	return fmt.Sprint(x)
}

func u1604() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<15 - 1)
	return fmt.Sprint(r)
}

func u1605() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (0xFF << 8)
	return fmt.Sprint(r)
}

func u1607() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<5 - 1<<2
	return fmt.Sprint(r)
}

func u1608() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 0xFF
	return fmt.Sprint(r)
}

func u1610() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1613() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u1614() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1 << 32)
	return fmt.Sprint(r)
}

func u1616() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | (1<<31-1)*2
	return fmt.Sprint(r)
}

func u1617() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<15 | 1<<3)
	return fmt.Sprint(r)
}

func u1618() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u1619() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 0xFFFFFFFF
	return fmt.Sprint(r)
}

func u1620() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += (1<<3 - 1)
	return fmt.Sprint(x)
}

func u1622() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (255 % 16)
	return fmt.Sprint(r)
}

func u1624() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (7)
	return fmt.Sprint(r)
}

func u1626() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 255 % 16
	return fmt.Sprint(x)
}

func u1627() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<3 - 1
	return fmt.Sprint(x)
}

func u1628() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<64 - 1
	return fmt.Sprint(x)
}

func u1629() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<7 - 1
	return fmt.Sprint(x)
}

func u1630() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0xFFFF
	return fmt.Sprint(r)
}

func u1632() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1633() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (6 / 2) - x
	return fmt.Sprint(r)
}

func u1634() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 255 % 16
	return fmt.Sprint(x)
}

func u1635() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1 << 31
	return fmt.Sprint(x)
}

func u1636() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u1637() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xFFFF)
	return fmt.Sprint(r)
}

func u1639() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 7
	return fmt.Sprint(r)
}

func u1640() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u1641() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= (7)
	return fmt.Sprint(x)
}

func u1642() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1643() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & -1
	return fmt.Sprint(r)
}

func u1648() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u1649() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 255 % 16
	return fmt.Sprint(x)
}

func u1650() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0xFF<<8
	return fmt.Sprint(r)
}

func u1651() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 7
	return fmt.Sprint(x)
}

func u1652() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<7 - 1
	return fmt.Sprint(x)
}

func u1654() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<15 - 1
	return fmt.Sprint(r)
}

func u1655() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1657() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0x7F&^0x0F
	return fmt.Sprint(r)
}

func u1658() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<8 - 1)
	return fmt.Sprint(r)
}

func u1659() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xFF &^ x
	return fmt.Sprint(r)
}

func u1660() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1 << 31)
	return fmt.Sprint(r)
}

func u1662() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<7 - 1
	return fmt.Sprint(x)
}

func u1663() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u1664() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xFF)
	return fmt.Sprint(r)
}

func u1665() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 7 &^ x
	return fmt.Sprint(r)
}

func u1666() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (6 / 2) - x
	return fmt.Sprint(r)
}

func u1667() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (255 % 16)
	return fmt.Sprint(r)
}

func u1669() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<8 - 1)
	return fmt.Sprint(r)
}

func u1670() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u1671() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1 << 63)
	return fmt.Sprint(r)
}

func u1672() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<8 - 1
	return fmt.Sprint(x)
}

func u1674() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0xFFFF
	return fmt.Sprint(x)
}

func u1675() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (0xFF << 8)
	return fmt.Sprint(r)
}

func u1676() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= (1<<31 - 1) * 2
	return fmt.Sprint(x)
}

func u1677() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<16 - 1)
	return fmt.Sprint(r)
}

func u1678() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (0xFFFF)
	return fmt.Sprint(r)
}

func u1680() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<7 - 1)
	return fmt.Sprint(r)
}

func u1681() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1 << 31
	return fmt.Sprint(x)
}

func u1684() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<3 - 1
	return fmt.Sprint(x)
}

func u1686() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u1689() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 0xFF
	return fmt.Sprint(x)
}

func u1691() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<40 - 1
	return fmt.Sprint(x)
}

func u1694() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= -(1 << 7)
	return fmt.Sprint(x)
}

func u1695() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<7-1
	return fmt.Sprint(r)
}

func u1696() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<3-1
	return fmt.Sprint(r)
}

func u1698() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u1699() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (-(1 << 7))
	return fmt.Sprint(r)
}

func u1701() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1 << 32
	return fmt.Sprint(x)
}

func u1702() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1703() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 255 % 16
	return fmt.Sprint(x)
}

func u1704() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<4 + 1<<2
	return fmt.Sprint(x)
}

func u1705() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (255 % 16)
	return fmt.Sprint(r)
}

func u1706() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (-1)
	return fmt.Sprint(r)
}

func u1707() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<31 - 1
	return fmt.Sprint(r)
}

func u1708() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<16 - 1
	return fmt.Sprint(x)
}

func u1709() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= (1<<31 - 1) * 2
	return fmt.Sprint(x)
}

func u1710() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<32 - 1
	return fmt.Sprint(r)
}

func u1711() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0xFFFFFFFF
	return fmt.Sprint(r)
}

func u1713() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<16 - 1)
	return fmt.Sprint(r)
}

func u1714() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<31 - 1)
	return fmt.Sprint(r)
}

func u1715() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0xFF << 8
	return fmt.Sprint(x)
}

func u1716() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<8 - 1
	return fmt.Sprint(x)
}

func u1717() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xFF &^ x
	return fmt.Sprint(r)
}

func u1719() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<8 - 1)
	return fmt.Sprint(r)
}

func u1720() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<7 - 1
	return fmt.Sprint(x)
}

func u1721() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1722() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<5 - 1<<2
	return fmt.Sprint(r)
}

func u1723() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (-(1 << 7)) - x
	return fmt.Sprint(r)
}

func u1724() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<7 - 1
	return fmt.Sprint(x)
}

func u1725() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 255 % 16
	return fmt.Sprint(x)
}

func u1727() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u1728() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u1730() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0xFF<<8
	return fmt.Sprint(r)
}

func u1731() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0xFF
	return fmt.Sprint(r)
}

func u1732() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 6 / 2
	return fmt.Sprint(x)
}

func u1733() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 255 % 16
	return fmt.Sprint(x)
}

func u1737() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0xFFFF
	return fmt.Sprint(r)
}

func u1739() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u1740() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<7 - 1
	return fmt.Sprint(r)
}

func u1741() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xFF)
	return fmt.Sprint(r)
}

func u1742() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0xFFFF
	return fmt.Sprint(x)
}

func u1743() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= -(1 << 7)
	return fmt.Sprint(x)
}

func u1744() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<32 - 1
	return fmt.Sprint(x)
}

func u1746() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u1747() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0xFF
	return fmt.Sprint(x)
}

func u1748() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1749() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u1750() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0x7F &^ 0x0F &^ x
	return fmt.Sprint(r)
}

func u1751() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<15 - 1
	return fmt.Sprint(x)
}

func u1752() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<3 - 1
	return fmt.Sprint(r)
}

func u1754() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 255 % 16
	return fmt.Sprint(r)
}

func u1756() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<31 - 1) - x
	return fmt.Sprint(r)
}

func u1758() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0x7F&^0x0F
	return fmt.Sprint(r)
}

func u1759() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<32 - 1
	return fmt.Sprint(x)
}

func u1760() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<63 - 1)
	return fmt.Sprint(r)
}

func u1761() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u1762() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<15 - 1
	return fmt.Sprint(r)
}

func u1764() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 255 % 16 &^ x
	return fmt.Sprint(r)
}

func u1765() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1 << 32 &^ x
	return fmt.Sprint(r)
}

func u1766() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0xFF<<8
	return fmt.Sprint(r)
}

func u1767() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0xFFFFFFFF
	return fmt.Sprint(r)
}

func u1768() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (255 % 16)
	return fmt.Sprint(r)
}

func u1770() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<8 - 1
	return fmt.Sprint(x)
}

func u1772() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<3 - 1&^x
	return fmt.Sprint(r)
}

func u1775() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<8 - 1&^x
	return fmt.Sprint(r)
}

func u1776() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 255 % 16
	return fmt.Sprint(r)
}

func u1777() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<7 - 1)
	return fmt.Sprint(r)
}

func u1778() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<15 | 1<<3)
	return fmt.Sprint(r)
}

func u1779() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u1781() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u1782() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 7
	return fmt.Sprint(r)
}

func u1783() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<15 | 1<<3)
	return fmt.Sprint(r)
}

func u1784() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (255 % 16)
	return fmt.Sprint(r)
}

func u1785() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1 << 63)
	return fmt.Sprint(r)
}

func u1786() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1787() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 3 * 5
	return fmt.Sprint(x)
}

func u1788() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 255%16
	return fmt.Sprint(r)
}

func u1789() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u1791() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (3 * 5)
	return fmt.Sprint(r)
}

func u1793() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 1 << 31
	return fmt.Sprint(r)
}

func u1795() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u1796() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= -1
	return fmt.Sprint(x)
}

func u1797() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<8 - 1
	return fmt.Sprint(x)
}

func u1800() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<15|1<<3
	return fmt.Sprint(r)
}

func u1803() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u1806() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 6 / 2
	return fmt.Sprint(x)
}

func u1808() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u1809() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xFFFF
	return fmt.Sprint(x)
}

func u1811() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= (7)
	return fmt.Sprint(x)
}

func u1812() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 7
	return fmt.Sprint(x)
}

func u1813() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1<<31 - 1
	return fmt.Sprint(x)
}

func u1814() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u1815() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= (7)
	return fmt.Sprint(x)
}

func u1816() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 7
	return fmt.Sprint(x)
}

func u1817() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<31 - 1
	return fmt.Sprint(x)
}

func u1818() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<15 - 1
	return fmt.Sprint(x)
}

func u1820() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0xFF<<8
	return fmt.Sprint(r)
}

func u1821() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<7 - 1)
	return fmt.Sprint(r)
}

func u1822() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<64 - 1) - x
	return fmt.Sprint(r)
}

func u1823() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= -1
	return fmt.Sprint(x)
}

func u1824() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u1825() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<8 - 1
	return fmt.Sprint(r)
}

func u1826() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFFFF)
	return fmt.Sprint(r)
}

func u1827() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 6 / 2
	return fmt.Sprint(r)
}

func u1828() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ 0xFFFFFFFF
	return fmt.Sprint(r)
}

func u1829() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == (7)
	return fmt.Sprint(r)
}

func u1831() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (6 / 2)
	return fmt.Sprint(r)
}

func u1832() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 6 / 2
	return fmt.Sprint(x)
}

func u1834() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<40 - 1)
	return fmt.Sprint(r)
}

func u1835() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (-1)
	return fmt.Sprint(r)
}

func u1838() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 255 % 16
	return fmt.Sprint(x)
}

func u1839() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (0x7F &^ 0x0F)
	return fmt.Sprint(r)
}

func u1840() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<8 - 1)
	return fmt.Sprint(r)
}

func u1841() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u1843() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<8 - 1
	return fmt.Sprint(x)
}

func u1844() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<3 - 1) - x
	return fmt.Sprint(r)
}

func u1845() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<3 - 1
	return fmt.Sprint(x)
}

func u1846() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<7-1
	return fmt.Sprint(r)
}

func u1847() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<32
	return fmt.Sprint(r)
}

func u1848() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= (1<<31 - 1) * 2
	return fmt.Sprint(x)
}

func u1849() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<15 - 1)
	return fmt.Sprint(r)
}

func u1850() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (7) &^ x
	return fmt.Sprint(r)
}

func u1851() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<31 - 1) * 2
	return fmt.Sprint(r)
}

func u1852() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u1853() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<3 - 1
	return fmt.Sprint(x)
}

func u1855() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1 << 31
	return fmt.Sprint(x)
}

func u1857() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1 << 32
	return fmt.Sprint(x)
}

func u1858() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 6/2
	return fmt.Sprint(r)
}

func u1859() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<8 - 1)
	return fmt.Sprint(r)
}

func u1860() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<31 - 1&^x
	return fmt.Sprint(r)
}

func u1861() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1862() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<63 - 1
	return fmt.Sprint(x)
}

func u1863() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<8 - 1
	return fmt.Sprint(x)
}

func u1865() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0xFFFF
	return fmt.Sprint(x)
}

func u1866() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += (1<<3 - 1)
	return fmt.Sprint(x)
}

func u1867() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u1868() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == (7)
	return fmt.Sprint(r)
}

func u1869() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<16 - 1
	return fmt.Sprint(r)
}

func u1870() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 255 % 16
	return fmt.Sprint(x)
}

func u1871() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == ^7
	return fmt.Sprint(r)
}

func u1872() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0xFFFF)
	return fmt.Sprint(r)
}

func u1873() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | -1
	return fmt.Sprint(r)
}

func u1875() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1 << 32)
	return fmt.Sprint(r)
}

func u1876() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ (1<<31-1)*2
	return fmt.Sprint(r)
}

func u1877() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<5 - 1<<2
	return fmt.Sprint(r)
}

func u1878() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u1879() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 255 % 16
	return fmt.Sprint(x)
}

func u1881() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u1882() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<15 - 1
	return fmt.Sprint(x)
}

func u1884() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<3 - 1) - x
	return fmt.Sprint(r)
}

func u1885() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1886() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<15 - 1
	return fmt.Sprint(x)
}

func u1887() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (7)
	return fmt.Sprint(r)
}

func u1888() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u1890() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1891() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<40 - 1
	return fmt.Sprint(r)
}

func u1893() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<15 - 1
	return fmt.Sprint(x)
}

func u1894() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0xFF)
	return fmt.Sprint(r)
}

func u1896() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1 << 31) - x
	return fmt.Sprint(r)
}

func u1899() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < (7)
	return fmt.Sprint(r)
}

func u1902() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 7
	return fmt.Sprint(x)
}

func u1903() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (6 / 2)
	return fmt.Sprint(r)
}

func u1904() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<3 - 1
	return fmt.Sprint(x)
}

func u1905() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & (7)
	return fmt.Sprint(r)
}

func u1906() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xFF
	return fmt.Sprint(x)
}

func u1907() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1908() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<15 - 1
	return fmt.Sprint(x)
}

func u1909() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u1910() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<31 - 1
	return fmt.Sprint(x)
}

func u1912() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 3*5
	return fmt.Sprint(r)
}

func u1914() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (0xFFFF)
	return fmt.Sprint(r)
}

func u1915() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1917() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<7-1
	return fmt.Sprint(r)
}

func u1919() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= (1<<31 - 1) * 2
	return fmt.Sprint(x)
}

func u1921() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0xFFFF)
	return fmt.Sprint(r)
}

func u1923() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<7 - 1) - x
	return fmt.Sprint(r)
}

func u1924() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (1<<32 - 1)
	return fmt.Sprint(r)
}

func u1925() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<64-1
	return fmt.Sprint(r)
}

func u1926() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<4+1<<2
	return fmt.Sprint(r)
}

func u1929() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u1931() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<64-1
	return fmt.Sprint(r)
}

func u1932() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0xFF)
	return fmt.Sprint(r)
}

func u1933() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0xFF
	return fmt.Sprint(r)
}

func u1934() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - ((1<<31 - 1) * 2)
	return fmt.Sprint(r)
}

func u1935() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u1936() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 6/2
	return fmt.Sprint(r)
}

func u1939() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0xFF
	return fmt.Sprint(r)
}

func u1941() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < -1
	return fmt.Sprint(r)
}

func u1944() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<7 - 1) - x
	return fmt.Sprint(r)
}

func u1945() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u1949() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<7 - 1
	return fmt.Sprint(x)
}

func u1950() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= ^7
	return fmt.Sprint(x)
}

func u1951() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u1952() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0xFF) - x
	return fmt.Sprint(r)
}

func u1953() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<15 - 1
	return fmt.Sprint(x)
}

func u1954() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (-(1 << 7))
	return fmt.Sprint(r)
}

func u1955() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | (7)
	return fmt.Sprint(r)
}

func u1957() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0xFF
	return fmt.Sprint(x)
}

func u1958() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u1961() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1 << 32
	return fmt.Sprint(x)
}

func u1962() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= (1<<31 - 1) * 2
	return fmt.Sprint(x)
}

func u1963() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (-(1 << 7))
	return fmt.Sprint(r)
}

func u1964() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | (7)
	return fmt.Sprint(r)
}

func u1965() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<3 - 1)
	return fmt.Sprint(r)
}

func u1966() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 1 << 31
	return fmt.Sprint(r)
}

func u1967() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<40 - 1
	return fmt.Sprint(r)
}

func u1969() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<64 - 1
	return fmt.Sprint(r)
}

func u1970() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<7 - 1) - x
	return fmt.Sprint(r)
}

func u1972() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u1974() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 7
	return fmt.Sprint(r)
}

func u1975() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<8 - 1
	return fmt.Sprint(x)
}

func u1976() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (^7)
	return fmt.Sprint(r)
}

func u1977() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 3 * 5
	return fmt.Sprint(x)
}

func u1978() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (3 * 5)
	return fmt.Sprint(r)
}

func u1979() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u1981() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0xFF)
	return fmt.Sprint(r)
}

func u1982() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u1986() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 0x7F&^0x0F
	return fmt.Sprint(r)
}

func u1991() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= (1<<3 - 1)
	return fmt.Sprint(x)
}

func u1992() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u1996() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<63 - 1
	return fmt.Sprint(r)
}

func u1997() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 3 * 5
	return fmt.Sprint(r)
}

func u1998() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<15 - 1
	return fmt.Sprint(r)
}

func u2000() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u2002() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 0xFF
	return fmt.Sprint(x)
}

func u2004() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xF0 | 0x0F&^x
	return fmt.Sprint(r)
}

func u2005() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 7
	return fmt.Sprint(x)
}

func u2006() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<16-1
	return fmt.Sprint(r)
}

func u2007() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<3 - 1
	return fmt.Sprint(x)
}

func u2008() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<3 - 1
	return fmt.Sprint(x)
}

func u2009() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 0xFFFF &^ x
	return fmt.Sprint(r)
}

func u2012() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u2013() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1 << 63
	return fmt.Sprint(x)
}

func u2014() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u2015() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u2016() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<5 - 1<<2&^x
	return fmt.Sprint(r)
}

func u2017() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 0xFF << 8
	return fmt.Sprint(r)
}

func u2018() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u2019() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u2020() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (-1)
	return fmt.Sprint(r)
}

func u2021() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (6 / 2)
	return fmt.Sprint(r)
}

func u2023() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<32 - 1
	return fmt.Sprint(x)
}

func u2024() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u2025() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<31 - 1) * 2
	return fmt.Sprint(r)
}

func u2026() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<40 - 1
	return fmt.Sprint(x)
}

func u2027() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 7 &^ x
	return fmt.Sprint(r)
}

func u2028() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (3 * 5) - x
	return fmt.Sprint(r)
}

func u2029() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 3 * 5
	return fmt.Sprint(x)
}

func u2030() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<5 - 1<<2) - x
	return fmt.Sprint(r)
}

func u2031() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= ^7
	return fmt.Sprint(x)
}

func u2032() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<5 - 1<<2
	return fmt.Sprint(r)
}

func u2034() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u2036() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (3 * 5)
	return fmt.Sprint(r)
}

func u2037() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<31
	return fmt.Sprint(r)
}

func u2039() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 6 / 2
	return fmt.Sprint(x)
}

func u2043() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<40 - 1)
	return fmt.Sprint(r)
}

func u2044() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1<<8 - 1
	return fmt.Sprint(x)
}

func u2045() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0xFF
	return fmt.Sprint(x)
}

func u2046() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u2047() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u2048() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= -(1 << 7)
	return fmt.Sprint(x)
}

func u2049() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<4 + 1<<2
	return fmt.Sprint(r)
}

func u2050() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<31
	return fmt.Sprint(r)
}

func u2051() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<32 - 1
	return fmt.Sprint(x)
}

func u2052() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0xF0 | 0x0F)
	return fmt.Sprint(r)
}

func u2053() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (0xFFFF)
	return fmt.Sprint(r)
}

func u2054() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u2056() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u2057() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u2059() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<3 - 1
	return fmt.Sprint(x)
}

func u2060() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<8 - 1
	return fmt.Sprint(x)
}

func u2061() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 6 / 2
	return fmt.Sprint(x)
}

func u2062() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0xF0 | 0x0F) - x
	return fmt.Sprint(r)
}

func u2066() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 1 << 63
	return fmt.Sprint(x)
}

func u2067() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<3 - 1
	return fmt.Sprint(r)
}

func u2068() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u2069() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u2070() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0xFF << 8)
	return fmt.Sprint(r)
}

func u2071() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0xF0 | 0x0F
	return fmt.Sprint(r)
}

func u2072() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= (7)
	return fmt.Sprint(x)
}

func u2073() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 6 / 2
	return fmt.Sprint(x)
}

func u2074() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (6 / 2) - x
	return fmt.Sprint(r)
}

func u2075() string {
	x := I16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u2076() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := ((1<<31 - 1) * 2) - x
	return fmt.Sprint(r)
}

func u2077() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u2079() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<15 | 1<<3
	return fmt.Sprint(r)
}

func u2080() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1 << 31
	return fmt.Sprint(x)
}

func u2083() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 1<<15|1<<3
	return fmt.Sprint(r)
}

func u2084() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | (7)
	return fmt.Sprint(r)
}

func u2086() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u2088() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<16 - 1
	return fmt.Sprint(r)
}

func u2089() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= (7)
	return fmt.Sprint(x)
}

func u2090() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (-(1 << 7))
	return fmt.Sprint(r)
}

func u2092() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<15 | 1<<3
	return fmt.Sprint(x)
}

func u2094() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= -1
	return fmt.Sprint(x)
}

func u2095() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 6 / 2
	return fmt.Sprint(x)
}

func u2096() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<32 - 1
	return fmt.Sprint(r)
}

func u2097() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0xF0 | 0x0F
	return fmt.Sprint(x)
}

func u2098() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 0xFF
	return fmt.Sprint(r)
}

func u2099() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 1<<15 - 1
	return fmt.Sprint(r)
}

func u2101() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1<<7 - 1)
	return fmt.Sprint(r)
}

func u2103() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= (7)
	return fmt.Sprint(x)
}

func u2104() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (6 / 2)
	return fmt.Sprint(r)
}

func u2105() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 1<<3 - 1
	return fmt.Sprint(x)
}

func u2106() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<4 + 1<<2)
	return fmt.Sprint(r)
}

func u2107() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 255 % 16
	return fmt.Sprint(x)
}

func u2108() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0xFFFF
	return fmt.Sprint(x)
}

func u2109() string {
	x := B8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<3 - 1)
	return fmt.Sprint(r)
}

func u2110() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<15 | 1<<3)
	return fmt.Sprint(r)
}

func u2111() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ -(1 << 7)
	return fmt.Sprint(r)
}

func u2113() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (0xFF << 8)
	return fmt.Sprint(r)
}

func u2115() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (1 << 31)
	return fmt.Sprint(r)
}

func u2117() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (7) - x
	return fmt.Sprint(r)
}

func u2119() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<3 - 1&^x
	return fmt.Sprint(r)
}

func u2120() string {
	x := uint8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<40 - 1
	return fmt.Sprint(r)
}

func u2121() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x < 0x7F&^0x0F
	return fmt.Sprint(r)
}

func u2123() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 3*5
	return fmt.Sprint(r)
}

func u2124() string {
	x := int16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u2125() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (3 * 5)
	return fmt.Sprint(r)
}

func u2126() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<5 - 1<<2)
	return fmt.Sprint(r)
}

func u2127() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 255%16
	return fmt.Sprint(r)
}

func u2130() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 7 &^ x
	return fmt.Sprint(r)
}

func u2131() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<15 - 1
	return fmt.Sprint(x)
}

func u2133() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0xFFFF
	return fmt.Sprint(x)
}

func u2134() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 0x7F &^ 0x0F
	return fmt.Sprint(x)
}

func u2135() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x * (1<<63 - 1)
	return fmt.Sprint(r)
}

func u2136() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 1<<16 - 1
	return fmt.Sprint(x)
}

func u2137() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1<<3 - 1
	return fmt.Sprint(x)
}

func u2139() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 6 / 2
	return fmt.Sprint(x)
}

func u2140() string {
	x := uint16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (255 % 16)
	return fmt.Sprint(r)
}

func u2141() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x / (0xFF)
	return fmt.Sprint(r)
}

func u2143() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x % (0xFFFFFFFF)
	return fmt.Sprint(r)
}

func u2148() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<7 - 1)
	return fmt.Sprint(r)
}

func u2150() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<40 - 1
	return fmt.Sprint(x)
}

func u2151() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x ^ 1<<32
	return fmt.Sprint(r)
}

func u2152() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 0xFF
	return fmt.Sprint(x)
}

func u2153() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= ^7
	return fmt.Sprint(x)
}

func u2154() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (7)
	return fmt.Sprint(r)
}

func u2155() string {
	x := uintptr(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := 1<<32 - 1&^x
	return fmt.Sprint(r)
}

func u2156() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x + (6 / 2)
	return fmt.Sprint(r)
}

func u2157() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 1<<7-1
	return fmt.Sprint(r)
}

func u2158() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<5 - 1<<2
	return fmt.Sprint(x)
}

func u2159() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<7 - 1
	return fmt.Sprint(x)
}

func u2160() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&^1<<31 - 1
	return fmt.Sprint(r)
}

func u2161() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 0xFFFFFFFF
	return fmt.Sprint(r)
}

func u2162() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0xFF
	return fmt.Sprint(x)
}

func u2163() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x &^ (1<<15 - 1)
	return fmt.Sprint(r)
}

func u2164() string {
	x := U32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<8 - 1)
	return fmt.Sprint(r)
}

func u2165() string {
	x := UP(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1<<7 - 1)
	return fmt.Sprint(r)
}

func u2167() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := ^7 &^ x
	return fmt.Sprint(r)
}

func u2168() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<7 - 1
	return fmt.Sprint(x)
}

func u2169() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 1 << 32
	return fmt.Sprint(x)
}

func u2171() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 1 << 31
	return fmt.Sprint(x)
}

func u2172() string {
	x := int32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x&1<<64 - 1
	return fmt.Sprint(r)
}

func u2173() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x += 1 << 63
	return fmt.Sprint(x)
}

func u2175() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x | 0xFFFF
	return fmt.Sprint(r)
}

func u2176() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x - (1 << 63)
	return fmt.Sprint(r)
}

func u2177() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= 6 / 2
	return fmt.Sprint(x)
}

func u2178() string {
	x := U16(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 7
	return fmt.Sprint(r)
}

func u2179() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (0x7F &^ 0x0F) - x
	return fmt.Sprint(r)
}

func u2180() string {
	x := uint64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x >= (0xFFFF)
	return fmt.Sprint(r)
}

func u2181() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x == 255%16
	return fmt.Sprint(r)
}

func u2183() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x |= 0xFF << 8
	return fmt.Sprint(x)
}

func u2184() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x %= 255 % 16
	return fmt.Sprint(x)
}

func u2188() string {
	x := int8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (7) - x
	return fmt.Sprint(r)
}

func u2189() string {
	x := I64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 7
	return fmt.Sprint(x)
}

func u2190() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x *= 0xFFFFFFFF
	return fmt.Sprint(x)
}

func u2192() string {
	x := I8(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x -= (7)
	return fmt.Sprint(x)
}

func u2193() string {
	x := I32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<15 - 1) - x
	return fmt.Sprint(r)
}

func u2194() string {
	x := U64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<15 - 1
	return fmt.Sprint(x)
}

func u2195() string {
	x := uint32(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := x & 0xFFFFFFFF
	return fmt.Sprint(r)
}

func u2196() string {
	x := int64(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x ^= 255 % 16
	return fmt.Sprint(x)
}

func u2197() string {
	x := uint(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	r := (1<<3 - 1) - x
	return fmt.Sprint(r)
}

func u2199() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &^= 1<<7 - 1
	return fmt.Sprint(x)
}

func u2200() string {
	x := int(0x6D)
	x |= x << 7
	x |= x << 13
	x |= x << 29
	x &= 1<<7 - 1
	return fmt.Sprint(x)
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(9, u0009)
	show(11, u0011)
	show(12, u0012)
	show(14, u0014)
	show(15, u0015)
	show(16, u0016)
	show(17, u0017)
	show(18, u0018)
	show(19, u0019)
	show(23, u0023)
	show(24, u0024)
	show(26, u0026)
	show(27, u0027)
	show(28, u0028)
	show(30, u0030)
	show(31, u0031)
	show(32, u0032)
	show(34, u0034)
	show(36, u0036)
	show(37, u0037)
	show(38, u0038)
	show(40, u0040)
	show(41, u0041)
	show(43, u0043)
	show(45, u0045)
	show(47, u0047)
	show(48, u0048)
	show(51, u0051)
	show(52, u0052)
	show(56, u0056)
	show(57, u0057)
	show(59, u0059)
	show(60, u0060)
	show(62, u0062)
	show(63, u0063)
	show(64, u0064)
	show(65, u0065)
	show(66, u0066)
	show(68, u0068)
	show(69, u0069)
	show(70, u0070)
	show(71, u0071)
	show(72, u0072)
	show(73, u0073)
	show(75, u0075)
	show(77, u0077)
	show(81, u0081)
	show(82, u0082)
	show(83, u0083)
	show(84, u0084)
	show(87, u0087)
	show(89, u0089)
	show(91, u0091)
	show(92, u0092)
	show(93, u0093)
	show(94, u0094)
	show(96, u0096)
	show(97, u0097)
	show(99, u0099)
	show(101, u0101)
	show(102, u0102)
	show(103, u0103)
	show(104, u0104)
	show(105, u0105)
	show(106, u0106)
	show(107, u0107)
	show(109, u0109)
	show(110, u0110)
	show(111, u0111)
	show(113, u0113)
	show(115, u0115)
	show(116, u0116)
	show(117, u0117)
	show(118, u0118)
	show(119, u0119)
	show(120, u0120)
	show(121, u0121)
	show(122, u0122)
	show(123, u0123)
	show(124, u0124)
	show(125, u0125)
	show(126, u0126)
	show(129, u0129)
	show(131, u0131)
	show(132, u0132)
	show(134, u0134)
	show(135, u0135)
	show(137, u0137)
	show(139, u0139)
	show(142, u0142)
	show(143, u0143)
	show(144, u0144)
	show(145, u0145)
	show(146, u0146)
	show(147, u0147)
	show(148, u0148)
	show(149, u0149)
	show(150, u0150)
	show(151, u0151)
	show(152, u0152)
	show(153, u0153)
	show(154, u0154)
	show(155, u0155)
	show(156, u0156)
	show(157, u0157)
	show(158, u0158)
	show(160, u0160)
	show(162, u0162)
	show(163, u0163)
	show(165, u0165)
	show(167, u0167)
	show(168, u0168)
	show(169, u0169)
	show(171, u0171)
	show(173, u0173)
	show(175, u0175)
	show(176, u0176)
	show(177, u0177)
	show(178, u0178)
	show(179, u0179)
	show(185, u0185)
	show(186, u0186)
	show(188, u0188)
	show(189, u0189)
	show(190, u0190)
	show(191, u0191)
	show(193, u0193)
	show(196, u0196)
	show(197, u0197)
	show(198, u0198)
	show(199, u0199)
	show(201, u0201)
	show(207, u0207)
	show(208, u0208)
	show(209, u0209)
	show(210, u0210)
	show(211, u0211)
	show(212, u0212)
	show(214, u0214)
	show(215, u0215)
	show(216, u0216)
	show(217, u0217)
	show(218, u0218)
	show(219, u0219)
	show(220, u0220)
	show(221, u0221)
	show(222, u0222)
	show(225, u0225)
	show(226, u0226)
	show(228, u0228)
	show(229, u0229)
	show(231, u0231)
	show(232, u0232)
	show(234, u0234)
	show(235, u0235)
	show(236, u0236)
	show(237, u0237)
	show(238, u0238)
	show(241, u0241)
	show(242, u0242)
	show(243, u0243)
	show(244, u0244)
	show(245, u0245)
	show(246, u0246)
	show(247, u0247)
	show(249, u0249)
	show(250, u0250)
	show(251, u0251)
	show(252, u0252)
	show(253, u0253)
	show(254, u0254)
	show(255, u0255)
	show(256, u0256)
	show(258, u0258)
	show(259, u0259)
	show(260, u0260)
	show(264, u0264)
	show(267, u0267)
	show(268, u0268)
	show(270, u0270)
	show(271, u0271)
	show(272, u0272)
	show(274, u0274)
	show(275, u0275)
	show(276, u0276)
	show(278, u0278)
	show(279, u0279)
	show(280, u0280)
	show(281, u0281)
	show(282, u0282)
	show(284, u0284)
	show(285, u0285)
	show(286, u0286)
	show(287, u0287)
	show(288, u0288)
	show(289, u0289)
	show(291, u0291)
	show(292, u0292)
	show(293, u0293)
	show(295, u0295)
	show(296, u0296)
	show(298, u0298)
	show(299, u0299)
	show(302, u0302)
	show(304, u0304)
	show(305, u0305)
	show(306, u0306)
	show(307, u0307)
	show(308, u0308)
	show(309, u0309)
	show(310, u0310)
	show(311, u0311)
	show(312, u0312)
	show(314, u0314)
	show(315, u0315)
	show(316, u0316)
	show(318, u0318)
	show(320, u0320)
	show(321, u0321)
	show(322, u0322)
	show(323, u0323)
	show(325, u0325)
	show(326, u0326)
	show(327, u0327)
	show(329, u0329)
	show(331, u0331)
	show(332, u0332)
	show(335, u0335)
	show(336, u0336)
	show(337, u0337)
	show(338, u0338)
	show(339, u0339)
	show(340, u0340)
	show(341, u0341)
	show(343, u0343)
	show(345, u0345)
	show(348, u0348)
	show(349, u0349)
	show(350, u0350)
	show(351, u0351)
	show(352, u0352)
	show(353, u0353)
	show(355, u0355)
	show(356, u0356)
	show(357, u0357)
	show(358, u0358)
	show(359, u0359)
	show(360, u0360)
	show(361, u0361)
	show(362, u0362)
	show(363, u0363)
	show(365, u0365)
	show(366, u0366)
	show(367, u0367)
	show(368, u0368)
	show(369, u0369)
	show(371, u0371)
	show(372, u0372)
	show(375, u0375)
	show(376, u0376)
	show(378, u0378)
	show(379, u0379)
	show(381, u0381)
	show(382, u0382)
	show(383, u0383)
	show(386, u0386)
	show(387, u0387)
	show(388, u0388)
	show(390, u0390)
	show(391, u0391)
	show(392, u0392)
	show(393, u0393)
	show(394, u0394)
	show(396, u0396)
	show(397, u0397)
	show(398, u0398)
	show(399, u0399)
	show(402, u0402)
	show(403, u0403)
	show(404, u0404)
	show(405, u0405)
	show(407, u0407)
	show(410, u0410)
	show(411, u0411)
	show(412, u0412)
	show(413, u0413)
	show(415, u0415)
	show(417, u0417)
	show(418, u0418)
	show(419, u0419)
	show(420, u0420)
	show(421, u0421)
	show(423, u0423)
	show(424, u0424)
	show(426, u0426)
	show(427, u0427)
	show(428, u0428)
	show(429, u0429)
	show(430, u0430)
	show(433, u0433)
	show(434, u0434)
	show(435, u0435)
	show(437, u0437)
	show(438, u0438)
	show(439, u0439)
	show(440, u0440)
	show(441, u0441)
	show(442, u0442)
	show(443, u0443)
	show(444, u0444)
	show(446, u0446)
	show(449, u0449)
	show(450, u0450)
	show(453, u0453)
	show(454, u0454)
	show(455, u0455)
	show(456, u0456)
	show(457, u0457)
	show(458, u0458)
	show(459, u0459)
	show(460, u0460)
	show(461, u0461)
	show(462, u0462)
	show(463, u0463)
	show(464, u0464)
	show(465, u0465)
	show(467, u0467)
	show(469, u0469)
	show(470, u0470)
	show(471, u0471)
	show(472, u0472)
	show(473, u0473)
	show(474, u0474)
	show(480, u0480)
	show(481, u0481)
	show(482, u0482)
	show(484, u0484)
	show(485, u0485)
	show(486, u0486)
	show(488, u0488)
	show(490, u0490)
	show(493, u0493)
	show(494, u0494)
	show(495, u0495)
	show(496, u0496)
	show(497, u0497)
	show(498, u0498)
	show(499, u0499)
	show(502, u0502)
	show(503, u0503)
	show(504, u0504)
	show(505, u0505)
	show(506, u0506)
	show(507, u0507)
	show(508, u0508)
	show(509, u0509)
	show(512, u0512)
	show(515, u0515)
	show(516, u0516)
	show(517, u0517)
	show(519, u0519)
	show(520, u0520)
	show(521, u0521)
	show(522, u0522)
	show(523, u0523)
	show(524, u0524)
	show(525, u0525)
	show(527, u0527)
	show(528, u0528)
	show(529, u0529)
	show(531, u0531)
	show(532, u0532)
	show(533, u0533)
	show(534, u0534)
	show(535, u0535)
	show(537, u0537)
	show(538, u0538)
	show(539, u0539)
	show(540, u0540)
	show(541, u0541)
	show(542, u0542)
	show(543, u0543)
	show(545, u0545)
	show(546, u0546)
	show(547, u0547)
	show(549, u0549)
	show(552, u0552)
	show(555, u0555)
	show(556, u0556)
	show(557, u0557)
	show(558, u0558)
	show(559, u0559)
	show(560, u0560)
	show(562, u0562)
	show(565, u0565)
	show(566, u0566)
	show(567, u0567)
	show(568, u0568)
	show(570, u0570)
	show(572, u0572)
	show(573, u0573)
	show(574, u0574)
	show(575, u0575)
	show(576, u0576)
	show(577, u0577)
	show(578, u0578)
	show(580, u0580)
	show(581, u0581)
	show(582, u0582)
	show(583, u0583)
	show(585, u0585)
	show(586, u0586)
	show(587, u0587)
	show(588, u0588)
	show(590, u0590)
	show(592, u0592)
	show(593, u0593)
	show(596, u0596)
	show(597, u0597)
	show(598, u0598)
	show(599, u0599)
	show(600, u0600)
	show(601, u0601)
	show(603, u0603)
	show(604, u0604)
	show(606, u0606)
	show(608, u0608)
	show(609, u0609)
	show(610, u0610)
	show(611, u0611)
	show(612, u0612)
	show(613, u0613)
	show(614, u0614)
	show(615, u0615)
	show(617, u0617)
	show(618, u0618)
	show(620, u0620)
	show(622, u0622)
	show(623, u0623)
	show(624, u0624)
	show(626, u0626)
	show(628, u0628)
	show(629, u0629)
	show(631, u0631)
	show(632, u0632)
	show(633, u0633)
	show(634, u0634)
	show(635, u0635)
	show(637, u0637)
	show(638, u0638)
	show(639, u0639)
	show(640, u0640)
	show(641, u0641)
	show(642, u0642)
	show(643, u0643)
	show(645, u0645)
	show(646, u0646)
	show(648, u0648)
	show(650, u0650)
	show(651, u0651)
	show(652, u0652)
	show(653, u0653)
	show(654, u0654)
	show(655, u0655)
	show(656, u0656)
	show(657, u0657)
	show(659, u0659)
	show(663, u0663)
	show(664, u0664)
	show(666, u0666)
	show(667, u0667)
	show(668, u0668)
	show(670, u0670)
	show(671, u0671)
	show(672, u0672)
	show(674, u0674)
	show(675, u0675)
	show(676, u0676)
	show(677, u0677)
	show(678, u0678)
	show(679, u0679)
	show(681, u0681)
	show(682, u0682)
	show(683, u0683)
	show(684, u0684)
	show(685, u0685)
	show(686, u0686)
	show(687, u0687)
	show(688, u0688)
	show(689, u0689)
	show(690, u0690)
	show(691, u0691)
	show(692, u0692)
	show(693, u0693)
	show(694, u0694)
	show(695, u0695)
	show(698, u0698)
	show(700, u0700)
	show(701, u0701)
	show(702, u0702)
	show(704, u0704)
	show(705, u0705)
	show(706, u0706)
	show(707, u0707)
	show(708, u0708)
	show(709, u0709)
	show(710, u0710)
	show(711, u0711)
	show(713, u0713)
	show(714, u0714)
	show(715, u0715)
	show(716, u0716)
	show(718, u0718)
	show(719, u0719)
	show(720, u0720)
	show(722, u0722)
	show(723, u0723)
	show(724, u0724)
	show(725, u0725)
	show(726, u0726)
	show(727, u0727)
	show(728, u0728)
	show(729, u0729)
	show(731, u0731)
	show(732, u0732)
	show(733, u0733)
	show(734, u0734)
	show(736, u0736)
	show(737, u0737)
	show(738, u0738)
	show(739, u0739)
	show(740, u0740)
	show(741, u0741)
	show(742, u0742)
	show(744, u0744)
	show(745, u0745)
	show(746, u0746)
	show(747, u0747)
	show(748, u0748)
	show(749, u0749)
	show(751, u0751)
	show(752, u0752)
	show(753, u0753)
	show(755, u0755)
	show(756, u0756)
	show(757, u0757)
	show(758, u0758)
	show(760, u0760)
	show(761, u0761)
	show(762, u0762)
	show(764, u0764)
	show(765, u0765)
	show(766, u0766)
	show(767, u0767)
	show(768, u0768)
	show(770, u0770)
	show(771, u0771)
	show(773, u0773)
	show(775, u0775)
	show(776, u0776)
	show(777, u0777)
	show(778, u0778)
	show(779, u0779)
	show(780, u0780)
	show(781, u0781)
	show(782, u0782)
	show(783, u0783)
	show(784, u0784)
	show(785, u0785)
	show(786, u0786)
	show(787, u0787)
	show(788, u0788)
	show(789, u0789)
	show(790, u0790)
	show(791, u0791)
	show(792, u0792)
	show(793, u0793)
	show(795, u0795)
	show(796, u0796)
	show(798, u0798)
	show(799, u0799)
	show(800, u0800)
	show(801, u0801)
	show(802, u0802)
	show(803, u0803)
	show(804, u0804)
	show(805, u0805)
	show(806, u0806)
	show(807, u0807)
	show(809, u0809)
	show(812, u0812)
	show(813, u0813)
	show(814, u0814)
	show(817, u0817)
	show(819, u0819)
	show(820, u0820)
	show(821, u0821)
	show(822, u0822)
	show(824, u0824)
	show(825, u0825)
	show(826, u0826)
	show(829, u0829)
	show(830, u0830)
	show(831, u0831)
	show(832, u0832)
	show(833, u0833)
	show(834, u0834)
	show(837, u0837)
	show(839, u0839)
	show(840, u0840)
	show(842, u0842)
	show(843, u0843)
	show(846, u0846)
	show(847, u0847)
	show(848, u0848)
	show(850, u0850)
	show(851, u0851)
	show(852, u0852)
	show(856, u0856)
	show(859, u0859)
	show(862, u0862)
	show(863, u0863)
	show(864, u0864)
	show(865, u0865)
	show(866, u0866)
	show(867, u0867)
	show(869, u0869)
	show(870, u0870)
	show(871, u0871)
	show(872, u0872)
	show(874, u0874)
	show(875, u0875)
	show(876, u0876)
	show(877, u0877)
	show(878, u0878)
	show(879, u0879)
	show(881, u0881)
	show(882, u0882)
	show(883, u0883)
	show(885, u0885)
	show(886, u0886)
	show(887, u0887)
	show(889, u0889)
	show(890, u0890)
	show(891, u0891)
	show(892, u0892)
	show(894, u0894)
	show(895, u0895)
	show(896, u0896)
	show(897, u0897)
	show(898, u0898)
	show(899, u0899)
	show(900, u0900)
	show(903, u0903)
	show(905, u0905)
	show(906, u0906)
	show(908, u0908)
	show(909, u0909)
	show(911, u0911)
	show(912, u0912)
	show(913, u0913)
	show(914, u0914)
	show(915, u0915)
	show(916, u0916)
	show(917, u0917)
	show(918, u0918)
	show(919, u0919)
	show(920, u0920)
	show(921, u0921)
	show(922, u0922)
	show(924, u0924)
	show(927, u0927)
	show(928, u0928)
	show(929, u0929)
	show(930, u0930)
	show(932, u0932)
	show(934, u0934)
	show(936, u0936)
	show(937, u0937)
	show(938, u0938)
	show(939, u0939)
	show(940, u0940)
	show(941, u0941)
	show(942, u0942)
	show(943, u0943)
	show(944, u0944)
	show(945, u0945)
	show(946, u0946)
	show(947, u0947)
	show(949, u0949)
	show(951, u0951)
	show(952, u0952)
	show(953, u0953)
	show(954, u0954)
	show(955, u0955)
	show(957, u0957)
	show(958, u0958)
	show(959, u0959)
	show(960, u0960)
	show(961, u0961)
	show(963, u0963)
	show(965, u0965)
	show(967, u0967)
	show(968, u0968)
	show(970, u0970)
	show(973, u0973)
	show(974, u0974)
	show(976, u0976)
	show(977, u0977)
	show(978, u0978)
	show(979, u0979)
	show(982, u0982)
	show(983, u0983)
	show(984, u0984)
	show(986, u0986)
	show(987, u0987)
	show(989, u0989)
	show(990, u0990)
	show(993, u0993)
	show(994, u0994)
	show(997, u0997)
	show(999, u0999)
	show(1001, u1001)
	show(1002, u1002)
	show(1003, u1003)
	show(1004, u1004)
	show(1006, u1006)
	show(1007, u1007)
	show(1008, u1008)
	show(1009, u1009)
	show(1010, u1010)
	show(1012, u1012)
	show(1013, u1013)
	show(1014, u1014)
	show(1015, u1015)
	show(1016, u1016)
	show(1018, u1018)
	show(1020, u1020)
	show(1021, u1021)
	show(1022, u1022)
	show(1023, u1023)
	show(1024, u1024)
	show(1025, u1025)
	show(1026, u1026)
	show(1028, u1028)
	show(1029, u1029)
	show(1030, u1030)
	show(1031, u1031)
	show(1032, u1032)
	show(1034, u1034)
	show(1035, u1035)
	show(1036, u1036)
	show(1037, u1037)
	show(1038, u1038)
	show(1039, u1039)
	show(1042, u1042)
	show(1043, u1043)
	show(1044, u1044)
	show(1045, u1045)
	show(1048, u1048)
	show(1050, u1050)
	show(1051, u1051)
	show(1053, u1053)
	show(1055, u1055)
	show(1058, u1058)
	show(1059, u1059)
	show(1060, u1060)
	show(1061, u1061)
	show(1062, u1062)
	show(1063, u1063)
	show(1064, u1064)
	show(1065, u1065)
	show(1066, u1066)
	show(1067, u1067)
	show(1068, u1068)
	show(1069, u1069)
	show(1070, u1070)
	show(1071, u1071)
	show(1073, u1073)
	show(1074, u1074)
	show(1075, u1075)
	show(1076, u1076)
	show(1078, u1078)
	show(1080, u1080)
	show(1082, u1082)
	show(1083, u1083)
	show(1084, u1084)
	show(1085, u1085)
	show(1086, u1086)
	show(1087, u1087)
	show(1088, u1088)
	show(1089, u1089)
	show(1090, u1090)
	show(1091, u1091)
	show(1092, u1092)
	show(1093, u1093)
	show(1094, u1094)
	show(1095, u1095)
	show(1096, u1096)
	show(1098, u1098)
	show(1099, u1099)
	show(1100, u1100)
	show(1104, u1104)
	show(1106, u1106)
	show(1107, u1107)
	show(1108, u1108)
	show(1109, u1109)
	show(1110, u1110)
	show(1112, u1112)
	show(1113, u1113)
	show(1115, u1115)
	show(1116, u1116)
	show(1119, u1119)
	show(1120, u1120)
	show(1121, u1121)
	show(1122, u1122)
	show(1123, u1123)
	show(1125, u1125)
	show(1127, u1127)
	show(1129, u1129)
	show(1130, u1130)
	show(1131, u1131)
	show(1133, u1133)
	show(1135, u1135)
	show(1136, u1136)
	show(1138, u1138)
	show(1139, u1139)
	show(1140, u1140)
	show(1141, u1141)
	show(1142, u1142)
	show(1143, u1143)
	show(1144, u1144)
	show(1145, u1145)
	show(1146, u1146)
	show(1148, u1148)
	show(1149, u1149)
	show(1150, u1150)
	show(1151, u1151)
	show(1152, u1152)
	show(1154, u1154)
	show(1158, u1158)
	show(1159, u1159)
	show(1160, u1160)
	show(1161, u1161)
	show(1162, u1162)
	show(1163, u1163)
	show(1164, u1164)
	show(1165, u1165)
	show(1166, u1166)
	show(1167, u1167)
	show(1170, u1170)
	show(1172, u1172)
	show(1173, u1173)
	show(1175, u1175)
	show(1176, u1176)
	show(1178, u1178)
	show(1180, u1180)
	show(1181, u1181)
	show(1182, u1182)
	show(1183, u1183)
	show(1184, u1184)
	show(1185, u1185)
	show(1188, u1188)
	show(1190, u1190)
	show(1191, u1191)
	show(1192, u1192)
	show(1193, u1193)
	show(1195, u1195)
	show(1196, u1196)
	show(1197, u1197)
	show(1198, u1198)
	show(1201, u1201)
	show(1202, u1202)
	show(1204, u1204)
	show(1205, u1205)
	show(1206, u1206)
	show(1207, u1207)
	show(1208, u1208)
	show(1209, u1209)
	show(1212, u1212)
	show(1213, u1213)
	show(1214, u1214)
	show(1215, u1215)
	show(1216, u1216)
	show(1217, u1217)
	show(1218, u1218)
	show(1219, u1219)
	show(1222, u1222)
	show(1223, u1223)
	show(1225, u1225)
	show(1228, u1228)
	show(1229, u1229)
	show(1230, u1230)
	show(1231, u1231)
	show(1232, u1232)
	show(1233, u1233)
	show(1234, u1234)
	show(1235, u1235)
	show(1236, u1236)
	show(1240, u1240)
	show(1241, u1241)
	show(1242, u1242)
	show(1243, u1243)
	show(1244, u1244)
	show(1245, u1245)
	show(1246, u1246)
	show(1247, u1247)
	show(1248, u1248)
	show(1249, u1249)
	show(1250, u1250)
	show(1251, u1251)
	show(1255, u1255)
	show(1256, u1256)
	show(1257, u1257)
	show(1259, u1259)
	show(1260, u1260)
	show(1261, u1261)
	show(1263, u1263)
	show(1264, u1264)
	show(1265, u1265)
	show(1266, u1266)
	show(1267, u1267)
	show(1271, u1271)
	show(1273, u1273)
	show(1277, u1277)
	show(1278, u1278)
	show(1279, u1279)
	show(1282, u1282)
	show(1283, u1283)
	show(1284, u1284)
	show(1285, u1285)
	show(1286, u1286)
	show(1287, u1287)
	show(1289, u1289)
	show(1290, u1290)
	show(1291, u1291)
	show(1292, u1292)
	show(1293, u1293)
	show(1296, u1296)
	show(1298, u1298)
	show(1299, u1299)
	show(1300, u1300)
	show(1301, u1301)
	show(1302, u1302)
	show(1303, u1303)
	show(1304, u1304)
	show(1308, u1308)
	show(1309, u1309)
	show(1311, u1311)
	show(1312, u1312)
	show(1313, u1313)
	show(1314, u1314)
	show(1315, u1315)
	show(1316, u1316)
	show(1317, u1317)
	show(1318, u1318)
	show(1319, u1319)
	show(1320, u1320)
	show(1321, u1321)
	show(1323, u1323)
	show(1325, u1325)
	show(1327, u1327)
	show(1328, u1328)
	show(1329, u1329)
	show(1330, u1330)
	show(1331, u1331)
	show(1332, u1332)
	show(1335, u1335)
	show(1336, u1336)
	show(1338, u1338)
	show(1340, u1340)
	show(1343, u1343)
	show(1344, u1344)
	show(1348, u1348)
	show(1349, u1349)
	show(1351, u1351)
	show(1352, u1352)
	show(1353, u1353)
	show(1354, u1354)
	show(1355, u1355)
	show(1356, u1356)
	show(1358, u1358)
	show(1359, u1359)
	show(1360, u1360)
	show(1361, u1361)
	show(1363, u1363)
	show(1366, u1366)
	show(1369, u1369)
	show(1370, u1370)
	show(1372, u1372)
	show(1374, u1374)
	show(1375, u1375)
	show(1376, u1376)
	show(1378, u1378)
	show(1379, u1379)
	show(1380, u1380)
	show(1381, u1381)
	show(1383, u1383)
	show(1384, u1384)
	show(1385, u1385)
	show(1386, u1386)
	show(1387, u1387)
	show(1388, u1388)
	show(1389, u1389)
	show(1391, u1391)
	show(1393, u1393)
	show(1394, u1394)
	show(1395, u1395)
	show(1397, u1397)
	show(1398, u1398)
	show(1399, u1399)
	show(1401, u1401)
	show(1402, u1402)
	show(1403, u1403)
	show(1406, u1406)
	show(1407, u1407)
	show(1408, u1408)
	show(1409, u1409)
	show(1410, u1410)
	show(1411, u1411)
	show(1412, u1412)
	show(1414, u1414)
	show(1415, u1415)
	show(1416, u1416)
	show(1417, u1417)
	show(1419, u1419)
	show(1423, u1423)
	show(1424, u1424)
	show(1425, u1425)
	show(1427, u1427)
	show(1429, u1429)
	show(1430, u1430)
	show(1431, u1431)
	show(1432, u1432)
	show(1433, u1433)
	show(1435, u1435)
	show(1436, u1436)
	show(1437, u1437)
	show(1438, u1438)
	show(1439, u1439)
	show(1442, u1442)
	show(1443, u1443)
	show(1444, u1444)
	show(1445, u1445)
	show(1448, u1448)
	show(1449, u1449)
	show(1450, u1450)
	show(1451, u1451)
	show(1454, u1454)
	show(1455, u1455)
	show(1456, u1456)
	show(1458, u1458)
	show(1460, u1460)
	show(1461, u1461)
	show(1463, u1463)
	show(1464, u1464)
	show(1465, u1465)
	show(1466, u1466)
	show(1467, u1467)
	show(1469, u1469)
	show(1471, u1471)
	show(1473, u1473)
	show(1474, u1474)
	show(1475, u1475)
	show(1476, u1476)
	show(1477, u1477)
	show(1478, u1478)
	show(1479, u1479)
	show(1480, u1480)
	show(1481, u1481)
	show(1482, u1482)
	show(1483, u1483)
	show(1485, u1485)
	show(1486, u1486)
	show(1487, u1487)
	show(1488, u1488)
	show(1490, u1490)
	show(1491, u1491)
	show(1492, u1492)
	show(1493, u1493)
	show(1494, u1494)
	show(1496, u1496)
	show(1497, u1497)
	show(1498, u1498)
	show(1499, u1499)
	show(1500, u1500)
	show(1501, u1501)
	show(1503, u1503)
	show(1504, u1504)
	show(1505, u1505)
	show(1507, u1507)
	show(1508, u1508)
	show(1511, u1511)
	show(1512, u1512)
	show(1515, u1515)
	show(1516, u1516)
	show(1518, u1518)
	show(1519, u1519)
	show(1520, u1520)
	show(1521, u1521)
	show(1522, u1522)
	show(1523, u1523)
	show(1524, u1524)
	show(1525, u1525)
	show(1527, u1527)
	show(1528, u1528)
	show(1529, u1529)
	show(1530, u1530)
	show(1531, u1531)
	show(1532, u1532)
	show(1533, u1533)
	show(1534, u1534)
	show(1535, u1535)
	show(1536, u1536)
	show(1537, u1537)
	show(1539, u1539)
	show(1540, u1540)
	show(1541, u1541)
	show(1542, u1542)
	show(1543, u1543)
	show(1544, u1544)
	show(1545, u1545)
	show(1546, u1546)
	show(1547, u1547)
	show(1550, u1550)
	show(1552, u1552)
	show(1553, u1553)
	show(1554, u1554)
	show(1555, u1555)
	show(1557, u1557)
	show(1558, u1558)
	show(1559, u1559)
	show(1562, u1562)
	show(1563, u1563)
	show(1564, u1564)
	show(1565, u1565)
	show(1567, u1567)
	show(1569, u1569)
	show(1570, u1570)
	show(1571, u1571)
	show(1572, u1572)
	show(1573, u1573)
	show(1576, u1576)
	show(1578, u1578)
	show(1579, u1579)
	show(1580, u1580)
	show(1581, u1581)
	show(1582, u1582)
	show(1583, u1583)
	show(1585, u1585)
	show(1586, u1586)
	show(1587, u1587)
	show(1588, u1588)
	show(1589, u1589)
	show(1590, u1590)
	show(1591, u1591)
	show(1594, u1594)
	show(1595, u1595)
	show(1597, u1597)
	show(1598, u1598)
	show(1599, u1599)
	show(1601, u1601)
	show(1603, u1603)
	show(1604, u1604)
	show(1605, u1605)
	show(1607, u1607)
	show(1608, u1608)
	show(1610, u1610)
	show(1613, u1613)
	show(1614, u1614)
	show(1616, u1616)
	show(1617, u1617)
	show(1618, u1618)
	show(1619, u1619)
	show(1620, u1620)
	show(1622, u1622)
	show(1624, u1624)
	show(1626, u1626)
	show(1627, u1627)
	show(1628, u1628)
	show(1629, u1629)
	show(1630, u1630)
	show(1632, u1632)
	show(1633, u1633)
	show(1634, u1634)
	show(1635, u1635)
	show(1636, u1636)
	show(1637, u1637)
	show(1639, u1639)
	show(1640, u1640)
	show(1641, u1641)
	show(1642, u1642)
	show(1643, u1643)
	show(1648, u1648)
	show(1649, u1649)
	show(1650, u1650)
	show(1651, u1651)
	show(1652, u1652)
	show(1654, u1654)
	show(1655, u1655)
	show(1657, u1657)
	show(1658, u1658)
	show(1659, u1659)
	show(1660, u1660)
	show(1662, u1662)
	show(1663, u1663)
	show(1664, u1664)
	show(1665, u1665)
	show(1666, u1666)
	show(1667, u1667)
	show(1669, u1669)
	show(1670, u1670)
	show(1671, u1671)
	show(1672, u1672)
	show(1674, u1674)
	show(1675, u1675)
	show(1676, u1676)
	show(1677, u1677)
	show(1678, u1678)
	show(1680, u1680)
	show(1681, u1681)
	show(1684, u1684)
	show(1686, u1686)
	show(1689, u1689)
	show(1691, u1691)
	show(1694, u1694)
	show(1695, u1695)
	show(1696, u1696)
	show(1698, u1698)
	show(1699, u1699)
	show(1701, u1701)
	show(1702, u1702)
	show(1703, u1703)
	show(1704, u1704)
	show(1705, u1705)
	show(1706, u1706)
	show(1707, u1707)
	show(1708, u1708)
	show(1709, u1709)
	show(1710, u1710)
	show(1711, u1711)
	show(1713, u1713)
	show(1714, u1714)
	show(1715, u1715)
	show(1716, u1716)
	show(1717, u1717)
	show(1719, u1719)
	show(1720, u1720)
	show(1721, u1721)
	show(1722, u1722)
	show(1723, u1723)
	show(1724, u1724)
	show(1725, u1725)
	show(1727, u1727)
	show(1728, u1728)
	show(1730, u1730)
	show(1731, u1731)
	show(1732, u1732)
	show(1733, u1733)
	show(1737, u1737)
	show(1739, u1739)
	show(1740, u1740)
	show(1741, u1741)
	show(1742, u1742)
	show(1743, u1743)
	show(1744, u1744)
	show(1746, u1746)
	show(1747, u1747)
	show(1748, u1748)
	show(1749, u1749)
	show(1750, u1750)
	show(1751, u1751)
	show(1752, u1752)
	show(1754, u1754)
	show(1756, u1756)
	show(1758, u1758)
	show(1759, u1759)
	show(1760, u1760)
	show(1761, u1761)
	show(1762, u1762)
	show(1764, u1764)
	show(1765, u1765)
	show(1766, u1766)
	show(1767, u1767)
	show(1768, u1768)
	show(1770, u1770)
	show(1772, u1772)
	show(1775, u1775)
	show(1776, u1776)
	show(1777, u1777)
	show(1778, u1778)
	show(1779, u1779)
	show(1781, u1781)
	show(1782, u1782)
	show(1783, u1783)
	show(1784, u1784)
	show(1785, u1785)
	show(1786, u1786)
	show(1787, u1787)
	show(1788, u1788)
	show(1789, u1789)
	show(1791, u1791)
	show(1793, u1793)
	show(1795, u1795)
	show(1796, u1796)
	show(1797, u1797)
	show(1800, u1800)
	show(1803, u1803)
	show(1806, u1806)
	show(1808, u1808)
	show(1809, u1809)
	show(1811, u1811)
	show(1812, u1812)
	show(1813, u1813)
	show(1814, u1814)
	show(1815, u1815)
	show(1816, u1816)
	show(1817, u1817)
	show(1818, u1818)
	show(1820, u1820)
	show(1821, u1821)
	show(1822, u1822)
	show(1823, u1823)
	show(1824, u1824)
	show(1825, u1825)
	show(1826, u1826)
	show(1827, u1827)
	show(1828, u1828)
	show(1829, u1829)
	show(1831, u1831)
	show(1832, u1832)
	show(1834, u1834)
	show(1835, u1835)
	show(1838, u1838)
	show(1839, u1839)
	show(1840, u1840)
	show(1841, u1841)
	show(1843, u1843)
	show(1844, u1844)
	show(1845, u1845)
	show(1846, u1846)
	show(1847, u1847)
	show(1848, u1848)
	show(1849, u1849)
	show(1850, u1850)
	show(1851, u1851)
	show(1852, u1852)
	show(1853, u1853)
	show(1855, u1855)
	show(1857, u1857)
	show(1858, u1858)
	show(1859, u1859)
	show(1860, u1860)
	show(1861, u1861)
	show(1862, u1862)
	show(1863, u1863)
	show(1865, u1865)
	show(1866, u1866)
	show(1867, u1867)
	show(1868, u1868)
	show(1869, u1869)
	show(1870, u1870)
	show(1871, u1871)
	show(1872, u1872)
	show(1873, u1873)
	show(1875, u1875)
	show(1876, u1876)
	show(1877, u1877)
	show(1878, u1878)
	show(1879, u1879)
	show(1881, u1881)
	show(1882, u1882)
	show(1884, u1884)
	show(1885, u1885)
	show(1886, u1886)
	show(1887, u1887)
	show(1888, u1888)
	show(1890, u1890)
	show(1891, u1891)
	show(1893, u1893)
	show(1894, u1894)
	show(1896, u1896)
	show(1899, u1899)
	show(1902, u1902)
	show(1903, u1903)
	show(1904, u1904)
	show(1905, u1905)
	show(1906, u1906)
	show(1907, u1907)
	show(1908, u1908)
	show(1909, u1909)
	show(1910, u1910)
	show(1912, u1912)
	show(1914, u1914)
	show(1915, u1915)
	show(1917, u1917)
	show(1919, u1919)
	show(1921, u1921)
	show(1923, u1923)
	show(1924, u1924)
	show(1925, u1925)
	show(1926, u1926)
	show(1929, u1929)
	show(1931, u1931)
	show(1932, u1932)
	show(1933, u1933)
	show(1934, u1934)
	show(1935, u1935)
	show(1936, u1936)
	show(1939, u1939)
	show(1941, u1941)
	show(1944, u1944)
	show(1945, u1945)
	show(1949, u1949)
	show(1950, u1950)
	show(1951, u1951)
	show(1952, u1952)
	show(1953, u1953)
	show(1954, u1954)
	show(1955, u1955)
	show(1957, u1957)
	show(1958, u1958)
	show(1961, u1961)
	show(1962, u1962)
	show(1963, u1963)
	show(1964, u1964)
	show(1965, u1965)
	show(1966, u1966)
	show(1967, u1967)
	show(1969, u1969)
	show(1970, u1970)
	show(1972, u1972)
	show(1974, u1974)
	show(1975, u1975)
	show(1976, u1976)
	show(1977, u1977)
	show(1978, u1978)
	show(1979, u1979)
	show(1981, u1981)
	show(1982, u1982)
	show(1986, u1986)
	show(1991, u1991)
	show(1992, u1992)
	show(1996, u1996)
	show(1997, u1997)
	show(1998, u1998)
	show(2000, u2000)
	show(2002, u2002)
	show(2004, u2004)
	show(2005, u2005)
	show(2006, u2006)
	show(2007, u2007)
	show(2008, u2008)
	show(2009, u2009)
	show(2012, u2012)
	show(2013, u2013)
	show(2014, u2014)
	show(2015, u2015)
	show(2016, u2016)
	show(2017, u2017)
	show(2018, u2018)
	show(2019, u2019)
	show(2020, u2020)
	show(2021, u2021)
	show(2023, u2023)
	show(2024, u2024)
	show(2025, u2025)
	show(2026, u2026)
	show(2027, u2027)
	show(2028, u2028)
	show(2029, u2029)
	show(2030, u2030)
	show(2031, u2031)
	show(2032, u2032)
	show(2034, u2034)
	show(2036, u2036)
	show(2037, u2037)
	show(2039, u2039)
	show(2043, u2043)
	show(2044, u2044)
	show(2045, u2045)
	show(2046, u2046)
	show(2047, u2047)
	show(2048, u2048)
	show(2049, u2049)
	show(2050, u2050)
	show(2051, u2051)
	show(2052, u2052)
	show(2053, u2053)
	show(2054, u2054)
	show(2056, u2056)
	show(2057, u2057)
	show(2059, u2059)
	show(2060, u2060)
	show(2061, u2061)
	show(2062, u2062)
	show(2066, u2066)
	show(2067, u2067)
	show(2068, u2068)
	show(2069, u2069)
	show(2070, u2070)
	show(2071, u2071)
	show(2072, u2072)
	show(2073, u2073)
	show(2074, u2074)
	show(2075, u2075)
	show(2076, u2076)
	show(2077, u2077)
	show(2079, u2079)
	show(2080, u2080)
	show(2083, u2083)
	show(2084, u2084)
	show(2086, u2086)
	show(2088, u2088)
	show(2089, u2089)
	show(2090, u2090)
	show(2092, u2092)
	show(2094, u2094)
	show(2095, u2095)
	show(2096, u2096)
	show(2097, u2097)
	show(2098, u2098)
	show(2099, u2099)
	show(2101, u2101)
	show(2103, u2103)
	show(2104, u2104)
	show(2105, u2105)
	show(2106, u2106)
	show(2107, u2107)
	show(2108, u2108)
	show(2109, u2109)
	show(2110, u2110)
	show(2111, u2111)
	show(2113, u2113)
	show(2115, u2115)
	show(2117, u2117)
	show(2119, u2119)
	show(2120, u2120)
	show(2121, u2121)
	show(2123, u2123)
	show(2124, u2124)
	show(2125, u2125)
	show(2126, u2126)
	show(2127, u2127)
	show(2130, u2130)
	show(2131, u2131)
	show(2133, u2133)
	show(2134, u2134)
	show(2135, u2135)
	show(2136, u2136)
	show(2137, u2137)
	show(2139, u2139)
	show(2140, u2140)
	show(2141, u2141)
	show(2143, u2143)
	show(2148, u2148)
	show(2150, u2150)
	show(2151, u2151)
	show(2152, u2152)
	show(2153, u2153)
	show(2154, u2154)
	show(2155, u2155)
	show(2156, u2156)
	show(2157, u2157)
	show(2158, u2158)
	show(2159, u2159)
	show(2160, u2160)
	show(2161, u2161)
	show(2162, u2162)
	show(2163, u2163)
	show(2164, u2164)
	show(2165, u2165)
	show(2167, u2167)
	show(2168, u2168)
	show(2169, u2169)
	show(2171, u2171)
	show(2172, u2172)
	show(2173, u2173)
	show(2175, u2175)
	show(2176, u2176)
	show(2177, u2177)
	show(2178, u2178)
	show(2179, u2179)
	show(2180, u2180)
	show(2181, u2181)
	show(2183, u2183)
	show(2184, u2184)
	show(2188, u2188)
	show(2189, u2189)
	show(2190, u2190)
	show(2192, u2192)
	show(2193, u2193)
	show(2194, u2194)
	show(2195, u2195)
	show(2196, u2196)
	show(2197, u2197)
	show(2199, u2199)
	show(2200, u2200)
}
