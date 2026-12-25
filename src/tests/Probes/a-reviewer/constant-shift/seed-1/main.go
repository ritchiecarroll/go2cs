package main

import "fmt"

const (
	b0  = 0
	b1  = 1
	b3  = 3
	b7  = 7
	b8  = 8
	b15 = 15
	b16 = 16
	b30 = 30
	b31 = 31
	b32 = 32
	b33 = 33
	b40 = 40
	b62 = 62
	b63 = 63
)

type (
	U32 uint32
	I16 int16
	UP  uintptr
	U64 uint64
	I64 int64
	B8  uint8
	F64 float64
)

var sv = 5

func f_uint8(v uint8) uint8       { return v }
func f_uint16(v uint16) uint16    { return v }
func f_uint32(v uint32) uint32    { return v }
func f_uint64(v uint64) uint64    { return v }
func f_int8(v int8) int8          { return v }
func f_int16(v int16) int16       { return v }
func f_int32(v int32) int32       { return v }
func f_int64(v int64) int64       { return v }
func f_int(v int) int             { return v }
func f_uint(v uint) uint          { return v }
func f_uintptr(v uintptr) uintptr { return v }
func f_U32(v U32) U32             { return v }
func f_I16(v I16) I16             { return v }
func f_UP(v UP) UP                { return v }
func f_U64(v U64) U64             { return v }
func f_I64(v I64) I64             { return v }
func f_B8(v B8) B8                { return v }

func show(id int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d panic %v\n", id, r)
		}
	}()
	fmt.Printf("%04d %s\n", id, f())
}

func u0002() string {
	s := []uint8{5 % (1 << b7), 1}
	return fmt.Sprint(s)
}

func u0005() string {
	return fmt.Sprint(B8(2*(1<<b3) - 1))
}

func u0006() string {
	return fmt.Sprint(uint64((1<<b1 + 1<<b1) >> b1))
}

func u0008() string {
	x := U32(sv)
	return fmt.Sprint(x < (1<<b30)/3, x == (1<<b30)/3, x >= (1<<b30)/3)
}

func u0012() string {
	x := I16(sv)
	return fmt.Sprint(x ^ (1<<b3 - 1<<(b3-1)))
}

func u0014() string {
	var a [4]int32
	a[1<<b1] = 1<<b30 + 1
	return fmt.Sprint(a)
}

func u0015() string {
	x := U64(sv)
	return fmt.Sprint(x * (1<<b0 + 1))
}

func u0017() string {
	var v float32 = 1<<b1 - 1
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b1-1))
}

func u0019() string {
	var v float64 = (1<<b16 - 1) >> b3
	x := float64(sv)
	return fmt.Sprint(v, x*((1<<b16-1)>>b3))
}

func u0021() string {
	var v int = (2 + 1<<b7) * 2
	return fmt.Sprint(v)
}

func u0022() string {
	x := uintptr(sv)
	return fmt.Sprint(((1<<b0 + 1<<b1) >> b1) | x)
}

func u0023() string {
	return fmt.Sprint(f_int64(1 << b31))
}

func u0024() string {
	x := int64(sv)
	return fmt.Sprint(x * 1 << b30 >> 1)
}

func u0028() string {
	x := UP(sv)
	return fmt.Sprint((1 << b33 * 3) & x)
}

func u0029() string {
	x := UP(sv)
	return fmt.Sprint(x < 2*(1<<b16)-1, x == 2*(1<<b16)-1, x >= 2*(1<<b16)-1)
}

func u0030() string {
	n := uint(sv & 3)
	var v uintptr = (5 % (1 << b40)) >> n
	return fmt.Sprint(v)
}

func u0032() string {
	x := I64(sv)
	return fmt.Sprint((1<<b3 + 1) & x)
}

func u0033() string {
	const c = 1 << b0 >> 1
	var v U64 = c
	return fmt.Sprint(v)
}

func u0034() string {
	x := uintptr(sv)
	return fmt.Sprint(x < (1<<b30+1<<b1)>>b1, x == (1<<b30+1<<b1)>>b1, x >= (1<<b30+1<<b1)>>b1)
}

func u0035() string {
	var v float64 = 2*(1<<b0) - 1
	x := float64(sv)
	return fmt.Sprint(v, x*(2*(1<<b0)-1))
}

func u0036() string {
	s := []int64{1<<b15 ^ 0x55, 1}
	return fmt.Sprint(s)
}

func u0037() string {
	f := func() UP { return 1 << b8 * 3 }
	return fmt.Sprint(f())
}

func u0038() string {
	return fmt.Sprint(uint8(3<<b0 | 1))
}

func u0039() string {
	n := uint(sv & 3)
	var v int64 = (-(1 << b3)) << n
	return fmt.Sprint(v)
}

func u0040() string {
	x := int16(sv)
	return fmt.Sprint(x + (-1 << b3))
}

func u0041() string {
	x := int64(sv)
	return fmt.Sprint(x < 2*(1<<b0)-1, x == 2*(1<<b0)-1, x >= 2*(1<<b0)-1)
}

func u0042() string {
	x := UP(sv)
	return fmt.Sprint(((1<<b62 + 1<<b1) >> b1) & x)
}

func u0043() string {
	x := I64(sv)
	if x != (1<<b8-1)&^3 {
		return "ne"
	}
	return "eq"
}

func u0044() string {
	var v float32 = (1 << b16) - 1
	x := float32(sv)
	return fmt.Sprint(v, x*((1<<b16)-1))
}

func u0046() string {
	x := I64(sv)
	switch x {
	case 5 % (1 << b33):
		return "hit"
	}
	return "miss"
}

func u0047() string {
	n := uint(sv & 3)
	var v int64 = (-(1 << b31)) << n
	return fmt.Sprint(v)
}

func u0048() string {
	x := int8(sv)
	return fmt.Sprint(x ^ (1 << b0 * 3))
}

func u0049() string {
	return fmt.Sprint(uint16((2 + 1<<b3) * 2))
}

func u0050() string {
	x := uintptr(sv)
	return fmt.Sprint((1<<b62 | 1<<b3) | x)
}

func u0052() string {
	x := I64(sv)
	if x != 1<<b31|1<<b3 {
		return "ne"
	}
	return "eq"
}

func u0057() string {
	return fmt.Sprint(UP(1 << b15 << b1))
}

func u0058() string {
	x := uintptr(sv)
	return fmt.Sprint(x + (1 << b1 * 3))
}

func u0060() string {
	x := I16(sv)
	return fmt.Sprint(x | (1 << b8))
}

func u0062() string {
	x := uint64(sv)
	return fmt.Sprint(x - (1 << b62) - 1)
}

func u0063() string {
	x := I16(sv)
	switch x {
	case (1 << b3) - 1:
		return "hit"
	}
	return "miss"
}

func u0064() string {
	n := uint(sv & 3)
	var v uintptr = (1 << b33 * 3) << n
	return fmt.Sprint(v)
}

func u0065() string {
	x := uint8(sv)
	return fmt.Sprint(x%((1<<b3-1)&^3), x/((1<<b3-1)&^3))
}

func u0066() string {
	x := int16(sv)
	return fmt.Sprint(x | (1<<b0-1)>>b3)
}

func u0067() string {
	n := uint(sv & 3)
	var v uint = ((1 << b0) / 3) >> n
	return fmt.Sprint(v)
}

func u0068() string {
	var v int32 = -1 << b7
	return fmt.Sprint(v)
}

func u0069() string {
	var a [4]UP
	a[1<<b1] = 1<<b1 | 1<<b3
	return fmt.Sprint(a)
}

func u0070() string {
	x := uint(sv)
	return fmt.Sprint(x &^ 5 % (1 << b1))
}

func u0071() string {
	x := int8(sv)
	return fmt.Sprint((-(1 << b1)) ^ x)
}

func u0072() string {
	x := uint16(sv)
	return fmt.Sprint(x ^ (2+1<<b0)*2)
}

func u0073() string {
	s := []U32{1 << b15 << b1, 1}
	return fmt.Sprint(s)
}

func u0074() string {
	n := uint(sv & 3)
	var v I64 = (1<<b32 - 1<<(b32-1)) << n
	return fmt.Sprint(v)
}

func u0075() string {
	x := U32(sv)
	return fmt.Sprint(x+(2+1<<b16)*2-1, (x|(2+1<<b16)*2)&((2+1<<b16)*2))
}

func u0076() string {
	f := func() uint { return 1 << b7 >> 1 }
	return fmt.Sprint(f())
}

func u0078() string {
	const c = 1<<b16 ^ 0x55
	var v U32 = c
	return fmt.Sprint(v)
}

func u0083() string {
	n := uint(sv & 3)
	var v int = (1 << b31 << b1) >> n
	return fmt.Sprint(v)
}

func u0084() string {
	x := int(sv)
	return fmt.Sprint(x%((1<<b30-1)>>b3), x/((1<<b30-1)>>b3))
}

func u0085() string {
	x := I64(sv)
	return fmt.Sprint(x & (2 + 1<<b1) * 2)
}

func u0086() string {
	x := I64(sv)
	return fmt.Sprint(x%(1<<b32>>1), x/(1<<b32>>1))
}

func u0087() string {
	s := []UP{5 % (1 << b1), 1}
	return fmt.Sprint(s)
}

func u0088() string {
	x := uintptr(sv)
	return fmt.Sprint(x+(1<<b0)-1-1, (x|(1<<b0)-1)&((1<<b0)-1))
}

func u0090() string {
	x := int(sv)
	switch x {
	case 1 << (b7 - 1):
		return "hit"
	}
	return "miss"
}

func u0091() string {
	x := U32(sv)
	return fmt.Sprint(x+2*(1<<b7)-1-1, (x|2*(1<<b7)-1)&(2*(1<<b7)-1))
}

func u0092() string {
	n := uint(sv & 3)
	var v I64 = (1 << b16 << b1) << n
	return fmt.Sprint(v)
}

func u0094() string {
	m := map[int64]int{1 << b16 >> 1: 1}
	return fmt.Sprint(m)
}

func u0096() string {
	const c uint16 = 1<<b1 ^ 0x55
	return fmt.Sprint(c)
}

func u0100() string {
	var v int16 = 1<<b1 + 1
	return fmt.Sprint(v)
}

func u0101() string {
	var v F64 = 1<<b30 | 1<<b3
	x := F64(sv)
	return fmt.Sprint(v, x*(1<<b30|1<<b3))
}

func u0103() string {
	x := uint16(sv)
	return fmt.Sprint(x - ((1<<b3 + 1<<b1) >> b1))
}

func u0104() string {
	n := uint(sv & 3)
	var v U64 = (3<<b0 | 1) << n
	return fmt.Sprint(v)
}

func u0105() string {
	return fmt.Sprint(f_U64(3<<b30 | 1))
}

func u0106() string {
	var v float32 = (1 << b33) - 1
	x := float32(sv)
	return fmt.Sprint(v, x*((1<<b33)-1))
}

func u0107() string {
	v := struct{ a uint }{a: (1<<b33 + 1<<b1) >> b1}
	return fmt.Sprint(v.a)
}

func u0108() string {
	n := uint(sv & 3)
	var v int32 = (2*(1<<b30) - 1) >> n
	return fmt.Sprint(v)
}

func u0110() string {
	x := uint32(sv)
	switch x {
	case 0xFF << b8:
		return "hit"
	}
	return "miss"
}

func u0113() string {
	x := uint8(sv)
	if x != 1<<b1<<b1 {
		return "ne"
	}
	return "eq"
}

func u0114() string {
	x := B8(sv)
	return fmt.Sprint(x * 1 << b0 >> 1)
}

func u0116() string {
	f := func() uint { return (1 << b32) - 1 }
	return fmt.Sprint(f())
}

func u0118() string {
	x := int(sv)
	return fmt.Sprint(x+1<<b16>>1-1, (x|1<<b16>>1)&(1<<b16>>1))
}

func u0119() string {
	x := uint64(sv)
	x *= 1 << b31 << b1
	return fmt.Sprint(x)
}

func u0120() string {
	return fmt.Sprint(f_U32(1<<b30 - 1))
}

func u0121() string {
	x := uintptr(sv)
	switch x {
	case 1 << b3 << b1:
		return "hit"
	}
	return "miss"
}

func u0122() string {
	var a [4]uint
	a[1<<b1] = 1<<b3 - 1<<b1
	return fmt.Sprint(a)
}

func u0123() string {
	const c int8 = (2 + 1<<b0) * 2
	return fmt.Sprint(c)
}

func u0124() string {
	v := struct{ a uint64 }{a: 1<<b31 - 1}
	return fmt.Sprint(v.a)
}

func u0125() string {
	x := uint(sv)
	return fmt.Sprint(x+1<<b1-1<<b1-1, (x|1<<b1-1<<b1)&(1<<b1-1<<b1))
}

func u0126() string {
	x := uint(sv)
	return fmt.Sprint((1 << b31 >> 1) | x)
}

func u0127() string {
	m := map[UP]int{(1<<b3 + 1<<b1) >> b1: 1}
	return fmt.Sprint(m)
}

func u0130() string {
	n := uint(sv & 3)
	var v int16 = (1<<b1 + 1) >> n
	return fmt.Sprint(v)
}

func u0131() string {
	return fmt.Sprint(f_I64(1<<b33 | 1<<b3))
}

func u0133() string {
	v := struct{ a int16 }{a: (1<<b15 - 1) &^ 3}
	return fmt.Sprint(v.a)
}

func u0135() string {
	x := uint16(sv)
	return fmt.Sprint(x * 1 << b3)
}

func u0137() string {
	x := int8(sv)
	return fmt.Sprint(x%(1<<b0|1<<b3), x/(1<<b0|1<<b3))
}

func u0138() string {
	x := uint64(sv)
	if x != (2+1<<b32)*2 {
		return "ne"
	}
	return "eq"
}

func u0140() string {
	var v F64 = 1<<b33 - 1
	x := F64(sv)
	return fmt.Sprint(v, x*(1<<b33-1))
}

func u0141() string {
	v := struct{ a uint32 }{a: (1<<b7 + 1<<b1) >> b1}
	return fmt.Sprint(v.a)
}

func u0142() string {
	x := uint32(sv)
	x &= 2*(1<<b1) - 1
	return fmt.Sprint(x)
}

func u0143() string {
	x := U64(sv)
	return fmt.Sprint((1 << b31 << b1) - x)
}

func u0144() string {
	x := UP(sv)
	if x != 0xFF<<b1 {
		return "ne"
	}
	return "eq"
}

func u0146() string {
	v := struct{ a UP }{a: (1<<b15 + 1<<b1) >> b1}
	return fmt.Sprint(v.a)
}

func u0147() string {
	x := int16(sv)
	return fmt.Sprint(x+2*(1<<b3)-1-1, (x|2*(1<<b3)-1)&(2*(1<<b3)-1))
}

func u0149() string {
	x := int32(sv)
	return fmt.Sprint(x - (^(1 << b3)))
}

func u0150() string {
	x := UP(sv)
	return fmt.Sprint(((1<<b8 + 1<<b1) >> b1) ^ x)
}

func u0152() string {
	m := map[U64]int{1<<b63 - 1<<(b63-1): 1}
	return fmt.Sprint(m)
}

func u0153() string {
	x := int32(sv)
	x |= (1<<b0 - 1) &^ 3
	return fmt.Sprint(x)
}

func u0154() string {
	x := I16(sv)
	return fmt.Sprint(((1<<b3 - 1) >> b3) - x)
}

func u0155() string {
	x := int8(sv)
	if x != -(1 << b1) {
		return "ne"
	}
	return "eq"
}

func u0156() string {
	x := U32(sv)
	return fmt.Sprint((1<<b31 | 1<<b3) - x)
}

func u0157() string {
	x := int32(sv)
	return fmt.Sprint(x &^ (5 % (1 << b33)))
}

func u0158() string {
	x := UP(sv)
	return fmt.Sprint(x%((1<<b62-1)&^3), x/((1<<b62-1)&^3))
}

func u0159() string {
	x := int64(sv)
	return fmt.Sprint(x%(1<<b7-1), x/(1<<b7-1))
}

func u0160() string {
	x := UP(sv)
	return fmt.Sprint(x+(1<<b15-1)>>b3-1, (x|(1<<b15-1)>>b3)&((1<<b15-1)>>b3))
}

func u0161() string {
	x := U32(sv)
	return fmt.Sprint(x+1<<b3+1-1, (x|1<<b3+1)&(1<<b3+1))
}

func u0162() string {
	x := I64(sv)
	return fmt.Sprint(x+1<<b8-1-1, (x|1<<b8-1)&(1<<b8-1))
}

func u0163() string {
	const c int32 = (1<<b31 + 1<<b1) >> b1
	return fmt.Sprint(c)
}

func u0164() string {
	x := uintptr(sv)
	return fmt.Sprint(x < 1<<b40-1<<b1, x == 1<<b40-1<<b1, x >= 1<<b40-1<<b1)
}

func u0165() string {
	return fmt.Sprint(f_uintptr(1<<b0 ^ 0x55))
}

func u0166() string {
	var a [4]uint8
	a[1<<b1] = 1<<b7 - 1
	return fmt.Sprint(a)
}

func u0167() string {
	return fmt.Sprint(f_int(1 << b31))
}

func u0168() string {
	x := int64(sv)
	return fmt.Sprint(x+(1<<b30-1)>>b3-1, (x|(1<<b30-1)>>b3)&((1<<b30-1)>>b3))
}

func u0169() string {
	const c uint64 = (2 + 1<<b40) * 2
	return fmt.Sprint(c)
}

func u0170() string {
	var v float64 = 1<<b0 - 1
	x := float64(sv)
	return fmt.Sprint(v, x*(1<<b0-1))
}

func u0171() string {
	f := func() uint { return 1<<b32 + 1 }
	return fmt.Sprint(f())
}

func u0173() string {
	f := func() uint64 { return (2 + 1<<b8) * 2 }
	return fmt.Sprint(f())
}

func u0174() string {
	v := struct{ a I64 }{a: 1<<b3 - 1}
	return fmt.Sprint(v.a)
}

func u0178() string {
	n := uint(sv & 3)
	var v UP = (5 % (1 << b63)) >> n
	return fmt.Sprint(v)
}

func u0179() string {
	n := uint(sv & 3)
	var v int = ((1 << b32) - 1) << n
	return fmt.Sprint(v)
}

func u0181() string {
	x := uint(sv)
	switch x {
	case 5 % (1 << b32):
		return "hit"
	}
	return "miss"
}

func u0182() string {
	m := map[I16]int{1<<b3 - 1<<(b3-1): 1}
	return fmt.Sprint(m)
}

func u0183() string {
	var v float64 = -1 << b1
	x := float64(sv)
	return fmt.Sprint(v, x*(-1<<b1))
}

func u0184() string {
	var v F64 = (1<<b16 - 1) >> b3
	x := F64(sv)
	return fmt.Sprint(v, x*((1<<b16-1)>>b3))
}

func u0186() string {
	x := I64(sv)
	return fmt.Sprint(x < ^(1<<b40), x == ^(1<<b40), x >= ^(1<<b40))
}

func u0187() string {
	x := uint64(sv)
	return fmt.Sprint(x < 2*(1<<b32)-1, x == 2*(1<<b32)-1, x >= 2*(1<<b32)-1)
}

func u0188() string {
	var v float32 = 1 << b32
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b32))
}

func u0189() string {
	x := int64(sv)
	if x != 1<<b32*3 {
		return "ne"
	}
	return "eq"
}

func u0191() string {
	s := []UP{1 << b31 * 3, 1}
	return fmt.Sprint(s)
}

func u0195() string {
	n := uint(sv & 3)
	var v uint = (1<<b8 + 1) >> n
	return fmt.Sprint(v)
}

func u0197() string {
	var a [4]I64
	a[1<<b1] = 1<<b63 - 1<<(b63-1)
	return fmt.Sprint(a)
}

func u0198() string {
	v := struct{ a U32 }{a: 1<<b8 + 1}
	return fmt.Sprint(v.a)
}

func u0200() string {
	n := uint(sv & 3)
	var v int64 = (-(1 << b33)) >> n
	return fmt.Sprint(v)
}

func u0201() string {
	x := int(sv)
	return fmt.Sprint(x * (1<<b15 - 1<<b1))
}

func u0202() string {
	f := func() UP { return 1 << b63 }
	return fmt.Sprint(f())
}

func u0203() string {
	x := uint64(sv)
	switch x {
	case 1<<b8 + 1:
		return "hit"
	}
	return "miss"
}

func u0205() string {
	x := uint(sv)
	return fmt.Sprint(x%((1<<b32-1)>>b3), x/((1<<b32-1)>>b3))
}

