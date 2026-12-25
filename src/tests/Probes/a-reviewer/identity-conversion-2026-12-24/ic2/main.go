// Conversions that change nothing over unsigned and narrow types: the unary forms.
package main

import "fmt"

type U8 uint8
type U16 uint16
type U32 uint32
type U64 uint64
type UI uint
type UP uintptr
type I8 int8
type I16 int16
type I32 int32
type F32 float32
type C complex128

func (u U8) Twice() U8   { return u * 2 }
func (u U32) Twice() U32 { return u * 2 }
func (u U64) Twice() U64 { return u * 2 }
func (i I8) Twice() I8   { return i * 2 }

func main() {
	a8, b8 := U8(200), U8(100)
	a16, a32, a64, ai, ap := U16(60000), U32(4000000000), U64(1<<63), UI(7), UP(9)
	i8, i16, i32 := I8(-100), I16(-30000), I32(-2000000000)
	f, g := F32(1.5), F32(4)
	c, e := C(1+2i), C(3-1i)
	fmt.Println(1, U8(-a8)*2, U8(^a8)*2, U8(-a8).Twice(), U8(^a8).Twice(), U8(a8+b8).Twice(), 3-U8(-a8), U8(-a8)/3, U8(-a8)>>1, U8(-a8) > 50)
	fmt.Println(2, U16(-a16)*2, U16(^a16)+1, U16(a16+a16)/3, U16(a16*2)>>1, 5-U16(a16-1))
	fmt.Println(3, U32(-a32)*2, U32(^a32)*3, U32(-a32).Twice(), U32(a32+a32).Twice(), U32(a32+a32)/3, 7-U32(a32-1))
	fmt.Println(4, U64(-a64)*2, U64(^a64)*3, U64(-a64).Twice(), U64(a64+a64-1).Twice(), U64(a64-1)/3, U64(a64|1)%10)
	fmt.Println(5, UI(-ai)*2, UI(^ai)*3, UI(ai+ai)/3, UP(-ap)*2, UP(^ap)+1, UP(ap+ap)*3, 100-UP(ap-1))
	fmt.Println(6, I8(-i8)*2, I8(^i8)*2, I8(-i8).Twice(), I8(i8+i8).Twice(), I8(i8-100)/3, -I8(i8+i8), I8(i8*2)>>1)
	fmt.Println(7, I16(-i16)*2, I16(i16+i16)/3, I16(i16-10000)>>2, I32(-i32)*2, I32(i32+i32)/3, I32(i32*2)>>1, -I32(i32-i32-5)*2)
	fmt.Println(8, F32(-f)*g, F32(f+g)*g, g/F32(f*g), g-F32(f-g), F32(f/g)/g, -F32(f-g)*g)
	fmt.Println(9, C(-c)*e, C(c+e)*e, e/C(c*e), e-C(c-e), C(c-e)/e, -C(c+e)*e, real(C(c+e)*e))
	n := 3
	fmt.Println(10, U8(a8<<n)*2, U8(a8>>n)+U8(b8<<n), U32(a32<<n)/3, U64(a64>>n)*2, I8(i8<<n)*2, I8(i8>>n)-1, 1<<U8(a8-198)*2)
}