func u0206() string {
	x := U64(sv)
	switch x {
	case 1<<b40 ^ 0x55:
		return "hit"
	}
	return "miss"
}

func u0208() string {
	return fmt.Sprint(I64(1<<b0 | 1<<b3))
}

func u0210() string {
	x := UP(sv)
	return fmt.Sprint(x < 1<<(b15-1), x == 1<<(b15-1), x >= 1<<(b15-1))
}

func u0213() string {
	x := U64(sv)
	return fmt.Sprint(x + (1<<b3 + 1))
}

func u0215() string {
	x := uint(sv)
	return fmt.Sprint(x < 1<<b15+1, x == 1<<b15+1, x >= 1<<b15+1)
}

func u0217() string {
	f := func() U64 { return 1 << b30 }
	return fmt.Sprint(f())
}

func u0218() string {
	f := func() uint { return 1<<b16 - 1<<b1 }
	return fmt.Sprint(f())
}

func u0222() string {
	v := struct{ a int16 }{a: ^(1 << b3)}
	return fmt.Sprint(v.a)
}

func u0227() string {
	x := UP(sv)
	return fmt.Sprint(x & (1<<b8 - 1) >> b3)
}

func u0229() string {
	n := uint(sv & 3)
	var v I64 = (1<<b62 - 1<<(b62-1)) >> n
	return fmt.Sprint(v)
}

func u0230() string {
	x := U64(sv)
	return fmt.Sprint(x+1<<b7*3-1, (x|1<<b7*3)&(1<<b7*3))
}

func u0232() string {
	x := U32(sv)
	return fmt.Sprint(x * 1 << b33 << b1)
}

func u0234() string {
	s := []B8{1 << b3 >> 1, 1}
	return fmt.Sprint(s)
}

func u0236() string {
	n := uint(sv & 3)
	var v I64 = (1 << b63 >> 1) << n
	return fmt.Sprint(v)
}

func u0240() string {
	const c UP = 3<<b3 | 1
	return fmt.Sprint(c)
}

func u0241() string {
	m := map[I64]int{(2 + 1<<b3) * 2: 1}
	return fmt.Sprint(m)
}

func u0243() string {
	n := uint(sv & 3)
	var v uint32 = (0xFF << b3) << n
	return fmt.Sprint(v)
}

func u0245() string {
	var a [4]uint
	a[1<<b1] = 1<<b62 + 1
	return fmt.Sprint(a)
}

func u0249() string {
	x := U32(sv)
	x ^= (1<<b31 - 1) &^ 3
	return fmt.Sprint(x)
}

func u0250() string {
	var a [4]int64
	a[1<<b1] = 1 << b16 * 3
	return fmt.Sprint(a)
}

func u0251() string {
	x := U32(sv)
	return fmt.Sprint(x%(1<<b16|1<<b3), x/(1<<b16|1<<b3))
}

func u0252() string {
	const c I16 = (1<<b8 + 1<<b1) >> b1
	return fmt.Sprint(c)
}

func u0253() string {
	n := uint(sv & 3)
	var v U32 = (1<<b30 - 1<<(b30-1)) >> n
	return fmt.Sprint(v)
}

func u0254() string {
	x := uint64(sv)
	return fmt.Sprint(x * ((1<<b15 + 1<<b1) >> b1))
}

func u0256() string {
	var v uint32 = (1<<b30 - 1) &^ 3
	return fmt.Sprint(v)
}

func u0257() string {
	f := func() U64 { return 1 << b15 * 3 }
	return fmt.Sprint(f())
}

func u0258() string {
	x := UP(sv)
	switch x {
	case (1<<b33 - 1) >> b3:
		return "hit"
	}
	return "miss"
}

func u0260() string {
	x := uint8(sv)
	return fmt.Sprint(x%(5%(1<<b32)), x/(5%(1<<b32)))
}

func u0263() string {
	x := uintptr(sv)
	return fmt.Sprint(((1<<b63 - 1) &^ 3) + x)
}

func u0264() string {
	f := func() int16 { return 1 << b8 * 3 }
	return fmt.Sprint(f())
}

func u0265() string {
	f := func() int16 { return 5 % (1 << b30) }
	return fmt.Sprint(f())
}

func u0266() string {
	n := uint(sv & 3)
	var v I64 = ((1 << b0) / 3) << n
	return fmt.Sprint(v)
}

func u0268() string {
	var a [4]uintptr
	a[1<<b1] = (1 << b32) - 1
	return fmt.Sprint(a)
}

func u0270() string {
	var v float64 = (2 + 1<<b62) * 2
	x := float64(sv)
	return fmt.Sprint(v, x*((2+1<<b62)*2))
}

func u0271() string {
	var v float32 = 1<<b16 - 1
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b16-1))
}

func u0272() string {
	x := uint16(sv)
	return fmt.Sprint(x - ((1<<b16 - 1) &^ 3))
}

func u0273() string {
	n := uint(sv & 3)
	var v uintptr = ((2 + 1<<b62) * 2) >> n
	return fmt.Sprint(v)
}

func u0274() string {
	var v U64 = 1 << b1 * 3
	return fmt.Sprint(v)
}

func u0277() string {
	var v I64 = 1<<b8 - 1<<b1
	return fmt.Sprint(v)
}

func u0278() string {
	x := int64(sv)
	return fmt.Sprint(x * (-1 << b40))
}

func u0279() string {
	var a [4]uint
	a[1<<b1] = (2 + 1<<b16) * 2
	return fmt.Sprint(a)
}

func u0280() string {
	n := uint(sv & 3)
	var v I64 = (1<<b0 - 1) >> n
	return fmt.Sprint(v)
}

func u0283() string {
	f := func() uint32 { return 5 % (1 << b40) }
	return fmt.Sprint(f())
}

func u0285() string {
	x := uintptr(sv)
	if x != 1<<b7-1 {
		return "ne"
	}
	return "eq"
}

func u0286() string {
	var v uint16 = 5 % (1 << b32)
	return fmt.Sprint(v)
}

func u0288() string {
	x := int64(sv)
	return fmt.Sprint(x &^ (1 << b31 >> 1))
}

func u0290() string {
	x := I64(sv)
	return fmt.Sprint(x*1<<b15 | 1<<b3)
}

func u0291() string {
	s := []I64{2*(1<<b1) - 1, 1}
	return fmt.Sprint(s)
}

func u0293() string {
	n := uint(sv & 3)
	var v I64 = ((2 + 1<<b30) * 2) << n
	return fmt.Sprint(v)
}

func u0295() string {
	x := I16(sv)
	return fmt.Sprint(x &^ 1 << b0 >> 1)
}

func u0296() string {
	x := U32(sv)
	return fmt.Sprint(x & (5 % (1 << b33)))
}

func u0297() string {
	x := int(sv)
	return fmt.Sprint((3<<b33 | 1) | x)
}

func u0298() string {
	x := U32(sv)
	return fmt.Sprint(x%(5%(1<<b8)), x/(5%(1<<b8)))
}

func u0299() string {
	var v float32 = 1<<b16 ^ 0x55
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b16^0x55))
}

func u0301() string {
	m := map[int32]int{(1 << b7) - 1: 1}
	return fmt.Sprint(m)
}

func u0303() string {
	x := int(sv)
	return fmt.Sprint(x%(1<<b16>>1), x/(1<<b16>>1))
}

func u0304() string {
	x := int64(sv)
	if x != -1<<b1 {
		return "ne"
	}
	return "eq"
}

func u0309() string {
	v := struct{ a U64 }{a: 1 << b8 << b1}
	return fmt.Sprint(v.a)
}

func u0311() string {
	m := map[U32]int{(1<<b32 + 1<<b1) >> b1: 1}
	return fmt.Sprint(m)
}

func u0312() string {
	x := int16(sv)
	x &^= 1 << b8
	return fmt.Sprint(x)
}

func u0313() string {
	var v float64 = 1 << (b1 - 1)
	x := float64(sv)
	return fmt.Sprint(v, x*(1<<(b1-1)))
}

func u0314() string {
	n := uint(sv & 3)
	var v int = ((1 << b31) / 3) << n
	return fmt.Sprint(v)
}

func u0315() string {
	x := int16(sv)
	return fmt.Sprint(x - (2+1<<b3)*2)
}

func u0317() string {
	x := uintptr(sv)
	if x != 1<<b63 {
		return "ne"
	}
	return "eq"
}

func u0319() string {
	const c = 0xFF << b30
	var v U64 = c
	return fmt.Sprint(v)
}

func u0320() string {
	s := []UP{5 % (1 << b33), 1}
	return fmt.Sprint(s)
}

func u0321() string {
	x := uint64(sv)
	return fmt.Sprint(x+1<<b7|1<<b3-1, (x|1<<b7|1<<b3)&(1<<b7|1<<b3))
}

func u0322() string {
	return fmt.Sprint(f_U32(2*(1<<b0) - 1))
}

func u0323() string {
	n := uint(sv & 3)
	var v int64 = (1 << b16 * 3) << n
	return fmt.Sprint(v)
}

func u0324() string {
	var v float32 = 3<<b31 | 1
	x := float32(sv)
	return fmt.Sprint(v, x*(3<<b31|1))
}

func u0326() string {
	var v float32 = 1<<b62 - 1<<b1
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b62-1<<b1))
}

func u0328() string {
	x := uint(sv)
	return fmt.Sprint(x%(1<<b7^0x55), x/(1<<b7^0x55))
}

func u0330() string {
	f := func() I64 { return 3<<b8 | 1 }
	return fmt.Sprint(f())
}

func u0331() string {
	const c int = 1<<b16 - 1<<(b16-1)
	return fmt.Sprint(c)
}

func u0332() string {
	x := uint16(sv)
	switch x {
	case 1<<b3 - 1:
		return "hit"
	}
	return "miss"
}

func u0333() string {
	n := uint(sv & 3)
	var v B8 = (1<<b7 - 1) >> n
	return fmt.Sprint(v)
}

func u0334() string {
	var v float64 = ^(1 << b63)
	x := float64(sv)
	return fmt.Sprint(v, x*(^(1 << b63)))
}

func u0336() string {
	x := int(sv)
	return fmt.Sprint(x | 1<<b33 - 1<<(b33-1))
}

func u0337() string {
	x := I16(sv)
	return fmt.Sprint(x%(1<<b3-1), x/(1<<b3-1))
}

func u0338() string {
	x := uint8(sv)
	return fmt.Sprint(x | (1 << b1 << b1))
}

func u0340() string {
	m := map[uintptr]int{(1 << b62) / 3: 1}
	return fmt.Sprint(m)
}

func u0341() string {
	x := int32(sv)
	x ^= 1<<b3 + 1
	return fmt.Sprint(x)
}

func u0342() string {
	f := func() int16 { return -(1 << b3) }
	return fmt.Sprint(f())
}

func u0343() string {
	s := []int{1<<b40 + 1, 1}
	return fmt.Sprint(s)
}

func u0344() string {
	x := U64(sv)
	return fmt.Sprint(x&^(1<<b0) - 1)
}

func u0346() string {
	x := I16(sv)
	return fmt.Sprint((5 % (1 << b8)) | x)
}

func u0347() string {
	return fmt.Sprint(int16(5 % (1 << b8)))
}

func u0349() string {
	s := []int16{-1 << b3, 1}
	return fmt.Sprint(s)
}

func u0351() string {
	x := uint32(sv)
	return fmt.Sprint(x+1<<(b8-1)-1, (x|1<<(b8-1))&(1<<(b8-1)))
}

func u0353() string {
	return fmt.Sprint(f_I64((1<<b63 - 1) >> b3))
}

func u0354() string {
	x := int16(sv)
	x -= 1 << b3 << b1
	return fmt.Sprint(x)
}

func u0355() string {
	return fmt.Sprint(f_B8(5 % (1 << b33)))
}

func u0356() string {
	s := []int{5 % (1 << b3), 1}
	return fmt.Sprint(s)
}

func u0359() string {
	n := uint(sv & 3)
	var v uint64 = (1<<b62 - 1) << n
	return fmt.Sprint(v)
}

func u0360() string {
	n := uint(sv & 3)
	var v int = (-1 << b32) >> n
	return fmt.Sprint(v)
}

func u0361() string {
	f := func() uint { return 1<<b31 ^ 0x55 }
	return fmt.Sprint(f())
}

func u0362() string {
	return fmt.Sprint(f_UP(1<<b31 ^ 0x55))
}

func u0363() string {
	s := []U64{1<<b16 + 1, 1}
	return fmt.Sprint(s)
}

func u0364() string {
	var a [4]U32
	a[1<<b1] = (1<<b32 + 1<<b1) >> b1
	return fmt.Sprint(a)
}

func u0365() string {
	const c = (2 + 1<<b31) * 2
	var v int = c
	return fmt.Sprint(v)
}

func u0366() string {
	x := UP(sv)
	return fmt.Sprint((1 << b0 * 3) ^ x)
}

func u0368() string {
	m := map[int64]int{1<<b8 + 1: 1}
	return fmt.Sprint(m)
}

func u0370() string {
	x := U64(sv)
	return fmt.Sprint(x+3<<b8|1-1, (x|3<<b8|1)&(3<<b8|1))
}

func u0371() string {
	x := UP(sv)
	x -= 1 << b16 >> 1
	return fmt.Sprint(x)
}

func u0373() string {
	n := uint(sv & 3)
	var v int = (1<<b62 ^ 0x55) << n
	return fmt.Sprint(v)
}

func u0375() string {
	x := I16(sv)
	return fmt.Sprint(x &^ 0xFF << b3)
}

func u0378() string {
	f := func() int8 { return 1<<b7 - 1 }
	return fmt.Sprint(f())
}

func u0379() string {
	return fmt.Sprint(f_uintptr(1<<b16 | 1<<b3))
}

func u0381() string {
	x := U64(sv)
	return fmt.Sprint(x%((1<<b31-1)&^3), x/((1<<b31-1)&^3))
}

func u0382() string {
	x := UP(sv)
	return fmt.Sprint((1 << b15) * x)
}

func u0383() string {
	const c = (1<<b30 - 1) >> b3
	var v uintptr = c
	return fmt.Sprint(v)
}

func u0384() string {
	var v float64 = 1 << b8
	x := float64(sv)
	return fmt.Sprint(v, x*(1<<b8))
}

func u0385() string {
	var a [4]int8
	a[1<<b1] = 1<<b7 - 1<<(b7-1)
	return fmt.Sprint(a)
}

func u0386() string {
	return fmt.Sprint(f_I64(3<<b31 | 1))
}

func u0387() string {
	x := int(sv)
	return fmt.Sprint(x%(1<<b7-1<<b1), x/(1<<b7-1<<b1))
}

func u0388() string {
	f := func() uintptr { return (1<<b40 - 1) >> b3 }
	return fmt.Sprint(f())
}

func u0389() string {
	var v uint8 = 1<<b7 ^ 0x55
	return fmt.Sprint(v)
}

func u0390() string {
	return fmt.Sprint(f_int((1 << b32) - 1))
}

func u0391() string {
	var a [4]int16
	a[1<<b1] = (1<<b8 + 1<<b1) >> b1
	return fmt.Sprint(a)
}

func u0392() string {
	var a [4]uintptr
	a[1<<b1] = 1 << b16
	return fmt.Sprint(a)
}

func u0393() string {
	x := int8(sv)
	return fmt.Sprint(((1 << b0) - 1) + x)
}

func u0394() string {
	n := uint(sv & 3)
	var v uint32 = (1 << b30 * 3) >> n
	return fmt.Sprint(v)
}

func u0396() string {
	var v I64 = 1 << b3 << b1
	return fmt.Sprint(v)
}

func u0397() string {
	x := UP(sv)
	return fmt.Sprint(x < 1<<(b30-1), x == 1<<(b30-1), x >= 1<<(b30-1))
}

func u0399() string {
	var a [4]int16
	a[1<<b1] = 1 << b3
	return fmt.Sprint(a)
}

func u0400() string {
	v := struct{ a I64 }{a: 1 << (b40 - 1)}
	return fmt.Sprint(v.a)
}

func u0401() string {
	x := uintptr(sv)
	return fmt.Sprint(x+1<<b30-1, (x|1<<b30)&(1<<b30))
}

func u0402() string {
	var a [4]B8
	a[1<<b1] = (1<<b8 + 1<<b1) >> b1
	return fmt.Sprint(a)
}

func u0403() string {
	x := int(sv)
	return fmt.Sprint(x < 1<<b1+1, x == 1<<b1+1, x >= 1<<b1+1)
}

func u0404() string {
	x := uint(sv)
	return fmt.Sprint(x - (1<<b40)/3)
}

func u0405() string {
	x := I16(sv)
	return fmt.Sprint((-1 << b8) & x)
}

func u0406() string {
	s := []U32{1 << b3, 1}
	return fmt.Sprint(s)
}

func u0408() string {
	const c uintptr = 1<<b63 - 1
	return fmt.Sprint(c)
}

func u0409() string {
	s := []uintptr{1<<b8 - 1<<(b8-1), 1}
	return fmt.Sprint(s)
}

func u0410() string {
	var v U64 = 1<<b8 - 1<<(b8-1)
	return fmt.Sprint(v)
}

func u0411() string {
	var v float32 = 1 << b31
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b31))
}

func u0412() string {
	s := []int16{1 << (b8 - 1), 1}
	return fmt.Sprint(s)
}

func u0413() string {
	var v float32 = (1 << b7) - 1
	x := float32(sv)
	return fmt.Sprint(v, x*((1<<b7)-1))
}

func u0414() string {
	m := map[uint]int{(1 << b7) - 1: 1}
	return fmt.Sprint(m)
}

func u0415() string {
	x := int(sv)
	switch x {
	case 5 % (1 << b7):
		return "hit"
	}
	return "miss"
}

func u0416() string {
	m := map[I64]int{(1 << b15) - 1: 1}
	return fmt.Sprint(m)
}

func u0417() string {
	var a [4]U64
	a[1<<b1] = (1 << b32) - 1
	return fmt.Sprint(a)
}

func u0418() string {
	x := I64(sv)
	return fmt.Sprint(x+1<<(b32-1)-1, (x|1<<(b32-1))&(1<<(b32-1)))
}

func u0419() string {
	return fmt.Sprint(uint(1<<b32 - 1<<b1))
}

func u0420() string {
	return fmt.Sprint(uint8(5 % (1 << b33)))
}

func u0422() string {
	x := uint(sv)
	x -= 1<<b63 - 1
	return fmt.Sprint(x)
}

func u0424() string {
	s := []I16{1<<b8 - 1<<(b8-1), 1}
	return fmt.Sprint(s)
}

func u0425() string {
	var a [4]uint
	a[1<<b1] = 3<<b0 | 1
	return fmt.Sprint(a)
}

func u0426() string {
	x := int(sv)
	return fmt.Sprint(x &^ ^(1 << b16))
}

func u0430() string {
	x := int16(sv)
	return fmt.Sprint(x &^ (1<<b0 - 1<<b1))
}

func u0431() string {
	x := int64(sv)
	return fmt.Sprint(x | (1 << b16 * 3))
}

func u0435() string {
	f := func() uint64 { return 1<<b62 - 1 }
	return fmt.Sprint(f())
}

func u0442() string {
	m := map[uintptr]int{1<<b33 - 1<<b1: 1}
	return fmt.Sprint(m)
}

func u0443() string {
	x := uint(sv)
	return fmt.Sprint(x+1<<b63>>1-1, (x|1<<b63>>1)&(1<<b63>>1))
}

func u0444() string {
	v := struct{ a I64 }{a: (2 + 1<<b15) * 2}
	return fmt.Sprint(v.a)
}

func u0445() string {
	var v float64 = 1 << b0 >> 1
	x := float64(sv)
	return fmt.Sprint(v, x*(1<<b0>>1))
}

func u0446() string {
	const c = 1<<b7 ^ 0x55
	var v U64 = c
	return fmt.Sprint(v)
}

func u0448() string {
	x := I64(sv)
	return fmt.Sprint(x < 1<<b16, x == 1<<b16, x >= 1<<b16)
}

func u0449() string {
	x := B8(sv)
	return fmt.Sprint(x%((1<<b7)-1), x/((1<<b7)-1))
}

func u0450() string {
	return fmt.Sprint(f_U32(1<<b3 + 1))
}

func u0451() string {
	const c U64 = 3<<b15 | 1
	return fmt.Sprint(c)
}

func u0455() string {
	var v F64 = 1 << (b16 - 1)
	x := F64(sv)
	return fmt.Sprint(v, x*(1<<(b16-1)))
}

func u0456() string {
	n := uint(sv & 3)
	var v U32 = (5 % (1 << b33)) << n
	return fmt.Sprint(v)
}

func u0457() string {
	var v U64 = 1<<b31 + 1
	return fmt.Sprint(v)
}

func u0458() string {
	f := func() U32 { return 5 % (1 << b32) }
	return fmt.Sprint(f())
}

func u0459() string {
	x := uint32(sv)
	return fmt.Sprint(x&1<<b30 ^ 0x55)
}

func u0461() string {
	v := struct{ a int }{a: -1 << b3}
	return fmt.Sprint(v.a)
}

func u0464() string {
	x := uintptr(sv)
	x -= 1<<b0 ^ 0x55
	return fmt.Sprint(x)
}

func u0466() string {
	var v UP = 1 << (b1 - 1)
	return fmt.Sprint(v)
}

func u0468() string {
	var a [4]int32
	a[1<<b1] = 3<<b1 | 1
	return fmt.Sprint(a)
}

func u0469() string {
	m := map[int32]int{(1<<b30 - 1) &^ 3: 1}
	return fmt.Sprint(m)
}

func u0470() string {
	x := int16(sv)
	return fmt.Sprint(x < 1<<b0+1, x == 1<<b0+1, x >= 1<<b0+1)
}

func u0471() string {
	x := U64(sv)
	switch x {
	case (1<<b33 - 1) &^ 3:
		return "hit"
	}
	return "miss"
}

func u0473() string {
	x := uint32(sv)
	return fmt.Sprint((1<<b7 - 1<<(b7-1)) &^ x)
}

func u0476() string {
	x := I64(sv)
	return fmt.Sprint(x+(1<<b0-1)>>b3-1, (x|(1<<b0-1)>>b3)&((1<<b0-1)>>b3))
}

func u0479() string {
	return fmt.Sprint(uintptr((1 << b33) / 3))
}

func u0481() string {
	f := func() B8 { return 1<<b7 - 1 }
	return fmt.Sprint(f())
}

func u0483() string {
	x := U64(sv)
	x ^= 1<<b1 + 1
	return fmt.Sprint(x)
}

func u0484() string {
	var v I16 = (1<<b1 - 1) &^ 3
	return fmt.Sprint(v)
}

func u0485() string {
	x := int16(sv)
	return fmt.Sprint(x&^3<<b15 | 1)
}

func u0490() string {
	x := int(sv)
	return fmt.Sprint((1 << b8 >> 1) | x)
}

func u0492() string {
	f := func() U64 { return 1 << b33 << b1 }
	return fmt.Sprint(f())
}

func u0494() string {
	v := struct{ a U64 }{a: (1<<b7 - 1) >> b3}
	return fmt.Sprint(v.a)
}

func u0497() string {
	v := struct{ a U64 }{a: 1 << b30 * 3}
	return fmt.Sprint(v.a)
}

func u0498() string {
	v := struct{ a I64 }{a: ^(1 << b32)}
	return fmt.Sprint(v.a)
}

func u0501() string {
	return fmt.Sprint(f_int((2 + 1<<b30) * 2))
}

func u0502() string {
	var a [4]U64
	a[1<<b1] = 1<<b15 - 1<<(b15-1)
	return fmt.Sprint(a)
}

func u0503() string {
	var v I64 = ^(1 << b33)
	return fmt.Sprint(v)
}

func u0505() string {
	var a [4]U64
	a[1<<b1] = (1<<b7 - 1) &^ 3
	return fmt.Sprint(a)
}

func u0506() string {
	return fmt.Sprint(uint(1<<b63 - 1))
}

func u0509() string {
	const c int = 1 << b7 << b1
	return fmt.Sprint(c)
}

func u0510() string {
	x := uint64(sv)
	x ^= 5 % (1 << b63)
	return fmt.Sprint(x)
}

func u0513() string {
	n := uint(sv & 3)
	var v uint = (1 << b31 * 3) >> n
	return fmt.Sprint(v)
}

func u0515() string {
	x := int(sv)
	return fmt.Sprint(x+(1<<b62-1)&^3-1, (x|(1<<b62-1)&^3)&((1<<b62-1)&^3))
}

func u0516() string {
	m := map[uint32]int{0xFF << b1: 1}
	return fmt.Sprint(m)
}

func u0517() string {
	x := U32(sv)
	return fmt.Sprint((3<<b7 | 1) * x)
}

func u0518() string {
	x := uint64(sv)
	switch x {
	case 1 << b30 * 3:
		return "hit"
	}
	return "miss"
}

func u0519() string {
	const c uint = 1<<b40 + 1
	return fmt.Sprint(c)
}

func u0522() string {
	const c uint64 = 1 << b7
	return fmt.Sprint(c)
}

func u0527() string {
	return fmt.Sprint(f_int(1<<b7 - 1<<(b7-1)))
}

func u0531() string {
	x := uint64(sv)
	return fmt.Sprint(x & ((2 + 1<<b3) * 2))
}

func u0533() string {
	x := int8(sv)
	x |= (1 << b3) - 1
	return fmt.Sprint(x)
}

func u0534() string {
	return fmt.Sprint(f_uint64(1<<b32 - 1<<b1))
}

func u0535() string {
	x := uintptr(sv)
	x *= (1<<b30 - 1) >> b3
	return fmt.Sprint(x)
}

func u0536() string {
	n := uint(sv & 3)
	var v uint32 = ((1 << b31) - 1) << n
	return fmt.Sprint(v)
}

func u0537() string {
	var v I16 = 1 << b7 >> 1
	return fmt.Sprint(v)
}

func u0538() string {
	x := U64(sv)
	return fmt.Sprint(x - 1<<b31 - 1<<b1)
}

func u0539() string {
	m := map[uint]int{1 << b1 * 3: 1}
	return fmt.Sprint(m)
}

func u0543() string {
	return fmt.Sprint(U64((1<<b7 - 1) &^ 3))
}

func u0544() string {
	n := uint(sv & 3)
	var v UP = ((2 + 1<<b30) * 2) >> n
	return fmt.Sprint(v)
}

func u0546() string {
	x := int32(sv)
	return fmt.Sprint(x < 0xFF<<b3, x == 0xFF<<b3, x >= 0xFF<<b3)
}

func u0547() string {
	const c uintptr = 1<<b15 - 1<<(b15-1)
	return fmt.Sprint(c)
}

func u0548() string {
	const c int32 = 1 << b0 << b1
	return fmt.Sprint(c)
}

func u0549() string {
	s := []int8{(1 << b7) - 1, 1}
	return fmt.Sprint(s)
}

func u0550() string {
	var v int = 1 << b62
	return fmt.Sprint(v)
}

func u0551() string {
	x := U64(sv)
	return fmt.Sprint((1 << (b63 - 1)) - x)
}

func u0554() string {
	m := map[int]int{-1 << b32: 1}
	return fmt.Sprint(m)
}

func u0555() string {
	x := U32(sv)
	return fmt.Sprint(x+1<<b1*3-1, (x|1<<b1*3)&(1<<b1*3))
}

func u0556() string {
	const c = 1 << (b1 - 1)
	var v B8 = c
	return fmt.Sprint(v)
}

func u0557() string {
	var v uint = 1 << b33 * 3
	return fmt.Sprint(v)
}

func u0559() string {
	n := uint(sv & 3)
	var v uint = ((1<<b1 + 1<<b1) >> b1) << n
	return fmt.Sprint(v)
}

func u0560() string {
	n := uint(sv & 3)
	var v I16 = (1 << b7 >> 1) << n
	return fmt.Sprint(v)
}

func u0563() string {
	x := int(sv)
	return fmt.Sprint((1<<b1 - 1<<(b1-1)) &^ x)
}

func u0564() string {
	var v F64 = 5 % (1 << b7)
	x := F64(sv)
	return fmt.Sprint(v, x*(5%(1<<b7)))
}

func u0565() string {
	x := uintptr(sv)
	return fmt.Sprint(x%(1<<b30-1<<(b30-1)), x/(1<<b30-1<<(b30-1)))
}

func u0567() string {
	s := []uint16{1<<b3 - 1<<(b3-1), 1}
	return fmt.Sprint(s)
}

func u0568() string {
	x := int16(sv)
	return fmt.Sprint(x+(2+1<<b1)*2-1, (x|(2+1<<b1)*2)&((2+1<<b1)*2))
}

func u0569() string {
	var v UP = 1<<b0 + 1
	return fmt.Sprint(v)
}

func u0570() string {
	const c int64 = ^(1 << b62)
	return fmt.Sprint(c)
}

func u0571() string {
	return fmt.Sprint(uintptr(1 << b16 << b1))
}

func u0572() string {
	n := uint(sv & 3)
	var v uint32 = ((1<<b16 - 1) &^ 3) << n
	return fmt.Sprint(v)
}

func u0573() string {
	var a [4]U32
	a[1<<b1] = 1<<b8 - 1<<b1
	return fmt.Sprint(a)
}

func u0576() string {
	x := int(sv)
	if x != -(1 << b8) {
		return "ne"
	}
	return "eq"
}

func u0578() string {
	x := uint(sv)
	switch x {
	case 1<<b0 ^ 0x55:
		return "hit"
	}
	return "miss"
}

func u0579() string {
	const c = (1 << b1) / 3
	var v B8 = c
	return fmt.Sprint(v)
}

func u0580() string {
	x := U64(sv)
	return fmt.Sprint(x%((2+1<<b30)*2), x/((2+1<<b30)*2))
}

func u0581() string {
	return fmt.Sprint(f_U32(1 << b32 >> 1))
}

func u0582() string {
	v := struct{ a int }{a: (1 << b40) / 3}
	return fmt.Sprint(v.a)
}

func u0585() string {
	x := uint64(sv)
	x += 2*(1<<b40) - 1
	return fmt.Sprint(x)
}

func u0586() string {
	var v float32 = 0xFF << b62
	x := float32(sv)
	return fmt.Sprint(v, x*(0xFF<<b62))
}

func u0589() string {
	x := uintptr(sv)
	return fmt.Sprint(x%(5%(1<<b3)), x/(5%(1<<b3)))
}

func u0591() string {
	f := func() int16 { return (1<<b15 - 1) >> b3 }
	return fmt.Sprint(f())
}

func u0592() string {
	x := I64(sv)
	x |= 1 << b1 << b1
	return fmt.Sprint(x)
}

func u0594() string {
	m := map[B8]int{1<<b7 + 1: 1}
	return fmt.Sprint(m)
}

func u0595() string {
	var v F64 = (2 + 1<<b8) * 2
	x := F64(sv)
	return fmt.Sprint(v, x*((2+1<<b8)*2))
}

func u0598() string {
	v := struct{ a uint64 }{a: (1<<b63 + 1<<b1) >> b1}
	return fmt.Sprint(v.a)
}

func u0599() string {
	x := I64(sv)
	return fmt.Sprint(x ^ (-(1 << b8)))
}

func u0601() string {
	f := func() UP { return (1<<b33 + 1<<b1) >> b1 }
	return fmt.Sprint(f())
}

func u0603() string {
	m := map[int]int{(1<<b31 - 1) >> b3: 1}
	return fmt.Sprint(m)
}

func u0605() string {
	x := int16(sv)
	return fmt.Sprint(x&^2*(1<<b1) - 1)
}

func u0606() string {
	const c = 1<<b7 - 1
	var v uint64 = c
	return fmt.Sprint(v)
}

func u0607() string {
	f := func() UP { return 1<<b30 + 1 }
	return fmt.Sprint(f())
}

func u0610() string {
	var a [4]B8
	a[1<<b1] = 1 << b1
	return fmt.Sprint(a)
}

func u0611() string {
	n := uint(sv & 3)
	var v I16 = (1 << b1 >> 1) << n
	return fmt.Sprint(v)
}

func u0613() string {
	var v float32 = (1 << b0) - 1
	x := float32(sv)
	return fmt.Sprint(v, x*((1<<b0)-1))
}

func u0616() string {
	m := map[uint64]int{1 << (b3 - 1): 1}
	return fmt.Sprint(m)
}

func u0617() string {
	const c int32 = 1<<b0 + 1
	return fmt.Sprint(c)
}

func u0619() string {
	x := U64(sv)
	return fmt.Sprint(x+1<<b62|1<<b3-1, (x|1<<b62|1<<b3)&(1<<b62|1<<b3))
}

func u0620() string {
	v := struct{ a I64 }{a: (1<<b33 - 1) &^ 3}
	return fmt.Sprint(v.a)
}

func u0621() string {
	return fmt.Sprint(f_U32(1<<b31 + 1))
}

func u0622() string {
	x := uint16(sv)
	if x != 2*(1<<b7)-1 {
		return "ne"
	}
	return "eq"
}

func u0623() string {
	s := []int64{(1<<b33 - 1) >> b3, 1}
	return fmt.Sprint(s)
}

func u0626() string {
	x := U64(sv)
	return fmt.Sprint(x+1<<b15-1-1, (x|1<<b15-1)&(1<<b15-1))
}

func u0627() string {
	v := struct{ a U64 }{a: 2*(1<<b31) - 1}
	return fmt.Sprint(v.a)
}

func u0628() string {
	var v float32 = (1<<b62 - 1) >> b3
	x := float32(sv)
	return fmt.Sprint(v, x*((1<<b62-1)>>b3))
}

func u0630() string {
	x := uint64(sv)
	return fmt.Sprint(x%((1<<b31-1)>>b3), x/((1<<b31-1)>>b3))
}

func u0631() string {
	return fmt.Sprint(int(1 << b8 << b1))
}

func u0633() string {
	x := uint8(sv)
	return fmt.Sprint(x ^ (1 << b0 >> 1))
}

func u0634() string {
	n := uint(sv & 3)
	var v int = (1 << b63 >> 1) << n
	return fmt.Sprint(v)
}

func u0636() string {
	var v UP = (1<<b30 + 1<<b1) >> b1
	return fmt.Sprint(v)
}

func u0637() string {
	var v uint64 = 1 << b30 * 3
	return fmt.Sprint(v)
}

func u0638() string {
	var a [4]int64
	a[1<<b1] = ^(1 << b40)
	return fmt.Sprint(a)
}

func u0639() string {
	var v U64 = 1 << b0
	return fmt.Sprint(v)
}

func u0640() string {
	m := map[U64]int{0xFF << b1: 1}
	return fmt.Sprint(m)
}

func u0641() string {
	x := uint(sv)
	return fmt.Sprint(x < 1<<(b33-1), x == 1<<(b33-1), x >= 1<<(b33-1))
}

func u0642() string {
	m := map[int64]int{1 << b0 << b1: 1}
	return fmt.Sprint(m)
}

func u0643() string {
	var v float64 = 1 << (b8 - 1)
	x := float64(sv)
	return fmt.Sprint(v, x*(1<<(b8-1)))
}

func u0645() string {
	x := uint64(sv)
	return fmt.Sprint(x | (1 << b30) - 1)
}

func u0646() string {
	m := map[uintptr]int{(1<<b3 - 1) >> b3: 1}
	return fmt.Sprint(m)
}

func u0647() string {
	var v uintptr = (1<<b33 - 1) >> b3
	return fmt.Sprint(v)
}

func u0649() string {
	v := struct{ a I64 }{a: 1<<b31 + 1}
	return fmt.Sprint(v.a)
}

func u0650() string {
	m := map[uintptr]int{1 << (b33 - 1): 1}
	return fmt.Sprint(m)
}

func u0651() string {
	n := uint(sv & 3)
	var v int16 = (5 % (1 << b7)) << n
	return fmt.Sprint(v)
}

func u0653() string {
	v := struct{ a int }{a: 1 << b15 * 3}
	return fmt.Sprint(v.a)
}

func u0654() string {
	x := UP(sv)
	return fmt.Sprint(x < 1<<(b32-1), x == 1<<(b32-1), x >= 1<<(b32-1))
}

func u0656() string {
	var v float64 = -(1 << b3)
	x := float64(sv)
	return fmt.Sprint(v, x*(-(1 << b3)))
}

func u0658() string {
	v := struct{ a U64 }{a: (2 + 1<<b3) * 2}
	return fmt.Sprint(v.a)
}

func u0660() string {
	x := UP(sv)
	return fmt.Sprint(x%((1<<b63)-1), x/((1<<b63)-1))
}

func u0661() string {
	return fmt.Sprint(f_U32((1<<b8 - 1) >> b3))
}

func u0662() string {
	x := int32(sv)
	if x != -1<<b16 {
		return "ne"
	}
	return "eq"
}

func u0663() string {
	const c = (1 << b7) - 1
	var v I16 = c
	return fmt.Sprint(v)
}

func u0666() string {
	var a [4]int32
	a[1<<b1] = (2 + 1<<b15) * 2
	return fmt.Sprint(a)
}

func u0667() string {
	var v F64 = 1 << (b40 - 1)
	x := F64(sv)
	return fmt.Sprint(v, x*(1<<(b40-1)))
}

func u0669() string {
	x := U64(sv)
	if x != (1<<b32+1<<b1)>>b1 {
		return "ne"
	}
	return "eq"
}

func u0670() string {
	x := uint64(sv)
	switch x {
	case 2*(1<<b40) - 1:
		return "hit"
	}
	return "miss"
}

func u0671() string {
	f := func() uint16 { return 1 << b8 * 3 }
	return fmt.Sprint(f())
}

func u0672() string {
	x := uintptr(sv)
	return fmt.Sprint(x+1<<(b33-1)-1, (x|1<<(b33-1))&(1<<(b33-1)))
}

func u0674() string {
	x := uint64(sv)
	return fmt.Sprint(x ^ (1<<b33 + 1))
}

func u0675() string {
	x := uintptr(sv)
	return fmt.Sprint(x+3<<b62|1-1, (x|3<<b62|1)&(3<<b62|1))
}

func u0676() string {
	x := int64(sv)
	return fmt.Sprint(x | 1<<(b7-1))
}

func u0679() string {
	x := I16(sv)
	return fmt.Sprint(x & (3<<b1 | 1))
}

func u0680() string {
	v := struct{ a UP }{a: 1<<b3 | 1<<b3}
	return fmt.Sprint(v.a)
}

func u0681() string {
	x := U64(sv)
	return fmt.Sprint(x+1<<b1-1<<(b1-1)-1, (x|1<<b1-1<<(b1-1))&(1<<b1-1<<(b1-1)))
}

func u0682() string {
	var v U64 = 1 << (b3 - 1)
	return fmt.Sprint(v)
}

func u0683() string {
	f := func() int32 { return 1 << b15 * 3 }
	return fmt.Sprint(f())
}

func u0685() string {
	x := uintptr(sv)
	return fmt.Sprint(((1 << b62) - 1) + x)
}

func u0686() string {
	v := struct{ a U64 }{a: 1 << (b3 - 1)}
	return fmt.Sprint(v.a)
}

func u0687() string {
	const c uint32 = 1 << b1
	return fmt.Sprint(c)
}

func u0689() string {
	n := uint(sv & 3)
	var v uint64 = (0xFF << b32) << n
	return fmt.Sprint(v)
}

func u0690() string {
	s := []U32{(1 << b16) / 3, 1}
	return fmt.Sprint(s)
}

func u0692() string {
	x := uintptr(sv)
	return fmt.Sprint((1<<b8 - 1<<(b8-1)) | x)
}

func u0693() string {
	x := uint(sv)
	if x != 1<<b7-1<<b1 {
		return "ne"
	}
	return "eq"
}

func u0695() string {
	x := UP(sv)
	switch x {
	case (1 << b0) - 1:
		return "hit"
	}
	return "miss"
}

func u0696() string {
	x := I64(sv)
	return fmt.Sprint(x+^(1<<b3)-1, (x|^(1<<b3))&(^(1 << b3)))
}

func u0697() string {
	x := int8(sv)
	return fmt.Sprint(x%(3<<b0|1), x/(3<<b0|1))
}

func u0698() string {
	var v float64 = 1 << b40 << b1
	x := float64(sv)
	return fmt.Sprint(v, x*(1<<b40<<b1))
}

func u0699() string {
	f := func() int64 { return 1<<b8 | 1<<b3 }
	return fmt.Sprint(f())
}

func u0700() string {
	x := uint64(sv)
	return fmt.Sprint(x | (1<<b15)/3)
}

func u0702() string {
	var v float64 = ^(1 << b8)
	x := float64(sv)
	return fmt.Sprint(v, x*(^(1 << b8)))
}

func u0703() string {
	var v uint8 = 1<<b1 | 1<<b3
	return fmt.Sprint(v)
}

func u0704() string {
	x := uint(sv)
	return fmt.Sprint(x * (1<<b8 - 1) &^ 3)
}

func u0705() string {
	x := U32(sv)
	return fmt.Sprint(x+1<<b15-1<<(b15-1)-1, (x|1<<b15-1<<(b15-1))&(1<<b15-1<<(b15-1)))
}

func u0708() string {
	x := B8(sv)
	return fmt.Sprint(x &^ (5 % (1 << b63)))
}

func u0709() string {
	n := uint(sv & 3)
	var v uint32 = ((1 << b16) / 3) >> n
	return fmt.Sprint(v)
}

func u0711() string {
	return fmt.Sprint(int32((1<<b8 + 1<<b1) >> b1))
}

func u0712() string {
	x := uint(sv)
	return fmt.Sprint(x < 5%(1<<b8), x == 5%(1<<b8), x >= 5%(1<<b8))
}

func u0713() string {
	x := int(sv)
	if x != 1<<b62|1<<b3 {
		return "ne"
	}
	return "eq"
}

func u0716() string {
	x := U64(sv)
	return fmt.Sprint((5 % (1 << b8)) & x)
}

func u0717() string {
	x := I64(sv)
	x -= 1 << b31 << b1
	return fmt.Sprint(x)
}

func u0720() string {
	m := map[int64]int{3<<b3 | 1: 1}
	return fmt.Sprint(m)
}

func u0721() string {
	x := int32(sv)
	if x != (1<<b15-1)>>b3 {
		return "ne"
	}
	return "eq"
}

func u0723() string {
	const c int64 = 1 << b30 * 3
	return fmt.Sprint(c)
}

func u0725() string {
	n := uint(sv & 3)
	var v uint8 = (1<<b0 | 1<<b3) << n
	return fmt.Sprint(v)
}

func u0727() string {
	x := B8(sv)
	return fmt.Sprint(x < 1<<b7^0x55, x == 1<<b7^0x55, x >= 1<<b7^0x55)
}

func u0728() string {
	var v float32 = 1 << b8 >> 1
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b8>>1))
}

func u0729() string {
	x := int64(sv)
	return fmt.Sprint(x &^ (5 % (1 << b63)))
}

func u0730() string {
	var v F64 = (1<<b32 + 1<<b1) >> b1
	x := F64(sv)
	return fmt.Sprint(v, x*((1<<b32+1<<b1)>>b1))
}

func u0731() string {
	s := []uint32{1 << b1 >> 1, 1}
	return fmt.Sprint(s)
}

func u0732() string {
	x := UP(sv)
	return fmt.Sprint(((2 + 1<<b31) * 2) | x)
}

func u0733() string {
	x := int32(sv)
	return fmt.Sprint((1<<b7 - 1<<b1) - x)
}

func u0734() string {
	const c = 1<<b7 ^ 0x55
	var v I16 = c
	return fmt.Sprint(v)
}

func u0736() string {
	s := []uint64{1<<b1 + 1, 1}
	return fmt.Sprint(s)
}

func u0737() string {
	const c uint64 = 1 << b32 * 3
	return fmt.Sprint(c)
}

func u0739() string {
	x := I64(sv)
	return fmt.Sprint(x < 1<<b8+1, x == 1<<b8+1, x >= 1<<b8+1)
}

func u0740() string {
	m := map[U64]int{5 % (1 << b33): 1}
	return fmt.Sprint(m)
}

func u0742() string {
	x := uint64(sv)
	return fmt.Sprint(x&^1<<b16 - 1<<(b16-1))
}

func u0745() string {
	x := B8(sv)
	return fmt.Sprint(x - ((1 << b3) - 1))
}

func u0747() string {
	x := UP(sv)
	return fmt.Sprint(x%(1<<b8), x/(1<<b8))
}

func u0750() string {
	s := []int16{^(1 << b1), 1}
	return fmt.Sprint(s)
}

func u0752() string {
	const c I16 = 1 << b8
	return fmt.Sprint(c)
}

func u0753() string {
	f := func() int { return 5 % (1 << b7) }
	return fmt.Sprint(f())
}

func u0757() string {
	return fmt.Sprint(int8((1<<b7 - 1) >> b3))
}

func u0758() string {
	m := map[I16]int{(1<<b7 + 1<<b1) >> b1: 1}
	return fmt.Sprint(m)
}

func u0759() string {
	x := I64(sv)
	return fmt.Sprint(x%(1<<(b63-1)), x/(1<<(b63-1)))
}

func u0760() string {
	const c int32 = 1 << (b16 - 1)
	return fmt.Sprint(c)
}

func u0763() string {
	v := struct{ a uint8 }{a: 1 << b3 * 3}
	return fmt.Sprint(v.a)
}

func u0764() string {
	x := int(sv)
	return fmt.Sprint((5 % (1 << b16)) - x)
}

func u0765() string {
	x := I64(sv)
	return fmt.Sprint(x < 1<<b30|1<<b3, x == 1<<b30|1<<b3, x >= 1<<b30|1<<b3)
}

func u0768() string {
	var v uintptr = (2 + 1<<b3) * 2
	return fmt.Sprint(v)
}

func u0769() string {
	var v float64 = 1<<b3 - 1<<b1
	x := float64(sv)
	return fmt.Sprint(v, x*(1<<b3-1<<b1))
}

func u0770() string {
	var v F64 = (1 << b1) / 3
	x := F64(sv)
	return fmt.Sprint(v, x*((1<<b1)/3))
}

func u0771() string {
	x := I64(sv)
	if x != 1<<b32>>1 {
		return "ne"
	}
	return "eq"
}

func u0774() string {
	x := U64(sv)
	return fmt.Sprint(x < (1<<b15)-1, x == (1<<b15)-1, x >= (1<<b15)-1)
}

func u0775() string {
	const c = 1 << b3
	var v int8 = c
	return fmt.Sprint(v)
}

func u0777() string {
	x := uintptr(sv)
	return fmt.Sprint(x | 1<<b16 ^ 0x55)
}

func u0778() string {
	const c = 1<<b31 | 1<<b3
	var v uint = c
	return fmt.Sprint(v)
}

func u0779() string {
	x := int(sv)
	return fmt.Sprint(x ^ ((1<<b7 - 1) >> b3))
}

func u0781() string {
	n := uint(sv & 3)
	var v int16 = (5 % (1 << b16)) << n
	return fmt.Sprint(v)
}

func u0782() string {
	x := UP(sv)
	if x != 1<<b33|1<<b3 {
		return "ne"
	}
	return "eq"
}

func u0783() string {
	const c = (2 + 1<<b0) * 2
	var v uintptr = c
	return fmt.Sprint(v)
}

func u0787() string {
	x := UP(sv)
	if x != 2*(1<<b7)-1 {
		return "ne"
	}
	return "eq"
}

func u0788() string {
	var v uint = 1<<b62 ^ 0x55
	return fmt.Sprint(v)
}

func u0790() string {
	n := uint(sv & 3)
	var v uint64 = ((1<<b16 + 1<<b1) >> b1) >> n
	return fmt.Sprint(v)
}

func u0792() string {
	const c UP = 1 << b0 << b1
	return fmt.Sprint(c)
}

func u0794() string {
	n := uint(sv & 3)
	var v U32 = (2*(1<<b3) - 1) >> n
	return fmt.Sprint(v)
}

func u0795() string {
	return fmt.Sprint(f_uint(3<<b8 | 1))
}

func u0796() string {
	return fmt.Sprint(f_int64(1<<b15 - 1<<b1))
}

func u0797() string {
	var v F64 = 1<<b62 + 1
	x := F64(sv)
	return fmt.Sprint(v, x*(1<<b62+1))
}

func u0798() string {
	x := UP(sv)
	return fmt.Sprint(x &^ (1<<b31 - 1) >> b3)
}

func u0799() string {
	x := U32(sv)
	return fmt.Sprint((1<<b7 - 1) & x)
}

func u0801() string {
	x := uint32(sv)
	x ^= (1<<b15 - 1) >> b3
	return fmt.Sprint(x)
}

func u0804() string {
	var v F64 = 5 % (1 << b62)
	x := F64(sv)
	return fmt.Sprint(v, x*(5%(1<<b62)))
}

func u0805() string {
	x := I64(sv)
	return fmt.Sprint(x < 1<<(b1-1), x == 1<<(b1-1), x >= 1<<(b1-1))
}

func u0806() string {
	var v float32 = 1 << b8
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b8))
}

func u0807() string {
	return fmt.Sprint(f_uintptr(1<<b40 - 1<<(b40-1)))
}

func u0808() string {
	x := int(sv)
	return fmt.Sprint(x < (1<<b7-1)>>b3, x == (1<<b7-1)>>b3, x >= (1<<b7-1)>>b3)
}

func u0810() string {
	return fmt.Sprint(f_uintptr(1<<b15 - 1<<(b15-1)))
}

func u0811() string {
	const c = (1 << b3) / 3
	var v int = c
	return fmt.Sprint(v)
}

func u0812() string {
	n := uint(sv & 3)
	var v uint32 = (1<<b8 - 1) << n
	return fmt.Sprint(v)
}

func u0813() string {
	s := []uint{1<<b33 | 1<<b3, 1}
	return fmt.Sprint(s)
}

func u0814() string {
	x := int64(sv)
	return fmt.Sprint((-(1 << b7)) & x)
}

func u0816() string {
	n := uint(sv & 3)
	var v uintptr = ((1<<b62 - 1) &^ 3) >> n
	return fmt.Sprint(v)
}

func u0817() string {
	f := func() uint64 { return 1 << b8 * 3 }
	return fmt.Sprint(f())
}

func u0819() string {
	x := uint(sv)
	return fmt.Sprint(x + 1<<b62 ^ 0x55)
}

func u0821() string {
	x := uint(sv)
	return fmt.Sprint(x - (5 % (1 << b3)))
}

func u0822() string {
	m := map[I64]int{1<<b3 - 1: 1}
	return fmt.Sprint(m)
}

func u0823() string {
	n := uint(sv & 3)
	var v int16 = (2*(1<<b1) - 1) << n
	return fmt.Sprint(v)
}

func u0825() string {
	return fmt.Sprint(f_uint((1<<b63 + 1<<b1) >> b1))
}

func u0826() string {
	const c int8 = 1 << b0 * 3
	return fmt.Sprint(c)
}

func u0827() string {
	var a [4]uintptr
	a[1<<b1] = 0xFF << b0
	return fmt.Sprint(a)
}

func u0828() string {
	x := UP(sv)
	return fmt.Sprint((1 << b8 * 3) &^ x)
}

func u0829() string {
	x := I64(sv)
	x |= 1 << b32
	return fmt.Sprint(x)
}

func u0831() string {
	return fmt.Sprint(int(1 << b33 * 3))
}

func u0833() string {
	var a [4]B8
	a[1<<b1] = 1<<b1 - 1
	return fmt.Sprint(a)
}

func u0834() string {
	x := uint32(sv)
	x &^= (1<<b7 + 1<<b1) >> b1
	return fmt.Sprint(x)
}

func u0835() string {
	f := func() U32 { return (2 + 1<<b7) * 2 }
	return fmt.Sprint(f())
}

func u0837() string {
	const c uint = 1<<b32 - 1<<b1
	return fmt.Sprint(c)
}

func u0838() string {
	s := []UP{3<<b1 | 1, 1}
	return fmt.Sprint(s)
}

func u0839() string {
	f := func() U32 { return 1<<b1 + 1 }
	return fmt.Sprint(f())
}

func u0840() string {
	m := map[int64]int{-1 << b33: 1}
	return fmt.Sprint(m)
}

func u0841() string {
	return fmt.Sprint(uintptr((1<<b32 - 1) >> b3))
}

func u0843() string {
	var a [4]I64
	a[1<<b1] = 1 << b7 >> 1
	return fmt.Sprint(a)
}

func u0849() string {
	return fmt.Sprint(f_uint(1 << b30))
}

func u0850() string {
	s := []int{1<<b16 | 1<<b3, 1}
	return fmt.Sprint(s)
}

func u0851() string {
	var a [4]int16
	a[1<<b1] = (1 << b8) - 1
	return fmt.Sprint(a)
}

func u0853() string {
	const c = (1<<b1 - 1) &^ 3
	var v int8 = c
	return fmt.Sprint(v)
}

func u0855() string {
	return fmt.Sprint(f_int32(1 << b3))
}

func u0857() string {
	var v int = (1<<b63 - 1) >> b3
	return fmt.Sprint(v)
}

func u0860() string {
	var v U32 = 2*(1<<b8) - 1
	return fmt.Sprint(v)
}

func u0862() string {
	f := func() uint64 { return 1 << (b40 - 1) }
	return fmt.Sprint(f())
}

func u0864() string {
	s := []int32{1 << (b15 - 1), 1}
	return fmt.Sprint(s)
}

func u0866() string {
	return fmt.Sprint(U64(1<<b8 + 1))
}

func u0867() string {
	x := I64(sv)
	return fmt.Sprint(x%(-1<<b1), x/(-1<<b1))
}

func u0868() string {
	m := map[uint16]int{(1<<b0 - 1) >> b3: 1}
	return fmt.Sprint(m)
}

func u0870() string {
	var v F64 = 1 << b3 * 3
	x := F64(sv)
	return fmt.Sprint(v, x*(1<<b3*3))
}

func u0871() string {
	x := uint8(sv)
	x *= 5 % (1 << b0)
	return fmt.Sprint(x)
}

func u0872() string {
	x := I64(sv)
	switch x {
	case (1 << b62) - 1:
		return "hit"
	}
	return "miss"
}

func u0873() string {
	n := uint(sv & 3)
	var v uint = (5 % (1 << b8)) << n
	return fmt.Sprint(v)
}

func u0874() string {
	x := uint(sv)
	if x != 1<<b30-1<<b1 {
		return "ne"
	}
	return "eq"
}

func u0876() string {
	s := []B8{2*(1<<b0) - 1, 1}
	return fmt.Sprint(s)
}

func u0877() string {
	x := uintptr(sv)
	return fmt.Sprint(x%(1<<b31-1<<b1), x/(1<<b31-1<<b1))
}

func u0879() string {
	var a [4]int8
	a[1<<b1] = (1<<b0 - 1) >> b3
	return fmt.Sprint(a)
}

func u0880() string {
	const c I64 = 0xFF << b0
	return fmt.Sprint(c)
}

func u0881() string {
	return fmt.Sprint(U32(1<<b0 - 1))
}

func u0883() string {
	s := []int{1 << b15 >> 1, 1}
	return fmt.Sprint(s)
}

func u0884() string {
	x := uint32(sv)
	return fmt.Sprint(x < 1<<b30|1<<b3, x == 1<<b30|1<<b3, x >= 1<<b30|1<<b3)
}

func u0885() string {
	v := struct{ a uintptr }{a: 3<<b32 | 1}
	return fmt.Sprint(v.a)
}

func u0886() string {
	x := int64(sv)
	return fmt.Sprint((1<<b15 | 1<<b3) * x)
}

func u0887() string {
	return fmt.Sprint(uint(1<<b8 | 1<<b3))
}

func u0888() string {
	const c U64 = (1<<b33 + 1<<b1) >> b1
	return fmt.Sprint(c)
}

func u0889() string {
	return fmt.Sprint(uint16(5 % (1 << b7)))
}

func u0895() string {
	s := []uintptr{1<<b3 + 1, 1}
	return fmt.Sprint(s)
}

func u0897() string {
	m := map[I16]int{1 << b7 >> 1: 1}
	return fmt.Sprint(m)
}

func u0898() string {
	var v int64 = 1<<b62 + 1
	return fmt.Sprint(v)
}

func u0899() string {
	x := uintptr(sv)
	return fmt.Sprint(x < (1<<b0)/3, x == (1<<b0)/3, x >= (1<<b0)/3)
}

func u0900() string {
	f := func() U32 { return 1<<b30 ^ 0x55 }
	return fmt.Sprint(f())
}

func u0901() string {
	x := UP(sv)
	return fmt.Sprint(x+1<<b31-1, (x|1<<b31)&(1<<b31))
}

func u0902() string {
	x := U64(sv)
	return fmt.Sprint(x &^ (1<<b7 ^ 0x55))
}

func u0904() string {
	var v U64 = (1 << b63) - 1
	return fmt.Sprint(v)
}

func u0905() string {
	n := uint(sv & 3)
	var v int32 = (-(1 << b8)) << n
	return fmt.Sprint(v)
}

func u0906() string {
	return fmt.Sprint(uint8(1 << b3 >> 1))
}

func u0907() string {
	f := func() uint64 { return 5 % (1 << b33) }
	return fmt.Sprint(f())
}

func u0908() string {
	x := I64(sv)
	return fmt.Sprint(x&1<<b62 ^ 0x55)
}

func u0909() string {
	x := int8(sv)
	return fmt.Sprint(x * 1 << b0 * 3)
}

func u0910() string {
	x := I64(sv)
	return fmt.Sprint(x%(-(1 << b40)), x/(-(1 << b40)))
}

func u0911() string {
	x := U32(sv)
	return fmt.Sprint(x - (1<<b32 - 1))
}

func u0912() string {
	var v float32 = 1<<b31 - 1
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b31-1))
}

func u0913() string {
	x := B8(sv)
	switch x {
	case 1<<b3 - 1:
		return "hit"
	}
	return "miss"
}

func u0914() string {
	x := U32(sv)
	if x != 1<<b3<<b1 {
		return "ne"
	}
	return "eq"
}

func u0915() string {
	var a [4]int64
	a[1<<b1] = -1 << b63
	return fmt.Sprint(a)
}

func u0916() string {
	x := int64(sv)
	return fmt.Sprint((3<<b7 | 1) + x)
}

func u0917() string {
	x := int(sv)
	x |= 1<<b7 + 1
	return fmt.Sprint(x)
}

func u0919() string {
	return fmt.Sprint(int64(1<<b3 - 1<<(b3-1)))
}

func u0920() string {
	m := map[UP]int{(1<<b0 - 1) >> b3: 1}
	return fmt.Sprint(m)
}

func u0921() string {
	f := func() I16 { return 2*(1<<b0) - 1 }
	return fmt.Sprint(f())
}

func u0924() string {
	x := int(sv)
	x |= (2 + 1<<b31) * 2
	return fmt.Sprint(x)
}

func u0926() string {
	s := []uint{1<<b32 | 1<<b3, 1}
	return fmt.Sprint(s)
}

func u0930() string {
	x := int8(sv)
	return fmt.Sprint((5 % (1 << b30)) &^ x)
}

func u0931() string {
	x := B8(sv)
	return fmt.Sprint(x+1<<b7-1-1, (x|1<<b7-1)&(1<<b7-1))
}

func u0932() string {
	x := int8(sv)
	return fmt.Sprint(x < (1<<b0-1)&^3, x == (1<<b0-1)&^3, x >= (1<<b0-1)&^3)
}

func u0933() string {
	x := int32(sv)
	if x != ^(1 << b0) {
		return "ne"
	}
	return "eq"
}

func u0934() string {
	const c = 1<<b40 + 1
	var v U64 = c
	return fmt.Sprint(v)
}

func u0937() string {
	n := uint(sv & 3)
	var v U64 = (1<<b63 | 1<<b3) << n
	return fmt.Sprint(v)
}

func u0938() string {
	const c I64 = 1<<b32 - 1
	return fmt.Sprint(c)
}

func u0939() string {
	x := int(sv)
	switch x {
	case (1<<b63 - 1) &^ 3:
		return "hit"
	}
	return "miss"
}

func u0941() string {
	var v F64 = (1<<b8 - 1) >> b3
	x := F64(sv)
	return fmt.Sprint(v, x*((1<<b8-1)>>b3))
}

func u0942() string {
	x := uint8(sv)
	return fmt.Sprint(x+1<<b3-1<<b1-1, (x|1<<b3-1<<b1)&(1<<b3-1<<b1))
}

func u0944() string {
	m := map[U64]int{3<<b31 | 1: 1}
	return fmt.Sprint(m)
}

func u0947() string {
	x := int32(sv)
	if x != (1<<b0-1)&^3 {
		return "ne"
	}
	return "eq"
}

func u0948() string {
	n := uint(sv & 3)
	var v int64 = (^(1 << b7)) >> n
	return fmt.Sprint(v)
}

func u0949() string {
	x := uint64(sv)
	return fmt.Sprint(x+1<<b0<<b1-1, (x|1<<b0<<b1)&(1<<b0<<b1))
}

func u0951() string {
	x := int32(sv)
	x += -1 << b16
	return fmt.Sprint(x)
}

func u0952() string {
	x := int8(sv)
	switch x {
	case (2 + 1<<b3) * 2:
		return "hit"
	}
	return "miss"
}

func u0953() string {
	const c = 1<<b15 - 1<<b1
	var v U64 = c
	return fmt.Sprint(v)
}

func u0954() string {
	x := UP(sv)
	return fmt.Sprint(x &^ 1 << (b16 - 1))
}

func u0955() string {
	x := uintptr(sv)
	switch x {
	case 1<<b63 - 1<<b1:
		return "hit"
	}
	return "miss"
}

func u0956() string {
	v := struct{ a U64 }{a: 1 << b8 * 3}
	return fmt.Sprint(v.a)
}

func u0958() string {
	x := uint8(sv)
	return fmt.Sprint((1<<b7 ^ 0x55) &^ x)
}

func u0959() string {
	x := I64(sv)
	switch x {
	case (1<<b32 - 1) >> b3:
		return "hit"
	}
	return "miss"
}

func u0962() string {
	var a [4]int32
	a[1<<b1] = 1<<b31 - 1
	return fmt.Sprint(a)
}

func u0964() string {
	return fmt.Sprint(int64(1<<b30 - 1<<b1))
}

func u0965() string {
	var v uintptr = 3<<b3 | 1
	return fmt.Sprint(v)
}

func u0968() string {
	var v F64 = -1 << b32
	x := F64(sv)
	return fmt.Sprint(v, x*(-1<<b32))
}

func u0969() string {
	var a [4]int32
	a[1<<b1] = 5 % (1 << b40)
	return fmt.Sprint(a)
}

func u0971() string {
	n := uint(sv & 3)
	var v int8 = ((1<<b3 - 1) &^ 3) >> n
	return fmt.Sprint(v)
}

func u0973() string {
	v := struct{ a int64 }{a: (1<<b40 - 1) &^ 3}
	return fmt.Sprint(v.a)
}

func u0975() string {
	m := map[UP]int{(1 << b62) - 1: 1}
	return fmt.Sprint(m)
}

func u0976() string {
	s := []uintptr{0xFF << b15, 1}
	return fmt.Sprint(s)
}

func u0978() string {
	const c = (1<<b33 + 1<<b1) >> b1
	var v uint64 = c
	return fmt.Sprint(v)
}

func u0981() string {
	n := uint(sv & 3)
	var v U64 = ((1<<b16 - 1) >> b3) >> n
	return fmt.Sprint(v)
}

func u0983() string {
	v := struct{ a int8 }{a: (1 << b7) / 3}
	return fmt.Sprint(v.a)
}

func u0984() string {
	const c = 2*(1<<b16) - 1
	var v uint = c
	return fmt.Sprint(v)
}

func u0985() string {
	x := int32(sv)
	switch x {
	case 5 % (1 << b3):
		return "hit"
	}
	return "miss"
}

func u0986() string {
	const c int = 1<<b63 - 1
	return fmt.Sprint(c)
}

func u0988() string {
	n := uint(sv & 3)
	var v uint8 = (5 % (1 << b33)) << n
	return fmt.Sprint(v)
}

func u0989() string {
	var v float32 = 1<<b8 ^ 0x55
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b8^0x55))
}

func u0991() string {
	var v float32 = 1 << b16 * 3
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b16*3))
}

func u0992() string {
	m := map[int16]int{-(1 << b15): 1}
	return fmt.Sprint(m)
}

func u0993() string {
	n := uint(sv & 3)
	var v U64 = ((1<<b33 + 1<<b1) >> b1) >> n
	return fmt.Sprint(v)
}

func u0994() string {
	var v float32 = 1 << b15 << b1
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b15<<b1))
}

func u0995() string {
	return fmt.Sprint(I64((1 << b33) - 1))
}

func u0997() string {
	return fmt.Sprint(int64((1 << b1) / 3))
}

func u0998() string {
	return fmt.Sprint(f_uint(2*(1<<b16) - 1))
}

func u0999() string {
	var a [4]int
	a[1<<b1] = -1 << b30
	return fmt.Sprint(a)
}

func u1000() string {
	x := int(sv)
	switch x {
	case ^(1 << b7):
		return "hit"
	}
	return "miss"
}

func u1001() string {
	x := int(sv)
	x += (1<<b33 - 1) &^ 3
	return fmt.Sprint(x)
}

func u1002() string {
	v := struct{ a int64 }{a: 5 % (1 << b0)}
	return fmt.Sprint(v.a)
}

func u1003() string {
	s := []int32{1 << b15 * 3, 1}
	return fmt.Sprint(s)
}

func u1004() string {
	x := int8(sv)
	return fmt.Sprint(x ^ 1<<b1 ^ 0x55)
}

func u1006() string {
	m := map[uint]int{5 % (1 << b0): 1}
	return fmt.Sprint(m)
}

func u1007() string {
	x := B8(sv)
	return fmt.Sprint(x ^ 1<<b3)
}

func u1008() string {
	var a [4]uint32
	a[1<<b1] = (1<<b30 - 1) >> b3
	return fmt.Sprint(a)
}

func u1009() string {
	x := uint64(sv)
	return fmt.Sprint(x%(1<<b62^0x55), x/(1<<b62^0x55))
}

func u1010() string {
	x := int8(sv)
	if x != (1<<b1-1)>>b3 {
		return "ne"
	}
	return "eq"
}

func u1012() string {
	f := func() U32 { return 2*(1<<b15) - 1 }
	return fmt.Sprint(f())
}

func u1013() string {
	x := uintptr(sv)
	return fmt.Sprint((3<<b15 | 1) - x)
}

func u1015() string {
	n := uint(sv & 3)
	var v int32 = (3<<b0 | 1) << n
	return fmt.Sprint(v)
}

func u1017() string {
	x := uintptr(sv)
	return fmt.Sprint(x + ((1<<b32 + 1<<b1) >> b1))
}

func u1019() string {
	x := int16(sv)
	return fmt.Sprint(x*1<<b31 - 1<<b1)
}

func u1020() string {
	x := uint64(sv)
	x &^= 1<<b40 | 1<<b3
	return fmt.Sprint(x)
}

func u1021() string {
	var v F64 = 1 << b3
	x := F64(sv)
	return fmt.Sprint(v, x*(1<<b3))
}

func u1022() string {
	x := uint8(sv)
	return fmt.Sprint(x+0xFF<<b0-1, (x|0xFF<<b0)&(0xFF<<b0))
}

func u1025() string {
	x := I64(sv)
	return fmt.Sprint(x+-1<<b40-1, (x|-1<<b40)&(-1<<b40))
}

func u1026() string {
	x := int32(sv)
	return fmt.Sprint(x < 1<<b7-1<<(b7-1), x == 1<<b7-1<<(b7-1), x >= 1<<b7-1<<(b7-1))
}

func u1027() string {
	v := struct{ a int }{a: 1 << b32}
	return fmt.Sprint(v.a)
}

func u1028() string {
	var v float32 = 1<<b40 - 1
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b40-1))
}

func u1029() string {
	return fmt.Sprint(f_int32(1<<b31 - 1<<b1))
}

func u1030() string {
	var a [4]U64
	a[1<<b1] = 1 << (b8 - 1)
	return fmt.Sprint(a)
}

func u1031() string {
	n := uint(sv & 3)
	var v int16 = ((1<<b8 - 1) &^ 3) >> n
	return fmt.Sprint(v)
}

func u1032() string {
	x := int(sv)
	switch x {
	case 1<<b31 - 1:
		return "hit"
	}
	return "miss"
}

func u1033() string {
	n := uint(sv & 3)
	var v uint16 = (2*(1<<b1) - 1) >> n
	return fmt.Sprint(v)
}

func u1035() string {
	f := func() U32 { return 2*(1<<b8) - 1 }
	return fmt.Sprint(f())
}

func u1038() string {
	x := int64(sv)
	return fmt.Sprint(x%(1<<b31>>1), x/(1<<b31>>1))
}

func u1039() string {
	x := int(sv)
	return fmt.Sprint(((1<<b31 - 1) >> b3) + x)
}

func u1040() string {
	f := func() I16 { return -1 << b7 }
	return fmt.Sprint(f())
}

func u1041() string {
	n := uint(sv & 3)
	var v uint = (1<<b30 - 1<<b1) << n
	return fmt.Sprint(v)
}

func u1044() string {
	x := int32(sv)
	return fmt.Sprint((1<<b3 | 1<<b3) - x)
}

func u1045() string {
	return fmt.Sprint(U64((1 << b63) / 3))
}

func u1046() string {
	n := uint(sv & 3)
	var v U64 = ((1<<b32 - 1) >> b3) >> n
	return fmt.Sprint(v)
}

func u1047() string {
	var v float64 = 1<<b8 - 1
	x := float64(sv)
	return fmt.Sprint(v, x*(1<<b8-1))
}

func u1048() string {
	x := uint16(sv)
	return fmt.Sprint(x ^ (1 << (b15 - 1)))
}

func u1049() string {
	n := uint(sv & 3)
	var v int = (1 << b40) >> n
	return fmt.Sprint(v)
}

func u1050() string {
	x := uint(sv)
	return fmt.Sprint(x+1<<b40<<b1-1, (x|1<<b40<<b1)&(1<<b40<<b1))
}

func u1052() string {
	m := map[uint64]int{3<<b32 | 1: 1}
	return fmt.Sprint(m)
}

func u1054() string {
	n := uint(sv & 3)
	var v uint32 = ((1<<b8 - 1) &^ 3) >> n
	return fmt.Sprint(v)
}

func u1055() string {
	return fmt.Sprint(f_int32(2*(1<<b16) - 1))
}

func u1059() string {
	const c int32 = 0xFF << b3
	return fmt.Sprint(c)
}

func u1060() string {
	var v float32 = 1<<b8 - 1<<b1
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b8-1<<b1))
}

func u1061() string {
	x := int(sv)
	return fmt.Sprint(x < 5%(1<<b15), x == 5%(1<<b15), x >= 5%(1<<b15))
}

func u1062() string {
	const c uint8 = 1<<b0 + 1
	return fmt.Sprint(c)
}

func u1063() string {
	return fmt.Sprint(f_uintptr((2 + 1<<b40) * 2))
}

func u1064() string {
	x := B8(sv)
	return fmt.Sprint(x | ((1<<b1 - 1) &^ 3))
}

func u1067() string {
	x := uint32(sv)
	return fmt.Sprint(x ^ 1<<b1 ^ 0x55)
}

func u1068() string {
	n := uint(sv & 3)
	var v U32 = (1 << b1 << b1) << n
	return fmt.Sprint(v)
}

func u1069() string {
	var v float64 = 1<<b7 + 1
	x := float64(sv)
	return fmt.Sprint(v, x*(1<<b7+1))
}

func u1070() string {
	f := func() uintptr { return 0xFF << b7 }
	return fmt.Sprint(f())
}

func u1071() string {
	x := uint(sv)
	return fmt.Sprint(x+0xFF<<b3-1, (x|0xFF<<b3)&(0xFF<<b3))
}

func u1072() string {
	x := uint32(sv)
	if x != 1<<b7>>1 {
		return "ne"
	}
	return "eq"
}

func u1073() string {
	n := uint(sv & 3)
	var v I64 = ((1<<b63 - 1) &^ 3) >> n
	return fmt.Sprint(v)
}

func u1074() string {
	x := int16(sv)
	switch x {
	case -(1 << b0):
		return "hit"
	}
	return "miss"
}

func u1075() string {
	x := uint64(sv)
	return fmt.Sprint(x+(1<<b1)/3-1, (x|(1<<b1)/3)&((1<<b1)/3))
}

func u1076() string {
	const c = 1<<b3 - 1
	var v int64 = c
	return fmt.Sprint(v)
}

func u1077() string {
	s := []uintptr{1<<b8 + 1, 1}
	return fmt.Sprint(s)
}

func u1078() string {
	m := map[int64]int{1 << (b63 - 1): 1}
	return fmt.Sprint(m)
}

func u1080() string {
	x := int64(sv)
	return fmt.Sprint(x < 1<<b63-1<<b1, x == 1<<b63-1<<b1, x >= 1<<b63-1<<b1)
}

func u1083() string {
	var v float32 = 0xFF << b32
	x := float32(sv)
	return fmt.Sprint(v, x*(0xFF<<b32))
}

func u1084() string {
	var v F64 = ^(1 << b0)
	x := F64(sv)
	return fmt.Sprint(v, x*(^(1 << b0)))
}

func u1085() string {
	n := uint(sv & 3)
	var v uint32 = ((1<<b16 - 1) >> b3) >> n
	return fmt.Sprint(v)
}

func u1086() string {
	return fmt.Sprint(f_uint32(1<<b31 - 1<<b1))
}

func u1087() string {
	const c uint32 = 1<<b31 | 1<<b3
	return fmt.Sprint(c)
}

func u1088() string {
	x := uintptr(sv)
	return fmt.Sprint(x+(1<<b3)-1-1, (x|(1<<b3)-1)&((1<<b3)-1))
}

func u1091() string {
	return fmt.Sprint(uintptr(1<<b8 - 1<<b1))
}

func u1092() string {
	const c UP = (1<<b31 + 1<<b1) >> b1
	return fmt.Sprint(c)
}

func u1093() string {
	s := []U64{(1<<b0 + 1<<b1) >> b1, 1}
	return fmt.Sprint(s)
}

func u1095() string {
	x := int64(sv)
	if x != -1<<b32 {
		return "ne"
	}
	return "eq"
}

func u1097() string {
	m := map[uintptr]int{(1<<b40 - 1) >> b3: 1}
	return fmt.Sprint(m)
}

func u1099() string {
	n := uint(sv & 3)
	var v uint8 = (1<<b8 - 1<<(b8-1)) >> n
	return fmt.Sprint(v)
}

func u1100() string {
	m := map[uint64]int{(1<<b7 - 1) >> b3: 1}
	return fmt.Sprint(m)
}

func u1101() string {
	x := U64(sv)
	return fmt.Sprint(x & (1<<b7 - 1<<(b7-1)))
}

func u1102() string {
	x := int64(sv)
	return fmt.Sprint(x%(2*(1<<b16)-1), x/(2*(1<<b16)-1))
}

func u1104() string {
	x := U64(sv)
	return fmt.Sprint(x%((2+1<<b15)*2), x/((2+1<<b15)*2))
}

func u1105() string {
	x := uint32(sv)
	x &^= 0xFF << b0
	return fmt.Sprint(x)
}

func u1106() string {
	return fmt.Sprint(uint32((2 + 1<<b8) * 2))
}

func u1107() string {
	m := map[U32]int{(1 << b30) - 1: 1}
	return fmt.Sprint(m)
}

func u1108() string {
	m := map[UP]int{1<<b31 - 1: 1}
	return fmt.Sprint(m)
}

func u1109() string {
	x := uint(sv)
	return fmt.Sprint(x%((2+1<<b31)*2), x/((2+1<<b31)*2))
}

func u1111() string {
	x := uint16(sv)
	x -= 1 << b0
	return fmt.Sprint(x)
}

func u1112() string {
	x := uintptr(sv)
	return fmt.Sprint(x ^ 1<<b62 - 1)
}

func u1114() string {
	s := []U64{1<<b33 + 1, 1}
	return fmt.Sprint(s)
}

func u1117() string {
	v := struct{ a uint }{a: (1 << b62) / 3}
	return fmt.Sprint(v.a)
}

func u1118() string {
	const c int = (1<<b30 - 1) &^ 3
	return fmt.Sprint(c)
}

func u1120() string {
	x := I64(sv)
	return fmt.Sprint((^(1 << b62)) | x)
}

func u1122() string {
	var v float64 = 1 << b3 >> 1
	x := float64(sv)
	return fmt.Sprint(v, x*(1<<b3>>1))
}

func u1124() string {
	m := map[int]int{1 << b16: 1}
	return fmt.Sprint(m)
}

func u1125() string {
	f := func() int32 { return 0xFF << b1 }
	return fmt.Sprint(f())
}

func u1126() string {
	m := map[int]int{^(1 << b33): 1}
	return fmt.Sprint(m)
}

func u1128() string {
	x := uint16(sv)
	return fmt.Sprint(x + ((1<<b1 - 1) >> b3))
}

func u1129() string {
	x := uint8(sv)
	return fmt.Sprint(x&1<<b7 - 1<<b1)
}

func u1130() string {
	x := uintptr(sv)
	return fmt.Sprint(x & (1<<b3 - 1) >> b3)
}

func u1131() string {
	var v float64 = (1 << b32) - 1
	x := float64(sv)
	return fmt.Sprint(v, x*((1<<b32)-1))
}

func u1133() string {
	return fmt.Sprint(f_U32(3<<b15 | 1))
}

func u1134() string {
	m := map[uint]int{(1 << b33) / 3: 1}
	return fmt.Sprint(m)
}

func u1135() string {
	x := uintptr(sv)
	if x != (1<<b8-1)&^3 {
		return "ne"
	}
	return "eq"
}

func u1137() string {
	x := U64(sv)
	switch x {
	case 1<<b33 - 1<<b1:
		return "hit"
	}
	return "miss"
}

func u1138() string {
	x := int64(sv)
	switch x {
	case 1 << b63 >> 1:
		return "hit"
	}
	return "miss"
}

func u1139() string {
	x := I64(sv)
	x &= (1 << b31) / 3
	return fmt.Sprint(x)
}

func u1140() string {
	n := uint(sv & 3)
	var v U32 = (5 % (1 << b1)) >> n
	return fmt.Sprint(v)
}

func u1141() string {
	const c = 5 % (1 << b8)
	var v int8 = c
	return fmt.Sprint(v)
}

func u1142() string {
	x := U64(sv)
	return fmt.Sprint(x * (1 << (b62 - 1)))
}

func u1143() string {
	const c I16 = (1<<b1 + 1<<b1) >> b1
	return fmt.Sprint(c)
}

func u1144() string {
	return fmt.Sprint(uint16(1<<b16 - 1))
}

func u1145() string {
	n := uint(sv & 3)
	var v I16 = (1 << b0) >> n
	return fmt.Sprint(v)
}

func u1146() string {
	return fmt.Sprint(int(3<<b31 | 1))
}

func u1147() string {
	x := int64(sv)
	switch x {
	case (1 << b40) - 1:
		return "hit"
	}
	return "miss"
}

func u1149() string {
	f := func() int64 { return ^(1 << b33) }
	return fmt.Sprint(f())
}

func u1151() string {
	var v F64 = 0xFF << b0
	x := F64(sv)
	return fmt.Sprint(v, x*(0xFF<<b0))
}

func u1152() string {
	x := int8(sv)
	switch x {
	case 2*(1<<b0) - 1:
		return "hit"
	}
	return "miss"
}

func u1153() string {
	v := struct{ a I64 }{a: 1<<b16 | 1<<b3}
	return fmt.Sprint(v.a)
}

func u1154() string {
	return fmt.Sprint(int64((1 << b16) / 3))
}

func u1155() string {
	x := UP(sv)
	return fmt.Sprint(x & (1<<b33 + 1<<b1) >> b1)
}

func u1156() string {
	var v float32 = 1<<b16 | 1<<b3
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b16|1<<b3))
}

func u1158() string {
	return fmt.Sprint(I16(^(1 << b7)))
}

func u1160() string {
	x := uint64(sv)
	if x != 1<<b16-1 {
		return "ne"
	}
	return "eq"
}

func u1161() string {
	x := uint16(sv)
	if x != 1<<(b8-1) {
		return "ne"
	}
	return "eq"
}

func u1164() string {
	n := uint(sv & 3)
	var v int = ((1<<b32 - 1) &^ 3) >> n
	return fmt.Sprint(v)
}

func u1166() string {
	const c I64 = 1 << b15 >> 1
	return fmt.Sprint(c)
}

func u1172() string {
	x := U64(sv)
	return fmt.Sprint(x &^ (1 << b3))
}

func u1173() string {
	var v I64 = 3<<b40 | 1
	return fmt.Sprint(v)
}

func u1175() string {
	x := int32(sv)
	return fmt.Sprint(x < 1<<b8-1, x == 1<<b8-1, x >= 1<<b8-1)
}

func u1178() string {
	x := uint(sv)
	return fmt.Sprint(x | (1<<b31 + 1))
}

func u1179() string {
	var v float64 = 1<<b0 | 1<<b3
	x := float64(sv)
	return fmt.Sprint(v, x*(1<<b0|1<<b3))
}

func u1183() string {
	x := U64(sv)
	if x != 1<<b30-1<<b1 {
		return "ne"
	}
	return "eq"
}

func u1184() string {
	x := U64(sv)
	if x != 3<<b32|1 {
		return "ne"
	}
	return "eq"
}

func u1185() string {
	x := I64(sv)
	return fmt.Sprint(x*1<<b40 ^ 0x55)
}

func u1186() string {
	x := uint(sv)
	x ^= 0xFF << b40
	return fmt.Sprint(x)
}

func u1187() string {
	x := U64(sv)
	return fmt.Sprint(((1 << b8) / 3) | x)
}

func u1188() string {
	m := map[int32]int{-1 << b15: 1}
	return fmt.Sprint(m)
}

func u1190() string {
	x := uint64(sv)
	return fmt.Sprint(x+1<<b62^0x55-1, (x|1<<b62^0x55)&(1<<b62^0x55))
}

func u1193() string {
	m := map[UP]int{(1<<b15 - 1) >> b3: 1}
	return fmt.Sprint(m)
}

func u1194() string {
	return fmt.Sprint(int(1<<b63 - 1))
}

func u1195() string {
	n := uint(sv & 3)
	var v B8 = ((1 << b8) - 1) >> n
	return fmt.Sprint(v)
}

func u1197() string {
	x := UP(sv)
	return fmt.Sprint(x+0xFF<<b8-1, (x|0xFF<<b8)&(0xFF<<b8))
}

func u1200() string {
	x := int64(sv)
	return fmt.Sprint(x+^(1<<b16)-1, (x|^(1<<b16))&(^(1 << b16)))
}

func u1201() string {
	f := func() I64 { return 2*(1<<b33) - 1 }
	return fmt.Sprint(f())
}

func u1202() string {
	n := uint(sv & 3)
	var v uintptr = ((2 + 1<<b33) * 2) << n
	return fmt.Sprint(v)
}

func u1203() string {
	v := struct{ a uint64 }{a: 1<<b16 - 1<<(b16-1)}
	return fmt.Sprint(v.a)
}

func u1207() string {
	x := int(sv)
	return fmt.Sprint(x < (1<<b0)/3, x == (1<<b0)/3, x >= (1<<b0)/3)
}

func u1208() string {
	x := U64(sv)
	return fmt.Sprint(x+(1<<b0-1)>>b3-1, (x|(1<<b0-1)>>b3)&((1<<b0-1)>>b3))
}

func u1209() string {
	var v F64 = -(1 << b40)
	x := F64(sv)
	return fmt.Sprint(v, x*(-(1 << b40)))
}

func u1211() string {
	s := []uint64{1<<b0 - 1, 1}
	return fmt.Sprint(s)
}

func u1214() string {
	const c = (1 << b40) / 3
	var v uintptr = c
	return fmt.Sprint(v)
}

func u1217() string {
	v := struct{ a uintptr }{a: 1<<b31 ^ 0x55}
	return fmt.Sprint(v.a)
}

func u1218() string {
	var v float64 = 1<<b31 | 1<<b3
	x := float64(sv)
	return fmt.Sprint(v, x*(1<<b31|1<<b3))
}

func u1220() string {
	x := uintptr(sv)
	return fmt.Sprint(x - (1<<b32 - 1))
}

func u1221() string {
	f := func() uint { return 5 % (1 << b0) }
	return fmt.Sprint(f())
}

func u1222() string {
	f := func() uintptr { return 1 << b7 >> 1 }
	return fmt.Sprint(f())
}

func u1223() string {
	x := int(sv)
	return fmt.Sprint(x%(1<<b31-1), x/(1<<b31-1))
}

func u1224() string {
	x := uint(sv)
	if x != (1<<b3)-1 {
		return "ne"
	}
	return "eq"
}

func u1226() string {
	return fmt.Sprint(int(1 << b8))
}

func u1227() string {
	x := uint8(sv)
	switch x {
	case 1<<b8 - 1<<b1:
		return "hit"
	}
	return "miss"
}

func u1229() string {
	var v F64 = (1<<b40 + 1<<b1) >> b1
	x := F64(sv)
	return fmt.Sprint(v, x*((1<<b40+1<<b1)>>b1))
}

func u1230() string {
	var v float32 = 1 << b63
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b63))
}

func u1233() string {
	s := []UP{(1 << b16) - 1, 1}
	return fmt.Sprint(s)
}

func u1234() string {
	x := int32(sv)
	x |= (1<<b31 + 1<<b1) >> b1
	return fmt.Sprint(x)
}

func u1236() string {
	x := uintptr(sv)
	if x != 5%(1<<b40) {
		return "ne"
	}
	return "eq"
}

func u1237() string {
	const c UP = 1<<b32 - 1<<b1
	return fmt.Sprint(c)
}

func u1238() string {
	x := U32(sv)
	return fmt.Sprint(x & 0xFF << b62)
}

func u1240() string {
	x := uint64(sv)
	x ^= (1 << b15) - 1
	return fmt.Sprint(x)
}

func u1242() string {
	n := uint(sv & 3)
	var v U32 = ((2 + 1<<b1) * 2) << n
	return fmt.Sprint(v)
}

func u1244() string {
	x := int32(sv)
	switch x {
	case 5 % (1 << b62):
		return "hit"
	}
	return "miss"
}

func u1246() string {
	var v F64 = -1 << b62
	x := F64(sv)
	return fmt.Sprint(v, x*(-1<<b62))
}

func u1247() string {
	var v uint = 1 << b0
	return fmt.Sprint(v)
}

func u1248() string {
	x := int16(sv)
	switch x {
	case 1<<b8 ^ 0x55:
		return "hit"
	}
	return "miss"
}

func u1249() string {
	const c I64 = 1<<b40 - 1<<b1
	return fmt.Sprint(c)
}

func u1250() string {
	x := uintptr(sv)
	switch x {
	case (1 << b32) / 3:
		return "hit"
	}
	return "miss"
}

func u1251() string {
	var v float64 = (1<<b0 + 1<<b1) >> b1
	x := float64(sv)
	return fmt.Sprint(v, x*((1<<b0+1<<b1)>>b1))
}

func u1253() string {
	n := uint(sv & 3)
	var v int64 = (1<<b33 ^ 0x55) << n
	return fmt.Sprint(v)
}

func u1254() string {
	x := int16(sv)
	return fmt.Sprint((1 << (b1 - 1)) + x)
}

func u1255() string {
	v := struct{ a I64 }{a: 1<<b33 - 1}
	return fmt.Sprint(v.a)
}

func u1257() string {
	m := map[U64]int{1 << b33: 1}
	return fmt.Sprint(m)
}

func u1260() string {
	x := uint32(sv)
	return fmt.Sprint(x < 1<<(b3-1), x == 1<<(b3-1), x >= 1<<(b3-1))
}

func u1262() string {
	s := []int{(1 << b40) / 3, 1}
	return fmt.Sprint(s)
}

func u1263() string {
	v := struct{ a I64 }{a: 2*(1<<b40) - 1}
	return fmt.Sprint(v.a)
}

func u1264() string {
	x := uint64(sv)
	switch x {
	case 2*(1<<b16) - 1:
		return "hit"
	}
	return "miss"
}

func u1267() string {
	v := struct{ a uintptr }{a: 1<<b7 - 1}
	return fmt.Sprint(v.a)
}

func u1269() string {
	const c = 1<<b0 + 1
	var v int = c
	return fmt.Sprint(v)
}

func u1271() string {
	x := uint32(sv)
	return fmt.Sprint(x < (1<<b32)/3, x == (1<<b32)/3, x >= (1<<b32)/3)
}

func u1272() string {
	x := I16(sv)
	x *= (1 << b15) - 1
	return fmt.Sprint(x)
}

func u1273() string {
	x := U64(sv)
	x -= (1<<b16 - 1) >> b3
	return fmt.Sprint(x)
}

func u1274() string {
	x := uint32(sv)
	return fmt.Sprint(((1 << b32) / 3) & x)
}

func u1275() string {
	return fmt.Sprint(f_int(1<<b1 ^ 0x55))
}

func u1277() string {
	v := struct{ a U64 }{a: 1 << b31 * 3}
	return fmt.Sprint(v.a)
}

func u1278() string {
	const c = 3<<b3 | 1
	var v int16 = c
	return fmt.Sprint(v)
}

func u1280() string {
	x := I16(sv)
	return fmt.Sprint(x & (5 % (1 << b31)))
}

func u1281() string {
	const c uintptr = 1<<b3 - 1<<b1
	return fmt.Sprint(c)
}

func u1282() string {
	x := uint32(sv)
	return fmt.Sprint((1<<b31 - 1) - x)
}

func u1288() string {
	m := map[uint]int{1<<b63 | 1<<b3: 1}
	return fmt.Sprint(m)
}

func u1289() string {
	x := int16(sv)
	return fmt.Sprint(x&^1<<b16 + 1)
}

func u1290() string {
	m := map[U32]int{1<<b8 | 1<<b3: 1}
	return fmt.Sprint(m)
}

func u1291() string {
	x := U64(sv)
	switch x {
	case 1 << b1 >> 1:
		return "hit"
	}
	return "miss"
}

func u1292() string {
	m := map[int16]int{-1 << b3: 1}
	return fmt.Sprint(m)
}

func u1293() string {
	f := func() int32 { return 0xFF << b0 }
	return fmt.Sprint(f())
}

func u1294() string {
	return fmt.Sprint(U64(1<<b33 - 1<<(b33-1)))
}

func u1295() string {
	f := func() int32 { return (1<<b8 + 1<<b1) >> b1 }
	return fmt.Sprint(f())
}

func u1297() string {
	s := []UP{0xFF << b3, 1}
	return fmt.Sprint(s)
}

func u1298() string {
	x := uint64(sv)
	x += 1 << b33 << b1
	return fmt.Sprint(x)
}

func u1299() string {
	var v float32 = ^(1 << b40)
	x := float32(sv)
	return fmt.Sprint(v, x*(^(1 << b40)))
}

func u1300() string {
	n := uint(sv & 3)
	var v U64 = (1<<b15 + 1) >> n
	return fmt.Sprint(v)
}

func u1301() string {
	n := uint(sv & 3)
	var v U64 = (1 << b15) << n
	return fmt.Sprint(v)
}

func u1302() string {
	x := U32(sv)
	return fmt.Sprint(x&1<<b62 ^ 0x55)
}

func u1303() string {
	x := uint64(sv)
	return fmt.Sprint(x%(1<<b63+1), x/(1<<b63+1))
}

func u1304() string {
	var v I64 = ^(1 << b0)
	return fmt.Sprint(v)
}

func u1306() string {
	var v U64 = (1<<b7 - 1) &^ 3
	return fmt.Sprint(v)
}

func u1308() string {
	m := map[uint64]int{1 << b31: 1}
	return fmt.Sprint(m)
}

func u1309() string {
	var v F64 = 1<<b1 - 1
	x := F64(sv)
	return fmt.Sprint(v, x*(1<<b1-1))
}

func u1311() string {
	var a [4]I64
	a[1<<b1] = 1<<b0 - 1<<b1
	return fmt.Sprint(a)
}

func u1312() string {
	v := struct{ a int }{a: 1<<b16 | 1<<b3}
	return fmt.Sprint(v.a)
}

func u1313() string {
	n := uint(sv & 3)
	var v uint64 = (1 << (b33 - 1)) << n
	return fmt.Sprint(v)
}

func u1314() string {
	return fmt.Sprint(f_uintptr((1<<b62 - 1) &^ 3))
}

func u1315() string {
	return fmt.Sprint(int64(1<<b33 - 1))
}

func u1316() string {
	x := UP(sv)
	return fmt.Sprint((1<<b40 - 1) - x)
}

func u1317() string {
	x := uint(sv)
	return fmt.Sprint((1<<b31 - 1<<b1) ^ x)
}

func u1318() string {
	n := uint(sv & 3)
	var v uint32 = ((2 + 1<<b16) * 2) << n
	return fmt.Sprint(v)
}

func u1319() string {
	const c = 1<<b15 | 1<<b3
	var v int = c
	return fmt.Sprint(v)
}

func u1321() string {
	return fmt.Sprint(f_int64(-(1 << b15)))
}

func u1322() string {
	n := uint(sv & 3)
	var v uint = (1<<b40 + 1) << n
	return fmt.Sprint(v)
}

func u1323() string {
	x := int(sv)
	return fmt.Sprint(x+1<<b1-1, (x|1<<b1)&(1<<b1))
}

func u1324() string {
	const c = 1 << b15 * 3
	var v int = c
	return fmt.Sprint(v)
}

func u1327() string {
	v := struct{ a U32 }{a: 2*(1<<b30) - 1}
	return fmt.Sprint(v.a)
}

func u1328() string {
	x := uintptr(sv)
	x &^= 3<<b7 | 1
	return fmt.Sprint(x)
}

func u1329() string {
	const c = 1<<b15 - 1<<b1
	var v uint16 = c
	return fmt.Sprint(v)
}

func u1330() string {
	const c U32 = (2 + 1<<b1) * 2
	return fmt.Sprint(c)
}

func u1331() string {
	x := UP(sv)
	return fmt.Sprint(x%(5%(1<<b7)), x/(5%(1<<b7)))
}

func u1336() string {
	var v uint8 = 5 % (1 << b0)
	return fmt.Sprint(v)
}

func u1337() string {
	f := func() int32 { return (1 << b15) / 3 }
	return fmt.Sprint(f())
}

func u1338() string {
	return fmt.Sprint(B8(1<<b3 + 1))
}

func u1340() string {
	var v uint8 = 2*(1<<b7) - 1
	return fmt.Sprint(v)
}

func u1341() string {
	v := struct{ a int64 }{a: 1<<b33 | 1<<b3}
	return fmt.Sprint(v.a)
}

func u1342() string {
	x := uint64(sv)
	return fmt.Sprint(x+1<<b3-1-1, (x|1<<b3-1)&(1<<b3-1))
}

func u1345() string {
	v := struct{ a int32 }{a: 1<<b16 - 1<<b1}
	return fmt.Sprint(v.a)
}

func u1346() string {
	var v uint32 = 1<<b1 | 1<<b3
	return fmt.Sprint(v)
}

func u1347() string {
	x := uint16(sv)
	switch x {
	case 1<<b1 - 1<<(b1-1):
		return "hit"
	}
	return "miss"
}

func u1348() string {
	x := int(sv)
	return fmt.Sprint(x < 1<<b3+1, x == 1<<b3+1, x >= 1<<b3+1)
}

func u1349() string {
	x := uint32(sv)
	return fmt.Sprint(x < 1<<b0, x == 1<<b0, x >= 1<<b0)
}

func u1350() string {
	const c = 1<<b31 + 1
	var v U32 = c
	return fmt.Sprint(v)
}

func u1351() string {
	var v F64 = 1<<b0 | 1<<b3
	x := F64(sv)
	return fmt.Sprint(v, x*(1<<b0|1<<b3))
}

func u1352() string {
	n := uint(sv & 3)
	var v int32 = ((1<<b1 - 1) &^ 3) << n
	return fmt.Sprint(v)
}

func u1354() string {
	m := map[UP]int{1 << (b33 - 1): 1}
	return fmt.Sprint(m)
}

func u1357() string {
	var a [4]uint16
	a[1<<b1] = 1 << b15
	return fmt.Sprint(a)
}

func u1358() string {
	s := []B8{(1 << b1) - 1, 1}
	return fmt.Sprint(s)
}

func u1359() string {
	x := uint64(sv)
	return fmt.Sprint((2*(1<<b15) - 1) &^ x)
}

func u1360() string {
	v := struct{ a uint }{a: 1<<b31 - 1}
	return fmt.Sprint(v.a)
}

func u1361() string {
	m := map[I64]int{1<<b3 ^ 0x55: 1}
	return fmt.Sprint(m)
}

func u1363() string {
	return fmt.Sprint(f_uint32(1<<b8 + 1))
}

func u1366() string {
	f := func() uint { return 5 % (1 << b8) }
	return fmt.Sprint(f())
}

func u1367() string {
	n := uint(sv & 3)
	var v int = (3<<b30 | 1) << n
	return fmt.Sprint(v)
}

func u1368() string {
	x := int16(sv)
	return fmt.Sprint(x &^ ((2 + 1<<b8) * 2))
}

func u1370() string {
	x := int(sv)
	return fmt.Sprint(x+(1<<b30)-1-1, (x|(1<<b30)-1)&((1<<b30)-1))
}

func u1371() string {
	var v B8 = (2 + 1<<b1) * 2
	return fmt.Sprint(v)
}

func u1372() string {
	x := I64(sv)
	return fmt.Sprint(x < (1<<b63)/3, x == (1<<b63)/3, x >= (1<<b63)/3)
}

func u1373() string {
	const c I16 = 1<<b3 - 1<<b1
	return fmt.Sprint(c)
}

func u1374() string {
	v := struct{ a uint16 }{a: 1<<b7 - 1}
	return fmt.Sprint(v.a)
}

func u1375() string {
	x := UP(sv)
	x |= (1<<b30 - 1) >> b3
	return fmt.Sprint(x)
}

func u1376() string {
	x := int64(sv)
	return fmt.Sprint((1<<b63 - 1) - x)
}

func u1378() string {
	var v F64 = 3<<b40 | 1
	x := F64(sv)
	return fmt.Sprint(v, x*(3<<b40|1))
}

func u1381() string {
	var v F64 = 1<<b7 ^ 0x55
	x := F64(sv)
	return fmt.Sprint(v, x*(1<<b7^0x55))
}

func u1384() string {
	return fmt.Sprint(f_uint64(1 << b62 >> 1))
}

func u1385() string {
	n := uint(sv & 3)
	var v uint32 = (1<<b3 ^ 0x55) >> n
	return fmt.Sprint(v)
}

func u1386() string {
	s := []U32{1 << (b15 - 1), 1}
	return fmt.Sprint(s)
}

func u1387() string {
	var v U32 = 1 << b3 * 3
	return fmt.Sprint(v)
}

func u1389() string {
	const c int64 = 1 << b32 >> 1
	return fmt.Sprint(c)
}

func u1391() string {
	const c uint = 1<<b62 - 1<<b1
	return fmt.Sprint(c)
}

func u1392() string {
	const c UP = (2 + 1<<b3) * 2
	return fmt.Sprint(c)
}

func u1393() string {
	x := int64(sv)
	return fmt.Sprint(x%((2+1<<b30)*2), x/((2+1<<b30)*2))
}

func u1394() string {
	const c uint64 = (1<<b7 + 1<<b1) >> b1
	return fmt.Sprint(c)
}

func u1395() string {
	var v int64 = (1<<b62 + 1<<b1) >> b1
	return fmt.Sprint(v)
}

func u1396() string {
	var v float64 = 2*(1<<b30) - 1
	x := float64(sv)
	return fmt.Sprint(v, x*(2*(1<<b30)-1))
}

func u1397() string {
	x := int64(sv)
	x -= 1 << b8 * 3
	return fmt.Sprint(x)
}

func u1398() string {
	var v int64 = 3<<b16 | 1
	return fmt.Sprint(v)
}

func u1399() string {
	x := int(sv)
	return fmt.Sprint(x | (1 << b31 >> 1))
}

func u1400() string {
	v := struct{ a int64 }{a: 1<<b16 ^ 0x55}
	return fmt.Sprint(v.a)
}

func u1404() string {
	x := int64(sv)
	return fmt.Sprint(x%(1<<b62), x/(1<<b62))
}

func u1408() string {
	m := map[int]int{(1 << b63) - 1: 1}
	return fmt.Sprint(m)
}

func u1409() string {
	f := func() UP { return 1 << b0 << b1 }
	return fmt.Sprint(f())
}

func u1411() string {
	var v float64 = (2 + 1<<b33) * 2
	x := float64(sv)
	return fmt.Sprint(v, x*((2+1<<b33)*2))
}

func u1412() string {
	v := struct{ a uint32 }{a: 1 << b8}
	return fmt.Sprint(v.a)
}

func u1414() string {
	n := uint(sv & 3)
	var v int = (1 << b62 >> 1) >> n
	return fmt.Sprint(v)
}

func u1415() string {
	x := U64(sv)
	return fmt.Sprint(x < 2*(1<<b31)-1, x == 2*(1<<b31)-1, x >= 2*(1<<b31)-1)
}

func u1417() string {
	x := int(sv)
	return fmt.Sprint(x ^ (2*(1<<b32) - 1))
}

func u1418() string {
	x := int32(sv)
	return fmt.Sprint(x | (0xFF << b3))
}

func u1419() string {
	x := uintptr(sv)
	return fmt.Sprint(x+1<<b0>>1-1, (x|1<<b0>>1)&(1<<b0>>1))
}

func u1422() string {
	x := uint(sv)
	x += (1<<b40 - 1) &^ 3
	return fmt.Sprint(x)
}

func u1424() string {
	m := map[I64]int{(2 + 1<<b8) * 2: 1}
	return fmt.Sprint(m)
}

func u1425() string {
	const c I16 = ^(1 << b0)
	return fmt.Sprint(c)
}

func u1427() string {
	var a [4]I64
	a[1<<b1] = (2 + 1<<b30) * 2
	return fmt.Sprint(a)
}

func u1429() string {
	const c = 1<<b30 + 1
	var v int = c
	return fmt.Sprint(v)
}

func u1435() string {
	x := int16(sv)
	switch x {
	case 1<<b3 ^ 0x55:
		return "hit"
	}
	return "miss"
}

func u1436() string {
	x := uint64(sv)
	x &= 2*(1<<b40) - 1
	return fmt.Sprint(x)
}

func u1437() string {
	return fmt.Sprint(f_int64((1<<b1 - 1) >> b3))
}

func u1438() string {
	var v float64 = 1<<b30 | 1<<b3
	x := float64(sv)
	return fmt.Sprint(v, x*(1<<b30|1<<b3))
}

func u1442() string {
	x := uint(sv)
	return fmt.Sprint(x < 0xFF<<b40, x == 0xFF<<b40, x >= 0xFF<<b40)
}

func u1445() string {
	const c int16 = 1<<b7 - 1<<(b7-1)
	return fmt.Sprint(c)
}

func u1446() string {
	x := uint16(sv)
	switch x {
	case (1<<b1 - 1) >> b3:
		return "hit"
	}
	return "miss"
}

func u1448() string {
	return fmt.Sprint(f_uint64(0xFF << b3))
}

func u1449() string {
	return fmt.Sprint(int32((1<<b30 + 1<<b1) >> b1))
}

func u1450() string {
	s := []uint{1<<b16 - 1<<b1, 1}
	return fmt.Sprint(s)
}

func u1451() string {
	return fmt.Sprint(int8((1<<b3 - 1) &^ 3))
}

func u1452() string {
	f := func() int64 { return 1 << b7 >> 1 }
	return fmt.Sprint(f())
}

func u1453() string {
	x := I16(sv)
	return fmt.Sprint(x < 5%(1<<b63), x == 5%(1<<b63), x >= 5%(1<<b63))
}

func u1455() string {
	x := I64(sv)
	return fmt.Sprint(x%((1<<b30+1<<b1)>>b1), x/((1<<b30+1<<b1)>>b1))
}

func u1456() string {
	s := []uint64{1<<b63 + 1, 1}
	return fmt.Sprint(s)
}

func u1457() string {
	const c B8 = 1 << (b1 - 1)
	return fmt.Sprint(c)
}

func u1460() string {
	x := int16(sv)
	switch x {
	case -1 << b15:
		return "hit"
	}
	return "miss"
}

func u1465() string {
	x := I16(sv)
	if x != (1<<b3)/3 {
		return "ne"
	}
	return "eq"
}

func u1466() string {
	const c uint = (1<<b15 + 1<<b1) >> b1
	return fmt.Sprint(c)
}

func u1467() string {
	x := int64(sv)
	return fmt.Sprint(((1<<b63 + 1<<b1) >> b1) | x)
}

func u1468() string {
	n := uint(sv & 3)
	var v uint32 = (1<<b1 - 1) << n
	return fmt.Sprint(v)
}

func u1472() string {
	n := uint(sv & 3)
	var v uint32 = ((1<<b15 + 1<<b1) >> b1) >> n
	return fmt.Sprint(v)
}

func u1475() string {
	s := []int64{1 << b16, 1}
	return fmt.Sprint(s)
}

func u1476() string {
	x := uint32(sv)
	x *= 1<<b15 | 1<<b3
	return fmt.Sprint(x)
}

func u1477() string {
	n := uint(sv & 3)
	var v uint = (1<<b8 | 1<<b3) >> n
	return fmt.Sprint(v)
}

func u1478() string {
	return fmt.Sprint(f_U64(1 << b40 << b1))
}

func u1481() string {
	x := I64(sv)
	if x != (1<<b30)/3 {
		return "ne"
	}
	return "eq"
}

func u1484() string {
	n := uint(sv & 3)
	var v int64 = ((1<<b62 - 1) &^ 3) >> n
	return fmt.Sprint(v)
}

func u1485() string {
	x := uint32(sv)
	return fmt.Sprint(x+(1<<b1-1)&^3-1, (x|(1<<b1-1)&^3)&((1<<b1-1)&^3))
}

func u1486() string {
	f := func() int8 { return 1<<b7 - 1<<(b7-1) }
	return fmt.Sprint(f())
}

func u1488() string {
	x := I64(sv)
	return fmt.Sprint(x * -1 << b63)
}

func u1492() string {
	n := uint(sv & 3)
	var v I64 = ((1<<b63 + 1<<b1) >> b1) << n
	return fmt.Sprint(v)
}

func u1493() string {
	x := uint64(sv)
	return fmt.Sprint(x ^ (1<<b1 | 1<<b3))
}

func u1494() string {
	x := uint32(sv)
	return fmt.Sprint(x | (1<<b8 - 1<<(b8-1)))
}

func u1495() string {
	var v float32 = (2 + 1<<b8) * 2
	x := float32(sv)
	return fmt.Sprint(v, x*((2+1<<b8)*2))
}

func u1497() string {
	n := uint(sv & 3)
	var v UP = (1<<b0 - 1) << n
	return fmt.Sprint(v)
}

func u1498() string {
	v := struct{ a uint }{a: 5 % (1 << b7)}
	return fmt.Sprint(v.a)
}

func u1499() string {
	x := U32(sv)
	return fmt.Sprint(x < (1<<b31-1)>>b3, x == (1<<b31-1)>>b3, x >= (1<<b31-1)>>b3)
}

func u1500() string {
	const c = 1 << b0 << b1
	var v uint64 = c
	return fmt.Sprint(v)
}

func u1502() string {
	x := int32(sv)
	x &^= (2 + 1<<b3) * 2
	return fmt.Sprint(x)
}

func u1503() string {
	n := uint(sv & 3)
	var v I64 = ((1<<b33 + 1<<b1) >> b1) << n
	return fmt.Sprint(v)
}

func u1504() string {
	n := uint(sv & 3)
	var v I64 = (5 % (1 << b40)) << n
	return fmt.Sprint(v)
}

func u1505() string {
	x := I16(sv)
	if x != (2+1<<b7)*2 {
		return "ne"
	}
	return "eq"
}

func u1506() string {
	v := struct{ a int32 }{a: 2*(1<<b15) - 1}
	return fmt.Sprint(v.a)
}

func u1507() string {
	x := uint8(sv)
	if x != 5%(1<<b15) {
		return "ne"
	}
	return "eq"
}

func u1509() string {
	var v float32 = 1 << b63 << b1
	x := float32(sv)
	return fmt.Sprint(v, x*(1<<b63<<b1))
}

func u1512() string {
	m := map[U64]int{1 << b8 >> 1: 1}
	return fmt.Sprint(m)
}

func u1513() string {
	v := struct{ a I64 }{a: 1<<b8 + 1}
	return fmt.Sprint(v.a)
}

func u1514() string {
	return fmt.Sprint(U64(1<<b3 ^ 0x55))
}

func u1516() string {
	x := I16(sv)
	return fmt.Sprint(x &^ (1<<b1 - 1))
}

func u1517() string {
	return fmt.Sprint(U32(2*(1<<b7) - 1))
}

func u1518() string {
	x := int8(sv)
	return fmt.Sprint(x&(1<<b1) - 1)
}

func u1521() string {
	s := []uint8{(1<<b7 - 1) &^ 3, 1}
	return fmt.Sprint(s)
}

func u1524() string {
	var v int16 = 1<<b1 - 1<<b1
	return fmt.Sprint(v)
}

func u1527() string {
	x := U64(sv)
	return fmt.Sprint(x+1<<(b7-1)-1, (x|1<<(b7-1))&(1<<(b7-1)))
}

func u1528() string {
	n := uint(sv & 3)
	var v int32 = (5 % (1 << b31)) << n
	return fmt.Sprint(v)
}

func u1531() string {
	s := []uint8{2*(1<<b1) - 1, 1}
	return fmt.Sprint(s)
}

func u1534() string {
	n := uint(sv & 3)
	var v int32 = (-1 << b1) << n
	return fmt.Sprint(v)
}

func u1535() string {
	var v uint = (1 << b8) / 3
	return fmt.Sprint(v)
}

func u1536() string {
	return fmt.Sprint(uint32((1 << b30) - 1))
}

func u1537() string {
	return fmt.Sprint(f_uint(1 << (b62 - 1)))
}

func u1538() string {
	f := func() U64 { return 5 % (1 << b1) }
	return fmt.Sprint(f())
}

func u1539() string {
	var v F64 = (2 + 1<<b33) * 2
	x := F64(sv)
	return fmt.Sprint(v, x*((2+1<<b33)*2))
}

func u1540() string {
	m := map[int]int{(1<<b0 - 1) &^ 3: 1}
	return fmt.Sprint(m)
}

func u1541() string {
	x := int8(sv)
	return fmt.Sprint(x+(2+1<<b0)*2-1, (x|(2+1<<b0)*2)&((2+1<<b0)*2))
}

func u1543() string {
	x := uint64(sv)
	if x != (2+1<<b7)*2 {
		return "ne"
	}
	return "eq"
}

func u1544() string {
	x := uint(sv)
	return fmt.Sprint(x < 1<<b62-1<<(b62-1), x == 1<<b62-1<<(b62-1), x >= 1<<b62-1<<(b62-1))
}

func u1545() string {
	x := uint8(sv)
	return fmt.Sprint(x+(1<<b3+1<<b1)>>b1-1, (x|(1<<b3+1<<b1)>>b1)&((1<<b3+1<<b1)>>b1))
}

func u1546() string {
	x := U64(sv)
	return fmt.Sprint(x&^1<<b33 - 1<<b1)
}

func u1547() string {
	s := []UP{1 << (b30 - 1), 1}
	return fmt.Sprint(s)
}

func u1549() string {
	return fmt.Sprint(f_uint32(1 << (b7 - 1)))
}

func u1550() string {
	const c = 1<<b16 | 1<<b3
	var v U32 = c
	return fmt.Sprint(v)
}

func u1551() string {
	var a [4]U64
	a[1<<b1] = 3<<b15 | 1
	return fmt.Sprint(a)
}

func u1552() string {
	x := int16(sv)
	if x != 5%(1<<b33) {
		return "ne"
	}
	return "eq"
}

func u1553() string {
	x := uintptr(sv)
	return fmt.Sprint(x < (1<<b15-1)>>b3, x == (1<<b15-1)>>b3, x >= (1<<b15-1)>>b3)
}

func u1555() string {
	return fmt.Sprint(I64(1 << b15 >> 1))
}

func u1558() string {
	const c int32 = 1 << b15 * 3
	return fmt.Sprint(c)
}

func u1559() string {
	x := U64(sv)
	return fmt.Sprint(x%((1<<b32-1)&^3), x/((1<<b32-1)&^3))
}

func u1560() string {
	x := uintptr(sv)
	if x != 1<<b31-1 {
		return "ne"
	}
	return "eq"
}

func u1561() string {
	var v float32 = 2*(1<<b3) - 1
	x := float32(sv)
	return fmt.Sprint(v, x*(2*(1<<b3)-1))
}

func u1562() string {
	const c int64 = -(1 << b40)
	return fmt.Sprint(c)
}

func u1564() string {
	return fmt.Sprint(int8(5 % (1 << b31)))
}

func u1565() string {
	n := uint(sv & 3)
	var v U64 = (1<<b31 - 1) >> n
	return fmt.Sprint(v)
}

func u1566() string {
	n := uint(sv & 3)
	var v UP = ((1<<b16 - 1) >> b3) >> n
	return fmt.Sprint(v)
}

func u1567() string {
	x := uint64(sv)
	return fmt.Sprint(x+0xFF<<b33-1, (x|0xFF<<b33)&(0xFF<<b33))
}

func u1568() string {
	const c uint16 = 1 << b7 * 3
	return fmt.Sprint(c)
}

func u1570() string {
	x := U64(sv)
	return fmt.Sprint(((1 << b63) / 3) | x)
}

func u1571() string {
	x := uintptr(sv)
	return fmt.Sprint((1 << b30 * 3) ^ x)
}

func u1572() string {
	var a [4]uint32
	a[1<<b1] = 1 << b8 >> 1
	return fmt.Sprint(a)
}

func u1573() string {
	x := int64(sv)
	return fmt.Sprint(x + -1<<b0)
}

func u1574() string {
	f := func() int16 { return 1<<b1 | 1<<b3 }
	return fmt.Sprint(f())
}

func u1575() string {
	x := uintptr(sv)
	return fmt.Sprint(x+(2+1<<b8)*2-1, (x|(2+1<<b8)*2)&((2+1<<b8)*2))
}

func u1576() string {
	const c I16 = 1 << b1 << b1
	return fmt.Sprint(c)
}

func u1578() string {
	n := uint(sv & 3)
	var v U32 = ((1<<b8 - 1) &^ 3) >> n
	return fmt.Sprint(v)
}

func u1582() string {
	return fmt.Sprint(uint(1<<b1 + 1))
}

func u1583() string {
	var a [4]int32
	a[1<<b1] = -1 << b16
	return fmt.Sprint(a)
}

func u1584() string {
	x := uint(sv)
	if x != 2*(1<<b16)-1 {
		return "ne"
	}
	return "eq"
}

func u1585() string {
	var v float64 = (1 << b3) / 3
	x := float64(sv)
	return fmt.Sprint(v, x*((1<<b3)/3))
}

func u1586() string {
	var v float32 = (1<<b31 - 1) >> b3
	x := float32(sv)
	return fmt.Sprint(v, x*((1<<b31-1)>>b3))
}

func u1590() string {
	x := uintptr(sv)
	return fmt.Sprint(x < 1<<b0^0x55, x == 1<<b0^0x55, x >= 1<<b0^0x55)
}

func u1591() string {
	var v int32 = (1 << b15) / 3
	return fmt.Sprint(v)
}

func u1592() string {
	return fmt.Sprint(f_uint16(0xFF << b0))
}

func u1593() string {
	const c uint32 = 0xFF << b1
	return fmt.Sprint(c)
}

func u1594() string {
	x := int64(sv)
	return fmt.Sprint(x+(2+1<<b16)*2-1, (x|(2+1<<b16)*2)&((2+1<<b16)*2))
}

func u1595() string {
	m := map[I16]int{1 << b8 * 3: 1}
	return fmt.Sprint(m)
}

func u1598() string {
	return fmt.Sprint(int64(-(1 << b30)))
}

func u1599() string {
	const c uint32 = 1 << b31
	return fmt.Sprint(c)
}

func u1600() string {
	f := func() uint16 { return 5 % (1 << b7) }
	return fmt.Sprint(f())
}

func main() {
	show(2, u0002)
	show(5, u0005)
	show(6, u0006)
	show(8, u0008)
	show(12, u0012)
	show(14, u0014)
	show(15, u0015)
	show(17, u0017)
	show(19, u0019)
	show(21, u0021)
	show(22, u0022)
	show(23, u0023)
	show(24, u0024)
	show(28, u0028)
	show(29, u0029)
	show(30, u0030)
	show(32, u0032)
	show(33, u0033)
	show(34, u0034)
	show(35, u0035)
	show(36, u0036)
	show(37, u0037)
	show(38, u0038)
	show(39, u0039)
	show(40, u0040)
	show(41, u0041)
	show(42, u0042)
	show(43, u0043)
	show(44, u0044)
	show(46, u0046)
	show(47, u0047)
	show(48, u0048)
	show(49, u0049)
	show(50, u0050)
	show(52, u0052)
	show(57, u0057)
	show(58, u0058)
	show(60, u0060)
	show(62, u0062)
	show(63, u0063)
	show(64, u0064)
	show(65, u0065)
	show(66, u0066)
	show(67, u0067)
	show(68, u0068)
	show(69, u0069)
	show(70, u0070)
	show(71, u0071)
	show(72, u0072)
	show(73, u0073)
	show(74, u0074)
	show(75, u0075)
	show(76, u0076)
	show(78, u0078)
	show(83, u0083)
	show(84, u0084)
	show(85, u0085)
	show(86, u0086)
	show(87, u0087)
	show(88, u0088)
	show(90, u0090)
	show(91, u0091)
	show(92, u0092)
	show(94, u0094)
	show(96, u0096)
	show(100, u0100)
	show(101, u0101)
	show(103, u0103)
	show(104, u0104)
	show(105, u0105)
	show(106, u0106)
	show(107, u0107)
	show(108, u0108)
	show(110, u0110)
	show(113, u0113)
	show(114, u0114)
	show(116, u0116)
	show(118, u0118)
	show(119, u0119)
	show(120, u0120)
	show(121, u0121)
	show(122, u0122)
	show(123, u0123)
	show(124, u0124)
	show(125, u0125)
	show(126, u0126)
	show(127, u0127)
	show(130, u0130)
	show(131, u0131)
	show(133, u0133)
	show(135, u0135)
	show(137, u0137)
	show(138, u0138)
	show(140, u0140)
	show(141, u0141)
	show(142, u0142)
	show(143, u0143)
	show(144, u0144)
	show(146, u0146)
	show(147, u0147)
	show(149, u0149)
	show(150, u0150)
	show(152, u0152)
	show(153, u0153)
	show(154, u0154)
	show(155, u0155)
	show(156, u0156)
	show(157, u0157)
	show(158, u0158)
	show(159, u0159)
	show(160, u0160)
	show(161, u0161)
	show(162, u0162)
	show(163, u0163)
	show(164, u0164)
	show(165, u0165)
	show(166, u0166)
	show(167, u0167)
	show(168, u0168)
	show(169, u0169)
	show(170, u0170)
	show(171, u0171)
	show(173, u0173)
	show(174, u0174)
	show(178, u0178)
	show(179, u0179)
	show(181, u0181)
	show(182, u0182)
	show(183, u0183)
	show(184, u0184)
	show(186, u0186)
	show(187, u0187)
	show(188, u0188)
	show(189, u0189)
	show(191, u0191)
	show(195, u0195)
	show(197, u0197)
	show(198, u0198)
	show(200, u0200)
	show(201, u0201)
	show(202, u0202)
	show(203, u0203)
	show(205, u0205)
	show(206, u0206)
	show(208, u0208)
	show(210, u0210)
	show(213, u0213)
	show(215, u0215)
	show(217, u0217)
	show(218, u0218)
	show(222, u0222)
	show(227, u0227)
	show(229, u0229)
	show(230, u0230)
	show(232, u0232)
	show(234, u0234)
	show(236, u0236)
	show(240, u0240)
	show(241, u0241)
	show(243, u0243)
	show(245, u0245)
	show(249, u0249)
	show(250, u0250)
	show(251, u0251)
	show(252, u0252)
	show(253, u0253)
	show(254, u0254)
	show(256, u0256)
	show(257, u0257)
	show(258, u0258)
	show(260, u0260)
	show(263, u0263)
	show(264, u0264)
	show(265, u0265)
	show(266, u0266)
	show(268, u0268)
	show(270, u0270)
	show(271, u0271)
	show(272, u0272)
	show(273, u0273)
	show(274, u0274)
	show(277, u0277)
	show(278, u0278)
	show(279, u0279)
	show(280, u0280)
	show(283, u0283)
	show(285, u0285)
	show(286, u0286)
	show(288, u0288)
	show(290, u0290)
	show(291, u0291)
	show(293, u0293)
	show(295, u0295)
	show(296, u0296)
	show(297, u0297)
	show(298, u0298)
	show(299, u0299)
	show(301, u0301)
	show(303, u0303)
	show(304, u0304)
	show(309, u0309)
	show(311, u0311)
	show(312, u0312)
	show(313, u0313)
	show(314, u0314)
	show(315, u0315)
	show(317, u0317)
	show(319, u0319)
	show(320, u0320)
	show(321, u0321)
	show(322, u0322)
	show(323, u0323)
	show(324, u0324)
	show(326, u0326)
	show(328, u0328)
	show(330, u0330)
	show(331, u0331)
	show(332, u0332)
	show(333, u0333)
	show(334, u0334)
	show(336, u0336)
	show(337, u0337)
	show(338, u0338)
	show(340, u0340)
	show(341, u0341)
	show(342, u0342)
	show(343, u0343)
	show(344, u0344)
	show(346, u0346)
	show(347, u0347)
	show(349, u0349)
	show(351, u0351)
	show(353, u0353)
	show(354, u0354)
	show(355, u0355)
	show(356, u0356)
	show(359, u0359)
	show(360, u0360)
	show(361, u0361)
	show(362, u0362)
	show(363, u0363)
	show(364, u0364)
	show(365, u0365)
	show(366, u0366)
	show(368, u0368)
	show(370, u0370)
	show(371, u0371)
	show(373, u0373)
	show(375, u0375)
	show(378, u0378)
	show(379, u0379)
	show(381, u0381)
	show(382, u0382)
	show(383, u0383)
	show(384, u0384)
	show(385, u0385)
	show(386, u0386)
	show(387, u0387)
	show(388, u0388)
	show(389, u0389)
	show(390, u0390)
	show(391, u0391)
	show(392, u0392)
	show(393, u0393)
	show(394, u0394)
	show(396, u0396)
	show(397, u0397)
	show(399, u0399)
	show(400, u0400)
	show(401, u0401)
	show(402, u0402)
	show(403, u0403)
	show(404, u0404)
	show(405, u0405)
	show(406, u0406)
	show(408, u0408)
	show(409, u0409)
	show(410, u0410)
	show(411, u0411)
	show(412, u0412)
	show(413, u0413)
	show(414, u0414)
	show(415, u0415)
	show(416, u0416)
	show(417, u0417)
	show(418, u0418)
	show(419, u0419)
	show(420, u0420)
	show(422, u0422)
	show(424, u0424)
	show(425, u0425)
	show(426, u0426)
	show(430, u0430)
	show(431, u0431)
	show(435, u0435)
	show(442, u0442)
	show(443, u0443)
	show(444, u0444)
	show(445, u0445)
	show(446, u0446)
	show(448, u0448)
	show(449, u0449)
	show(450, u0450)
	show(451, u0451)
	show(455, u0455)
	show(456, u0456)
	show(457, u0457)
	show(458, u0458)
	show(459, u0459)
	show(461, u0461)
	show(464, u0464)
	show(466, u0466)
	show(468, u0468)
	show(469, u0469)
	show(470, u0470)
	show(471, u0471)
	show(473, u0473)
	show(476, u0476)
	show(479, u0479)
	show(481, u0481)
	show(483, u0483)
	show(484, u0484)
	show(485, u0485)
	show(490, u0490)
	show(492, u0492)
	show(494, u0494)
	show(497, u0497)
	show(498, u0498)
	show(501, u0501)
	show(502, u0502)
	show(503, u0503)
	show(505, u0505)
	show(506, u0506)
	show(509, u0509)
	show(510, u0510)
	show(513, u0513)
	show(515, u0515)
	show(516, u0516)
	show(517, u0517)
	show(518, u0518)
	show(519, u0519)
	show(522, u0522)
	show(527, u0527)
	show(531, u0531)
	show(533, u0533)
	show(534, u0534)
	show(535, u0535)
	show(536, u0536)
	show(537, u0537)
	show(538, u0538)
	show(539, u0539)
	show(543, u0543)
	show(544, u0544)
	show(546, u0546)
	show(547, u0547)
	show(548, u0548)
	show(549, u0549)
	show(550, u0550)
	show(551, u0551)
	show(554, u0554)
	show(555, u0555)
	show(556, u0556)
	show(557, u0557)
	show(559, u0559)
	show(560, u0560)
	show(563, u0563)
	show(564, u0564)
	show(565, u0565)
	show(567, u0567)
	show(568, u0568)
	show(569, u0569)
	show(570, u0570)
	show(571, u0571)
	show(572, u0572)
	show(573, u0573)
	show(576, u0576)
	show(578, u0578)
	show(579, u0579)
	show(580, u0580)
	show(581, u0581)
	show(582, u0582)
	show(585, u0585)
	show(586, u0586)
	show(589, u0589)
	show(591, u0591)
	show(592, u0592)
	show(594, u0594)
	show(595, u0595)
	show(598, u0598)
	show(599, u0599)
	show(601, u0601)
	show(603, u0603)
	show(605, u0605)
	show(606, u0606)
	show(607, u0607)
	show(610, u0610)
	show(611, u0611)
	show(613, u0613)
	show(616, u0616)
	show(617, u0617)
	show(619, u0619)
	show(620, u0620)
	show(621, u0621)
	show(622, u0622)
	show(623, u0623)
	show(626, u0626)
	show(627, u0627)
	show(628, u0628)
	show(630, u0630)
	show(631, u0631)
	show(633, u0633)
	show(634, u0634)
	show(636, u0636)
	show(637, u0637)
	show(638, u0638)
	show(639, u0639)
	show(640, u0640)
	show(641, u0641)
	show(642, u0642)
	show(643, u0643)
	show(645, u0645)
	show(646, u0646)
	show(647, u0647)
	show(649, u0649)
	show(650, u0650)
	show(651, u0651)
	show(653, u0653)
	show(654, u0654)
	show(656, u0656)
	show(658, u0658)
	show(660, u0660)
	show(661, u0661)
	show(662, u0662)
	show(663, u0663)
	show(666, u0666)
	show(667, u0667)
	show(669, u0669)
	show(670, u0670)
	show(671, u0671)
	show(672, u0672)
	show(674, u0674)
	show(675, u0675)
	show(676, u0676)
	show(679, u0679)
	show(680, u0680)
	show(681, u0681)
	show(682, u0682)
	show(683, u0683)
	show(685, u0685)
	show(686, u0686)
	show(687, u0687)
	show(689, u0689)
	show(690, u0690)
	show(692, u0692)
	show(693, u0693)
	show(695, u0695)
	show(696, u0696)
	show(697, u0697)
	show(698, u0698)
	show(699, u0699)
	show(700, u0700)
	show(702, u0702)
	show(703, u0703)
	show(704, u0704)
	show(705, u0705)
	show(708, u0708)
	show(709, u0709)
	show(711, u0711)
	show(712, u0712)
	show(713, u0713)
	show(716, u0716)
	show(717, u0717)
	show(720, u0720)
	show(721, u0721)
	show(723, u0723)
	show(725, u0725)
	show(727, u0727)
	show(728, u0728)
	show(729, u0729)
	show(730, u0730)
	show(731, u0731)
	show(732, u0732)
	show(733, u0733)
	show(734, u0734)
	show(736, u0736)
	show(737, u0737)
	show(739, u0739)
	show(740, u0740)
	show(742, u0742)
	show(745, u0745)
	show(747, u0747)
	show(750, u0750)
	show(752, u0752)
	show(753, u0753)
	show(757, u0757)
	show(758, u0758)
	show(759, u0759)
	show(760, u0760)
	show(763, u0763)
	show(764, u0764)
	show(765, u0765)
	show(768, u0768)
	show(769, u0769)
	show(770, u0770)
	show(771, u0771)
	show(774, u0774)
	show(775, u0775)
	show(777, u0777)
	show(778, u0778)
	show(779, u0779)
	show(781, u0781)
	show(782, u0782)
	show(783, u0783)
	show(787, u0787)
	show(788, u0788)
	show(790, u0790)
	show(792, u0792)
	show(794, u0794)
	show(795, u0795)
	show(796, u0796)
	show(797, u0797)
	show(798, u0798)
	show(799, u0799)
	show(801, u0801)
	show(804, u0804)
	show(805, u0805)
	show(806, u0806)
	show(807, u0807)
	show(808, u0808)
	show(810, u0810)
	show(811, u0811)
	show(812, u0812)
	show(813, u0813)
	show(814, u0814)
	show(816, u0816)
	show(817, u0817)
	show(819, u0819)
	show(821, u0821)
	show(822, u0822)
	show(823, u0823)
	show(825, u0825)
	show(826, u0826)
	show(827, u0827)
	show(828, u0828)
	show(829, u0829)
	show(831, u0831)
	show(833, u0833)
	show(834, u0834)
	show(835, u0835)
	show(837, u0837)
	show(838, u0838)
	show(839, u0839)
	show(840, u0840)
	show(841, u0841)
	show(843, u0843)
	show(849, u0849)
	show(850, u0850)
	show(851, u0851)
	show(853, u0853)
	show(855, u0855)
	show(857, u0857)
	show(860, u0860)
	show(862, u0862)
	show(864, u0864)
	show(866, u0866)
	show(867, u0867)
	show(868, u0868)
	show(870, u0870)
	show(871, u0871)
	show(872, u0872)
	show(873, u0873)
	show(874, u0874)
	show(876, u0876)
	show(877, u0877)
	show(879, u0879)
	show(880, u0880)
	show(881, u0881)
	show(883, u0883)
	show(884, u0884)
	show(885, u0885)
	show(886, u0886)
	show(887, u0887)
	show(888, u0888)
	show(889, u0889)
	show(895, u0895)
	show(897, u0897)
	show(898, u0898)
	show(899, u0899)
	show(900, u0900)
	show(901, u0901)
	show(902, u0902)
	show(904, u0904)
	show(905, u0905)
	show(906, u0906)
	show(907, u0907)
	show(908, u0908)
	show(909, u0909)
	show(910, u0910)
	show(911, u0911)
	show(912, u0912)
	show(913, u0913)
	show(914, u0914)
	show(915, u0915)
	show(916, u0916)
	show(917, u0917)
	show(919, u0919)
	show(920, u0920)
	show(921, u0921)
	show(924, u0924)
	show(926, u0926)
	show(930, u0930)
	show(931, u0931)
	show(932, u0932)
	show(933, u0933)
	show(934, u0934)
	show(937, u0937)
	show(938, u0938)
	show(939, u0939)
	show(941, u0941)
	show(942, u0942)
	show(944, u0944)
	show(947, u0947)
	show(948, u0948)
	show(949, u0949)
	show(951, u0951)
	show(952, u0952)
	show(953, u0953)
	show(954, u0954)
	show(955, u0955)
	show(956, u0956)
	show(958, u0958)
	show(959, u0959)
	show(962, u0962)
	show(964, u0964)
	show(965, u0965)
	show(968, u0968)
	show(969, u0969)
	show(971, u0971)
	show(973, u0973)
	show(975, u0975)
	show(976, u0976)
	show(978, u0978)
	show(981, u0981)
	show(983, u0983)
	show(984, u0984)
	show(985, u0985)
	show(986, u0986)
	show(988, u0988)
	show(989, u0989)
	show(991, u0991)
	show(992, u0992)
	show(993, u0993)
	show(994, u0994)
	show(995, u0995)
	show(997, u0997)
	show(998, u0998)
	show(999, u0999)
	show(1000, u1000)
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
	show(1015, u1015)
	show(1017, u1017)
	show(1019, u1019)
	show(1020, u1020)
	show(1021, u1021)
	show(1022, u1022)
	show(1025, u1025)
	show(1026, u1026)
	show(1027, u1027)
	show(1028, u1028)
	show(1029, u1029)
	show(1030, u1030)
	show(1031, u1031)
	show(1032, u1032)
	show(1033, u1033)
	show(1035, u1035)
	show(1038, u1038)
	show(1039, u1039)
	show(1040, u1040)
	show(1041, u1041)
	show(1044, u1044)
	show(1045, u1045)
	show(1046, u1046)
	show(1047, u1047)
	show(1048, u1048)
	show(1049, u1049)
	show(1050, u1050)
	show(1052, u1052)
	show(1054, u1054)
	show(1055, u1055)
	show(1059, u1059)
	show(1060, u1060)
	show(1061, u1061)
	show(1062, u1062)
	show(1063, u1063)
	show(1064, u1064)
	show(1067, u1067)
	show(1068, u1068)
	show(1069, u1069)
	show(1070, u1070)
	show(1071, u1071)
	show(1072, u1072)
	show(1073, u1073)
	show(1074, u1074)
	show(1075, u1075)
	show(1076, u1076)
	show(1077, u1077)
	show(1078, u1078)
	show(1080, u1080)
	show(1083, u1083)
	show(1084, u1084)
	show(1085, u1085)
	show(1086, u1086)
	show(1087, u1087)
	show(1088, u1088)
	show(1091, u1091)
	show(1092, u1092)
	show(1093, u1093)
	show(1095, u1095)
	show(1097, u1097)
	show(1099, u1099)
	show(1100, u1100)
	show(1101, u1101)
	show(1102, u1102)
	show(1104, u1104)
	show(1105, u1105)
	show(1106, u1106)
	show(1107, u1107)
	show(1108, u1108)
	show(1109, u1109)
	show(1111, u1111)
	show(1112, u1112)
	show(1114, u1114)
	show(1117, u1117)
	show(1118, u1118)
	show(1120, u1120)
	show(1122, u1122)
	show(1124, u1124)
	show(1125, u1125)
	show(1126, u1126)
	show(1128, u1128)
	show(1129, u1129)
	show(1130, u1130)
	show(1131, u1131)
	show(1133, u1133)
	show(1134, u1134)
	show(1135, u1135)
	show(1137, u1137)
	show(1138, u1138)
	show(1139, u1139)
	show(1140, u1140)
	show(1141, u1141)
	show(1142, u1142)
	show(1143, u1143)
	show(1144, u1144)
	show(1145, u1145)
	show(1146, u1146)
	show(1147, u1147)
	show(1149, u1149)
	show(1151, u1151)
	show(1152, u1152)
	show(1153, u1153)
	show(1154, u1154)
	show(1155, u1155)
	show(1156, u1156)
	show(1158, u1158)
	show(1160, u1160)
	show(1161, u1161)
	show(1164, u1164)
	show(1166, u1166)
	show(1172, u1172)
	show(1173, u1173)
	show(1175, u1175)
	show(1178, u1178)
	show(1179, u1179)
	show(1183, u1183)
	show(1184, u1184)
	show(1185, u1185)
	show(1186, u1186)
	show(1187, u1187)
	show(1188, u1188)
	show(1190, u1190)
	show(1193, u1193)
	show(1194, u1194)
	show(1195, u1195)
	show(1197, u1197)
	show(1200, u1200)
	show(1201, u1201)
	show(1202, u1202)
	show(1203, u1203)
	show(1207, u1207)
	show(1208, u1208)
	show(1209, u1209)
	show(1211, u1211)
	show(1214, u1214)
	show(1217, u1217)
	show(1218, u1218)
	show(1220, u1220)
	show(1221, u1221)
	show(1222, u1222)
	show(1223, u1223)
	show(1224, u1224)
	show(1226, u1226)
	show(1227, u1227)
	show(1229, u1229)
	show(1230, u1230)
	show(1233, u1233)
	show(1234, u1234)
	show(1236, u1236)
	show(1237, u1237)
	show(1238, u1238)
	show(1240, u1240)
	show(1242, u1242)
	show(1244, u1244)
	show(1246, u1246)
	show(1247, u1247)
	show(1248, u1248)
	show(1249, u1249)
	show(1250, u1250)
	show(1251, u1251)
	show(1253, u1253)
	show(1254, u1254)
	show(1255, u1255)
	show(1257, u1257)
	show(1260, u1260)
	show(1262, u1262)
	show(1263, u1263)
	show(1264, u1264)
	show(1267, u1267)
	show(1269, u1269)
	show(1271, u1271)
	show(1272, u1272)
	show(1273, u1273)
	show(1274, u1274)
	show(1275, u1275)
	show(1277, u1277)
	show(1278, u1278)
	show(1280, u1280)
	show(1281, u1281)
	show(1282, u1282)
	show(1288, u1288)
	show(1289, u1289)
	show(1290, u1290)
	show(1291, u1291)
	show(1292, u1292)
	show(1293, u1293)
	show(1294, u1294)
	show(1295, u1295)
	show(1297, u1297)
	show(1298, u1298)
	show(1299, u1299)
	show(1300, u1300)
	show(1301, u1301)
	show(1302, u1302)
	show(1303, u1303)
	show(1304, u1304)
	show(1306, u1306)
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
	show(1321, u1321)
	show(1322, u1322)
	show(1323, u1323)
	show(1324, u1324)
	show(1327, u1327)
	show(1328, u1328)
	show(1329, u1329)
	show(1330, u1330)
	show(1331, u1331)
	show(1336, u1336)
	show(1337, u1337)
	show(1338, u1338)
	show(1340, u1340)
	show(1341, u1341)
	show(1342, u1342)
	show(1345, u1345)
	show(1346, u1346)
	show(1347, u1347)
	show(1348, u1348)
	show(1349, u1349)
	show(1350, u1350)
	show(1351, u1351)
	show(1352, u1352)
	show(1354, u1354)
	show(1357, u1357)
	show(1358, u1358)
	show(1359, u1359)
	show(1360, u1360)
	show(1361, u1361)
	show(1363, u1363)
	show(1366, u1366)
	show(1367, u1367)
	show(1368, u1368)
	show(1370, u1370)
	show(1371, u1371)
	show(1372, u1372)
	show(1373, u1373)
	show(1374, u1374)
	show(1375, u1375)
	show(1376, u1376)
	show(1378, u1378)
	show(1381, u1381)
	show(1384, u1384)
	show(1385, u1385)
	show(1386, u1386)
	show(1387, u1387)
	show(1389, u1389)
	show(1391, u1391)
	show(1392, u1392)
	show(1393, u1393)
	show(1394, u1394)
	show(1395, u1395)
	show(1396, u1396)
	show(1397, u1397)
	show(1398, u1398)
	show(1399, u1399)
	show(1400, u1400)
	show(1404, u1404)
	show(1408, u1408)
	show(1409, u1409)
	show(1411, u1411)
	show(1412, u1412)
	show(1414, u1414)
	show(1415, u1415)
	show(1417, u1417)
	show(1418, u1418)
	show(1419, u1419)
	show(1422, u1422)
	show(1424, u1424)
	show(1425, u1425)
	show(1427, u1427)
	show(1429, u1429)
	show(1435, u1435)
	show(1436, u1436)
	show(1437, u1437)
	show(1438, u1438)
	show(1442, u1442)
	show(1445, u1445)
	show(1446, u1446)
	show(1448, u1448)
	show(1449, u1449)
	show(1450, u1450)
	show(1451, u1451)
	show(1452, u1452)
	show(1453, u1453)
	show(1455, u1455)
	show(1456, u1456)
	show(1457, u1457)
	show(1460, u1460)
	show(1465, u1465)
	show(1466, u1466)
	show(1467, u1467)
	show(1468, u1468)
	show(1472, u1472)
	show(1475, u1475)
	show(1476, u1476)
	show(1477, u1477)
	show(1478, u1478)
	show(1481, u1481)
	show(1484, u1484)
	show(1485, u1485)
	show(1486, u1486)
	show(1488, u1488)
	show(1492, u1492)
	show(1493, u1493)
	show(1494, u1494)
	show(1495, u1495)
	show(1497, u1497)
	show(1498, u1498)
	show(1499, u1499)
	show(1500, u1500)
	show(1502, u1502)
	show(1503, u1503)
	show(1504, u1504)
	show(1505, u1505)
	show(1506, u1506)
	show(1507, u1507)
	show(1509, u1509)
	show(1512, u1512)
	show(1513, u1513)
	show(1514, u1514)
	show(1516, u1516)
	show(1517, u1517)
	show(1518, u1518)
	show(1521, u1521)
	show(1524, u1524)
	show(1527, u1527)
	show(1528, u1528)
	show(1531, u1531)
	show(1534, u1534)
	show(1535, u1535)
	show(1536, u1536)
	show(1537, u1537)
	show(1538, u1538)
	show(1539, u1539)
	show(1540, u1540)
	show(1541, u1541)
	show(1543, u1543)
	show(1544, u1544)
	show(1545, u1545)
	show(1546, u1546)
	show(1547, u1547)
	show(1549, u1549)
	show(1550, u1550)
	show(1551, u1551)
	show(1552, u1552)
	show(1553, u1553)
	show(1555, u1555)
	show(1558, u1558)
	show(1559, u1559)
	show(1560, u1560)
	show(1561, u1561)
	show(1562, u1562)
	show(1564, u1564)
	show(1565, u1565)
	show(1566, u1566)
	show(1567, u1567)
	show(1568, u1568)
	show(1570, u1570)
	show(1571, u1571)
	show(1572, u1572)
	show(1573, u1573)
	show(1574, u1574)
	show(1575, u1575)
	show(1576, u1576)
	show(1578, u1578)
	show(1582, u1582)
	show(1583, u1583)
	show(1584, u1584)
	show(1585, u1585)
	show(1586, u1586)
	show(1590, u1590)
	show(1591, u1591)
	show(1592, u1592)
	show(1593, u1593)
	show(1594, u1594)
	show(1595, u1595)
	show(1598, u1598)
	show(1599, u1599)
	show(1600, u1600)
}
