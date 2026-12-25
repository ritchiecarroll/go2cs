package main

import "fmt"

type MyInt int
type MyI64 int64
type MyI32 int32
type MyI8 int8
type MyU8 uint8
type MyU16 uint16
type MyU64 uint64
type MyF float64
type MyF32 float32
type MyC complex128

var v_int int = 3
var v_int8 int8 = 3
var v_int16 int16 = 3
var v_int32 int32 = 3
var v_int64 int64 = 3
var v_uint uint = 3
var v_uint8 uint8 = 3
var v_uint16 uint16 = 3
var v_uint32 uint32 = 3
var v_uint64 uint64 = 3
var v_uintptr uintptr = 3
var v_float32 float32 = 3
var v_float64 float64 = 3
var v_complex64 complex64 = 3
var v_complex128 complex128 = 3
var v_MyInt MyInt = 3
var v_MyI64 MyI64 = 3
var v_MyI32 MyI32 = 3
var v_MyI8 MyI8 = 3
var v_MyU8 MyU8 = 3
var v_MyU16 MyU16 = 3
var v_MyU64 MyU64 = 3
var v_MyF MyF = 3
var v_MyF32 MyF32 = 3
var v_MyC MyC = 3

func u001() {
	f := func(b bool) int { return 7 }
	x := f(true)
	fmt.Printf("u001 int lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u002() {
	f := func(b bool) int { if b { return 7 }; return v_int }
	x := f(true)
	fmt.Printf("u002 int lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u003() {
	f := func(b bool) int { if b { return v_int }; return 7 }
	x := f(true)
	fmt.Printf("u003 int typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u004() {
	f := func(b bool) int { if b { return 1 + 2 }; return v_int }
	x := f(true)
	fmt.Printf("u004 int expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u005() {
	f := func(b bool) int { if b { return 'a' }; return v_int }
	x := f(true)
	fmt.Printf("u005 int rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u006() {
	f := func(b bool) int { if b { return 1 << 3 }; return v_int }
	x := f(true)
	fmt.Printf("u006 int shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u007() {
	f := func(b bool) int { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u007 int lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u008() {
	f := func(b bool) int { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u008 int lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u009() {
	f := func(b bool) (r int) { if b { return 7 }; r = v_int; return }
	x := f(true)
	fmt.Printf("u009 int named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u010() {
	f := func(b bool) int { if b { return 6 / 2.0 }; return v_int }
	x := f(true)
	fmt.Printf("u010 int quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u011() {
	f := func(b bool) int { g := func() int { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u011 int nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u012() {
	f := func(b bool) int { if b { return 2.0 }; return v_int }
	x := f(true)
	fmt.Printf("u012 int flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u013() {
	f := func(b bool) int { if b { return int(4) }; return 7 }
	x := f(true)
	fmt.Printf("u013 int conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u014() {
	f := func(b bool) int { if b { return v_int + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u014 int arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u015() {
	f := func(b bool) int { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u015 int switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u016() {
	f := func(b bool) int { for i := 0; i < 3; i++ { if b { return 5 } }; return v_int }
	x := f(true)
	fmt.Printf("u016 int loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u017() {
	f := func(b bool) int { if b { return 3 / 2 }; return v_int }
	x := f(true)
	fmt.Printf("u017 int iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u018() {
	f := func(b bool) int { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u018 int iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u019() {
	f := func(b bool) int { if b { return 6 | 1 }; return v_int }
	x := f(true)
	fmt.Printf("u019 int bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u020() {
	f := func(b bool) int { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u020 int quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u021() {
	f := func(b bool) int { if b { return ^7 }; return v_int }
	x := f(true)
	fmt.Printf("u021 int compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u022() {
	f := func(b bool) int { if b { return -1 }; return v_int }
	x := f(true)
	fmt.Printf("u022 int neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u023() {
	f := func(b bool) int { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u023 int neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u024() {
	f := func(b bool) int { if b { return 0x7f &^ 3 }; return v_int }
	x := f(true)
	fmt.Printf("u024 int mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u025() {
	f := func(b bool) int8 { return 7 }
	x := f(true)
	fmt.Printf("u025 int8 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u026() {
	f := func(b bool) int8 { if b { return 7 }; return v_int8 }
	x := f(true)
	fmt.Printf("u026 int8 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u027() {
	f := func(b bool) int8 { if b { return v_int8 }; return 7 }
	x := f(true)
	fmt.Printf("u027 int8 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u028() {
	f := func(b bool) int8 { if b { return 1 + 2 }; return v_int8 }
	x := f(true)
	fmt.Printf("u028 int8 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u029() {
	f := func(b bool) int8 { if b { return 'a' }; return v_int8 }
	x := f(true)
	fmt.Printf("u029 int8 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u030() {
	f := func(b bool) int8 { if b { return 1 << 3 }; return v_int8 }
	x := f(true)
	fmt.Printf("u030 int8 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u031() {
	f := func(b bool) int8 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u031 int8 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u032() {
	f := func(b bool) int8 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u032 int8 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u033() {
	f := func(b bool) (r int8) { if b { return 7 }; r = v_int8; return }
	x := f(true)
	fmt.Printf("u033 int8 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u034() {
	f := func(b bool) int8 { if b { return 6 / 2.0 }; return v_int8 }
	x := f(true)
	fmt.Printf("u034 int8 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u035() {
	f := func(b bool) int8 { g := func() int8 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u035 int8 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u036() {
	f := func(b bool) int8 { if b { return 2.0 }; return v_int8 }
	x := f(true)
	fmt.Printf("u036 int8 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u037() {
	f := func(b bool) int8 { if b { return int8(4) }; return 7 }
	x := f(true)
	fmt.Printf("u037 int8 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u038() {
	f := func(b bool) int8 { if b { return v_int8 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u038 int8 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u039() {
	f := func(b bool) int8 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u039 int8 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u040() {
	f := func(b bool) int8 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_int8 }
	x := f(true)
	fmt.Printf("u040 int8 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u041() {
	f := func(b bool) int8 { if b { return 3 / 2 }; return v_int8 }
	x := f(true)
	fmt.Printf("u041 int8 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u042() {
	f := func(b bool) int8 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u042 int8 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u043() {
	f := func(b bool) int8 { if b { return 6 | 1 }; return v_int8 }
	x := f(true)
	fmt.Printf("u043 int8 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u044() {
	f := func(b bool) int8 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u044 int8 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u045() {
	f := func(b bool) int8 { if b { return ^7 }; return v_int8 }
	x := f(true)
	fmt.Printf("u045 int8 compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u046() {
	f := func(b bool) int8 { if b { return -1 }; return v_int8 }
	x := f(true)
	fmt.Printf("u046 int8 neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u047() {
	f := func(b bool) int8 { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u047 int8 neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u048() {
	f := func(b bool) int16 { return 7 }
	x := f(true)
	fmt.Printf("u048 int16 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u049() {
	f := func(b bool) int16 { if b { return 7 }; return v_int16 }
	x := f(true)
	fmt.Printf("u049 int16 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u050() {
	f := func(b bool) int16 { if b { return v_int16 }; return 7 }
	x := f(true)
	fmt.Printf("u050 int16 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u051() {
	f := func(b bool) int16 { if b { return 1 + 2 }; return v_int16 }
	x := f(true)
	fmt.Printf("u051 int16 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u052() {
	f := func(b bool) int16 { if b { return 'a' }; return v_int16 }
	x := f(true)
	fmt.Printf("u052 int16 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u053() {
	f := func(b bool) int16 { if b { return 1 << 3 }; return v_int16 }
	x := f(true)
	fmt.Printf("u053 int16 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u054() {
	f := func(b bool) int16 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u054 int16 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u055() {
	f := func(b bool) int16 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u055 int16 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u056() {
	f := func(b bool) (r int16) { if b { return 7 }; r = v_int16; return }
	x := f(true)
	fmt.Printf("u056 int16 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u057() {
	f := func(b bool) int16 { if b { return 6 / 2.0 }; return v_int16 }
	x := f(true)
	fmt.Printf("u057 int16 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u058() {
	f := func(b bool) int16 { g := func() int16 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u058 int16 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u059() {
	f := func(b bool) int16 { if b { return 2.0 }; return v_int16 }
	x := f(true)
	fmt.Printf("u059 int16 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u060() {
	f := func(b bool) int16 { if b { return int16(4) }; return 7 }
	x := f(true)
	fmt.Printf("u060 int16 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u061() {
	f := func(b bool) int16 { if b { return v_int16 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u061 int16 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u062() {
	f := func(b bool) int16 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u062 int16 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u063() {
	f := func(b bool) int16 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_int16 }
	x := f(true)
	fmt.Printf("u063 int16 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u064() {
	f := func(b bool) int16 { if b { return 3 / 2 }; return v_int16 }
	x := f(true)
	fmt.Printf("u064 int16 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u065() {
	f := func(b bool) int16 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u065 int16 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u066() {
	f := func(b bool) int16 { if b { return 6 | 1 }; return v_int16 }
	x := f(true)
	fmt.Printf("u066 int16 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u067() {
	f := func(b bool) int16 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u067 int16 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u068() {
	f := func(b bool) int16 { if b { return ^7 }; return v_int16 }
	x := f(true)
	fmt.Printf("u068 int16 compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u069() {
	f := func(b bool) int16 { if b { return -1 }; return v_int16 }
	x := f(true)
	fmt.Printf("u069 int16 neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u070() {
	f := func(b bool) int16 { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u070 int16 neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u071() {
	f := func(b bool) int16 { if b { return 0x7f &^ 3 }; return v_int16 }
	x := f(true)
	fmt.Printf("u071 int16 mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u072() {
	f := func(b bool) int32 { return 7 }
	x := f(true)
	fmt.Printf("u072 int32 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u073() {
	f := func(b bool) int32 { if b { return 7 }; return v_int32 }
	x := f(true)
	fmt.Printf("u073 int32 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u074() {
	f := func(b bool) int32 { if b { return v_int32 }; return 7 }
	x := f(true)
	fmt.Printf("u074 int32 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u075() {
	f := func(b bool) int32 { if b { return 1 + 2 }; return v_int32 }
	x := f(true)
	fmt.Printf("u075 int32 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u076() {
	f := func(b bool) int32 { if b { return 'a' }; return v_int32 }
	x := f(true)
	fmt.Printf("u076 int32 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u077() {
	f := func(b bool) int32 { if b { return 1 << 3 }; return v_int32 }
	x := f(true)
	fmt.Printf("u077 int32 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u078() {
	f := func(b bool) int32 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u078 int32 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u079() {
	f := func(b bool) int32 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u079 int32 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u080() {
	f := func(b bool) (r int32) { if b { return 7 }; r = v_int32; return }
	x := f(true)
	fmt.Printf("u080 int32 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u081() {
	f := func(b bool) int32 { if b { return 6 / 2.0 }; return v_int32 }
	x := f(true)
	fmt.Printf("u081 int32 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u082() {
	f := func(b bool) int32 { g := func() int32 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u082 int32 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u083() {
	f := func(b bool) int32 { if b { return 2.0 }; return v_int32 }
	x := f(true)
	fmt.Printf("u083 int32 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u084() {
	f := func(b bool) int32 { if b { return int32(4) }; return 7 }
	x := f(true)
	fmt.Printf("u084 int32 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u085() {
	f := func(b bool) int32 { if b { return v_int32 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u085 int32 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u086() {
	f := func(b bool) int32 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u086 int32 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u087() {
	f := func(b bool) int32 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_int32 }
	x := f(true)
	fmt.Printf("u087 int32 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u088() {
	f := func(b bool) int32 { if b { return 3 / 2 }; return v_int32 }
	x := f(true)
	fmt.Printf("u088 int32 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u089() {
	f := func(b bool) int32 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u089 int32 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u090() {
	f := func(b bool) int32 { if b { return 6 | 1 }; return v_int32 }
	x := f(true)
	fmt.Printf("u090 int32 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u091() {
	f := func(b bool) int32 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u091 int32 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u092() {
	f := func(b bool) int32 { if b { return ^7 }; return v_int32 }
	x := f(true)
	fmt.Printf("u092 int32 compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u093() {
	f := func(b bool) int32 { if b { return -1 }; return v_int32 }
	x := f(true)
	fmt.Printf("u093 int32 neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u094() {
	f := func(b bool) int32 { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u094 int32 neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u095() {
	f := func(b bool) int32 { if b { return 0x7f &^ 3 }; return v_int32 }
	x := f(true)
	fmt.Printf("u095 int32 mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u096() {
	f := func(b bool) int64 { return 7 }
	x := f(true)
	fmt.Printf("u096 int64 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u097() {
	f := func(b bool) int64 { if b { return 7 }; return v_int64 }
	x := f(true)
	fmt.Printf("u097 int64 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u098() {
	f := func(b bool) int64 { if b { return v_int64 }; return 7 }
	x := f(true)
	fmt.Printf("u098 int64 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u099() {
	f := func(b bool) int64 { if b { return 1 + 2 }; return v_int64 }
	x := f(true)
	fmt.Printf("u099 int64 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u100() {
	f := func(b bool) int64 { if b { return 'a' }; return v_int64 }
	x := f(true)
	fmt.Printf("u100 int64 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u101() {
	f := func(b bool) int64 { if b { return 1 << 3 }; return v_int64 }
	x := f(true)
	fmt.Printf("u101 int64 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u102() {
	f := func(b bool) int64 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u102 int64 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u103() {
	f := func(b bool) int64 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u103 int64 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u104() {
	f := func(b bool) (r int64) { if b { return 7 }; r = v_int64; return }
	x := f(true)
	fmt.Printf("u104 int64 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u105() {
	f := func(b bool) int64 { if b { return 6 / 2.0 }; return v_int64 }
	x := f(true)
	fmt.Printf("u105 int64 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u106() {
	f := func(b bool) int64 { g := func() int64 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u106 int64 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u107() {
	f := func(b bool) int64 { if b { return 2.0 }; return v_int64 }
	x := f(true)
	fmt.Printf("u107 int64 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u108() {
	f := func(b bool) int64 { if b { return int64(4) }; return 7 }
	x := f(true)
	fmt.Printf("u108 int64 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u109() {
	f := func(b bool) int64 { if b { return v_int64 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u109 int64 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u110() {
	f := func(b bool) int64 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u110 int64 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u111() {
	f := func(b bool) int64 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_int64 }
	x := f(true)
	fmt.Printf("u111 int64 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u112() {
	f := func(b bool) int64 { if b { return 3 / 2 }; return v_int64 }
	x := f(true)
	fmt.Printf("u112 int64 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u113() {
	f := func(b bool) int64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u113 int64 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u114() {
	f := func(b bool) int64 { if b { return 6 | 1 }; return v_int64 }
	x := f(true)
	fmt.Printf("u114 int64 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u115() {
	f := func(b bool) int64 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u115 int64 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u116() {
	f := func(b bool) int64 { if b { return ^7 }; return v_int64 }
	x := f(true)
	fmt.Printf("u116 int64 compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u117() {
	f := func(b bool) int64 { if b { return -1 }; return v_int64 }
	x := f(true)
	fmt.Printf("u117 int64 neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u118() {
	f := func(b bool) int64 { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u118 int64 neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u119() {
	f := func(b bool) int64 { if b { return 0x7f &^ 3 }; return v_int64 }
	x := f(true)
	fmt.Printf("u119 int64 mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u120() {
	f := func(b bool) uint { return 7 }
	x := f(true)
	fmt.Printf("u120 uint lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u121() {
	f := func(b bool) uint { if b { return 7 }; return v_uint }
	x := f(true)
	fmt.Printf("u121 uint lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u122() {
	f := func(b bool) uint { if b { return v_uint }; return 7 }
	x := f(true)
	fmt.Printf("u122 uint typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u123() {
	f := func(b bool) uint { if b { return 1 + 2 }; return v_uint }
	x := f(true)
	fmt.Printf("u123 uint expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u124() {
	f := func(b bool) uint { if b { return 'a' }; return v_uint }
	x := f(true)
	fmt.Printf("u124 uint rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u125() {
	f := func(b bool) uint { if b { return 1 << 3 }; return v_uint }
	x := f(true)
	fmt.Printf("u125 uint shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u126() {
	f := func(b bool) uint { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u126 uint lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u127() {
	f := func(b bool) uint { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u127 uint lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u128() {
	f := func(b bool) (r uint) { if b { return 7 }; r = v_uint; return }
	x := f(true)
	fmt.Printf("u128 uint named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u129() {
	f := func(b bool) uint { if b { return 6 / 2.0 }; return v_uint }
	x := f(true)
	fmt.Printf("u129 uint quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u130() {
	f := func(b bool) uint { g := func() uint { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u130 uint nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u131() {
	f := func(b bool) uint { if b { return 2.0 }; return v_uint }
	x := f(true)
	fmt.Printf("u131 uint flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u132() {
	f := func(b bool) uint { if b { return uint(4) }; return 7 }
	x := f(true)
	fmt.Printf("u132 uint conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u133() {
	f := func(b bool) uint { if b { return v_uint + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u133 uint arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u134() {
	f := func(b bool) uint { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u134 uint switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u135() {
	f := func(b bool) uint { for i := 0; i < 3; i++ { if b { return 5 } }; return v_uint }
	x := f(true)
	fmt.Printf("u135 uint loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u136() {
	f := func(b bool) uint { if b { return 3 / 2 }; return v_uint }
	x := f(true)
	fmt.Printf("u136 uint iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u137() {
	f := func(b bool) uint { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u137 uint iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u138() {
	f := func(b bool) uint { if b { return 6 | 1 }; return v_uint }
	x := f(true)
	fmt.Printf("u138 uint bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u139() {
	f := func(b bool) uint { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u139 uint quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u140() {
	f := func(b bool) uint { if b { return 0x7f &^ 3 }; return v_uint }
	x := f(true)
	fmt.Printf("u140 uint mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u141() {
	f := func(b bool) uint8 { return 7 }
	x := f(true)
	fmt.Printf("u141 uint8 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u142() {
	f := func(b bool) uint8 { if b { return 7 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u142 uint8 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u143() {
	f := func(b bool) uint8 { if b { return v_uint8 }; return 7 }
	x := f(true)
	fmt.Printf("u143 uint8 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u144() {
	f := func(b bool) uint8 { if b { return 1 + 2 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u144 uint8 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u145() {
	f := func(b bool) uint8 { if b { return 'a' }; return v_uint8 }
	x := f(true)
	fmt.Printf("u145 uint8 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u146() {
	f := func(b bool) uint8 { if b { return 1 << 3 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u146 uint8 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u147() {
	f := func(b bool) uint8 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u147 uint8 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u148() {
	f := func(b bool) uint8 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u148 uint8 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u149() {
	f := func(b bool) (r uint8) { if b { return 7 }; r = v_uint8; return }
	x := f(true)
	fmt.Printf("u149 uint8 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u150() {
	f := func(b bool) uint8 { if b { return 6 / 2.0 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u150 uint8 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u151() {
	f := func(b bool) uint8 { g := func() uint8 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u151 uint8 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u152() {
	f := func(b bool) uint8 { if b { return 2.0 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u152 uint8 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u153() {
	f := func(b bool) uint8 { if b { return uint8(4) }; return 7 }
	x := f(true)
	fmt.Printf("u153 uint8 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u154() {
	f := func(b bool) uint8 { if b { return v_uint8 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u154 uint8 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u155() {
	f := func(b bool) uint8 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u155 uint8 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u156() {
	f := func(b bool) uint8 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_uint8 }
	x := f(true)
	fmt.Printf("u156 uint8 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u157() {
	f := func(b bool) uint8 { if b { return 3 / 2 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u157 uint8 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u158() {
	f := func(b bool) uint8 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u158 uint8 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u159() {
	f := func(b bool) uint8 { if b { return 6 | 1 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u159 uint8 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u160() {
	f := func(b bool) uint8 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u160 uint8 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u161() {
	f := func(b bool) uint8 { if b { return 0x7f &^ 3 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u161 uint8 mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u162() {
	f := func(b bool) uint16 { return 7 }
	x := f(true)
	fmt.Printf("u162 uint16 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u163() {
	f := func(b bool) uint16 { if b { return 7 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u163 uint16 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u164() {
	f := func(b bool) uint16 { if b { return v_uint16 }; return 7 }
	x := f(true)
	fmt.Printf("u164 uint16 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u165() {
	f := func(b bool) uint16 { if b { return 1 + 2 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u165 uint16 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u166() {
	f := func(b bool) uint16 { if b { return 'a' }; return v_uint16 }
	x := f(true)
	fmt.Printf("u166 uint16 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u167() {
	f := func(b bool) uint16 { if b { return 1 << 3 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u167 uint16 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u168() {
	f := func(b bool) uint16 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u168 uint16 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u169() {
	f := func(b bool) uint16 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u169 uint16 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u170() {
	f := func(b bool) (r uint16) { if b { return 7 }; r = v_uint16; return }
	x := f(true)
	fmt.Printf("u170 uint16 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u171() {
	f := func(b bool) uint16 { if b { return 6 / 2.0 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u171 uint16 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u172() {
	f := func(b bool) uint16 { g := func() uint16 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u172 uint16 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u173() {
	f := func(b bool) uint16 { if b { return 2.0 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u173 uint16 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u174() {
	f := func(b bool) uint16 { if b { return uint16(4) }; return 7 }
	x := f(true)
	fmt.Printf("u174 uint16 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u175() {
	f := func(b bool) uint16 { if b { return v_uint16 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u175 uint16 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u176() {
	f := func(b bool) uint16 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u176 uint16 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u177() {
	f := func(b bool) uint16 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_uint16 }
	x := f(true)
	fmt.Printf("u177 uint16 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u178() {
	f := func(b bool) uint16 { if b { return 3 / 2 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u178 uint16 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u179() {
	f := func(b bool) uint16 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u179 uint16 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u180() {
	f := func(b bool) uint16 { if b { return 6 | 1 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u180 uint16 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u181() {
	f := func(b bool) uint16 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u181 uint16 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u182() {
	f := func(b bool) uint16 { if b { return 0x7f &^ 3 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u182 uint16 mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u183() {
	f := func(b bool) uint32 { return 7 }
	x := f(true)
	fmt.Printf("u183 uint32 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u184() {
	f := func(b bool) uint32 { if b { return 7 }; return v_uint32 }
	x := f(true)
	fmt.Printf("u184 uint32 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u185() {
	f := func(b bool) uint32 { if b { return v_uint32 }; return 7 }
	x := f(true)
	fmt.Printf("u185 uint32 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u186() {
	f := func(b bool) uint32 { if b { return 1 + 2 }; return v_uint32 }
	x := f(true)
	fmt.Printf("u186 uint32 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u187() {
	f := func(b bool) uint32 { if b { return 'a' }; return v_uint32 }
	x := f(true)
	fmt.Printf("u187 uint32 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u188() {
	f := func(b bool) uint32 { if b { return 1 << 3 }; return v_uint32 }
	x := f(true)
	fmt.Printf("u188 uint32 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u189() {
	f := func(b bool) uint32 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u189 uint32 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u190() {
	f := func(b bool) uint32 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u190 uint32 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u191() {
	f := func(b bool) (r uint32) { if b { return 7 }; r = v_uint32; return }
	x := f(true)
	fmt.Printf("u191 uint32 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u192() {
	f := func(b bool) uint32 { if b { return 6 / 2.0 }; return v_uint32 }
	x := f(true)
	fmt.Printf("u192 uint32 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u193() {
	f := func(b bool) uint32 { g := func() uint32 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u193 uint32 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u194() {
	f := func(b bool) uint32 { if b { return 2.0 }; return v_uint32 }
	x := f(true)
	fmt.Printf("u194 uint32 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u195() {
	f := func(b bool) uint32 { if b { return uint32(4) }; return 7 }
	x := f(true)
	fmt.Printf("u195 uint32 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u196() {
	f := func(b bool) uint32 { if b { return v_uint32 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u196 uint32 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u197() {
	f := func(b bool) uint32 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u197 uint32 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u198() {
	f := func(b bool) uint32 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_uint32 }
	x := f(true)
	fmt.Printf("u198 uint32 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u199() {
	f := func(b bool) uint32 { if b { return 3 / 2 }; return v_uint32 }
	x := f(true)
	fmt.Printf("u199 uint32 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u200() {
	f := func(b bool) uint32 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u200 uint32 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u201() {
	f := func(b bool) uint32 { if b { return 6 | 1 }; return v_uint32 }
	x := f(true)
	fmt.Printf("u201 uint32 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u202() {
	f := func(b bool) uint32 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u202 uint32 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u203() {
	f := func(b bool) uint32 { if b { return 0x7f &^ 3 }; return v_uint32 }
	x := f(true)
	fmt.Printf("u203 uint32 mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u204() {
	f := func(b bool) uint64 { return 7 }
	x := f(true)
	fmt.Printf("u204 uint64 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u205() {
	f := func(b bool) uint64 { if b { return 7 }; return v_uint64 }
	x := f(true)
	fmt.Printf("u205 uint64 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u206() {
	f := func(b bool) uint64 { if b { return v_uint64 }; return 7 }
	x := f(true)
	fmt.Printf("u206 uint64 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u207() {
	f := func(b bool) uint64 { if b { return 1 + 2 }; return v_uint64 }
	x := f(true)
	fmt.Printf("u207 uint64 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u208() {
	f := func(b bool) uint64 { if b { return 'a' }; return v_uint64 }
	x := f(true)
	fmt.Printf("u208 uint64 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u209() {
	f := func(b bool) uint64 { if b { return 1 << 3 }; return v_uint64 }
	x := f(true)
	fmt.Printf("u209 uint64 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u210() {
	f := func(b bool) uint64 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u210 uint64 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u211() {
	f := func(b bool) uint64 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u211 uint64 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u212() {
	f := func(b bool) (r uint64) { if b { return 7 }; r = v_uint64; return }
	x := f(true)
	fmt.Printf("u212 uint64 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u213() {
	f := func(b bool) uint64 { if b { return 6 / 2.0 }; return v_uint64 }
	x := f(true)
	fmt.Printf("u213 uint64 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u214() {
	f := func(b bool) uint64 { g := func() uint64 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u214 uint64 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u215() {
	f := func(b bool) uint64 { if b { return 2.0 }; return v_uint64 }
	x := f(true)
	fmt.Printf("u215 uint64 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u216() {
	f := func(b bool) uint64 { if b { return uint64(4) }; return 7 }
	x := f(true)
	fmt.Printf("u216 uint64 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u217() {
	f := func(b bool) uint64 { if b { return v_uint64 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u217 uint64 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u218() {
	f := func(b bool) uint64 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u218 uint64 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u219() {
	f := func(b bool) uint64 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_uint64 }
	x := f(true)
	fmt.Printf("u219 uint64 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u220() {
	f := func(b bool) uint64 { if b { return 3 / 2 }; return v_uint64 }
	x := f(true)
	fmt.Printf("u220 uint64 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u221() {
	f := func(b bool) uint64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u221 uint64 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u222() {
	f := func(b bool) uint64 { if b { return 6 | 1 }; return v_uint64 }
	x := f(true)
	fmt.Printf("u222 uint64 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u223() {
	f := func(b bool) uint64 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u223 uint64 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u224() {
	f := func(b bool) uint64 { if b { return 0x7f &^ 3 }; return v_uint64 }
	x := f(true)
	fmt.Printf("u224 uint64 mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u225() {
	f := func(b bool) uintptr { return 7 }
	x := f(true)
	fmt.Printf("u225 uintptr lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u226() {
	f := func(b bool) uintptr { if b { return 7 }; return v_uintptr }
	x := f(true)
	fmt.Printf("u226 uintptr lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u227() {
	f := func(b bool) uintptr { if b { return v_uintptr }; return 7 }
	x := f(true)
	fmt.Printf("u227 uintptr typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u228() {
	f := func(b bool) uintptr { if b { return 1 + 2 }; return v_uintptr }
	x := f(true)
	fmt.Printf("u228 uintptr expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u229() {
	f := func(b bool) uintptr { if b { return 'a' }; return v_uintptr }
	x := f(true)
	fmt.Printf("u229 uintptr rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u230() {
	f := func(b bool) uintptr { if b { return 1 << 3 }; return v_uintptr }
	x := f(true)
	fmt.Printf("u230 uintptr shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u231() {
	f := func(b bool) uintptr { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u231 uintptr lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u232() {
	f := func(b bool) uintptr { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u232 uintptr lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u233() {
	f := func(b bool) (r uintptr) { if b { return 7 }; r = v_uintptr; return }
	x := f(true)
	fmt.Printf("u233 uintptr named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u234() {
	f := func(b bool) uintptr { if b { return 6 / 2.0 }; return v_uintptr }
	x := f(true)
	fmt.Printf("u234 uintptr quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u235() {
	f := func(b bool) uintptr { g := func() uintptr { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u235 uintptr nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u236() {
	f := func(b bool) uintptr { if b { return 2.0 }; return v_uintptr }
	x := f(true)
	fmt.Printf("u236 uintptr flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u237() {
	f := func(b bool) uintptr { if b { return uintptr(4) }; return 7 }
	x := f(true)
	fmt.Printf("u237 uintptr conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u238() {
	f := func(b bool) uintptr { if b { return v_uintptr + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u238 uintptr arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u239() {
	f := func(b bool) uintptr { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u239 uintptr switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u240() {
	f := func(b bool) uintptr { for i := 0; i < 3; i++ { if b { return 5 } }; return v_uintptr }
	x := f(true)
	fmt.Printf("u240 uintptr loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u241() {
	f := func(b bool) uintptr { if b { return 3 / 2 }; return v_uintptr }
	x := f(true)
	fmt.Printf("u241 uintptr iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u242() {
	f := func(b bool) uintptr { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u242 uintptr iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u243() {
	f := func(b bool) uintptr { if b { return 6 | 1 }; return v_uintptr }
	x := f(true)
	fmt.Printf("u243 uintptr bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u244() {
	f := func(b bool) uintptr { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u244 uintptr quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u245() {
	f := func(b bool) uintptr { if b { return 0x7f &^ 3 }; return v_uintptr }
	x := f(true)
	fmt.Printf("u245 uintptr mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u246() {
	f := func(b bool) float32 { return 7 }
	x := f(true)
	fmt.Printf("u246 float32 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u247() {
	f := func(b bool) float32 { if b { return 7 }; return v_float32 }
	x := f(true)
	fmt.Printf("u247 float32 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u248() {
	f := func(b bool) float32 { if b { return v_float32 }; return 7 }
	x := f(true)
	fmt.Printf("u248 float32 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u249() {
	f := func(b bool) float32 { if b { return 1 + 2 }; return v_float32 }
	x := f(true)
	fmt.Printf("u249 float32 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u250() {
	f := func(b bool) float32 { if b { return 'a' }; return v_float32 }
	x := f(true)
	fmt.Printf("u250 float32 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u251() {
	f := func(b bool) float32 { if b { return 1 << 3 }; return v_float32 }
	x := f(true)
	fmt.Printf("u251 float32 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u252() {
	f := func(b bool) float32 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u252 float32 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u253() {
	f := func(b bool) float32 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u253 float32 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u254() {
	f := func(b bool) (r float32) { if b { return 7 }; r = v_float32; return }
	x := f(true)
	fmt.Printf("u254 float32 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u255() {
	f := func(b bool) float32 { if b { return 6 / 2.0 }; return v_float32 }
	x := f(true)
	fmt.Printf("u255 float32 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u256() {
	f := func(b bool) float32 { g := func() float32 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u256 float32 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u257() {
	f := func(b bool) float32 { if b { return 2.5 }; return v_float32 }
	x := f(true)
	fmt.Printf("u257 float32 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u258() {
	f := func(b bool) float32 { if b { return float32(4) }; return 7 }
	x := f(true)
	fmt.Printf("u258 float32 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u259() {
	f := func(b bool) float32 { if b { return v_float32 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u259 float32 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u260() {
	f := func(b bool) float32 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u260 float32 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u261() {
	f := func(b bool) float32 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_float32 }
	x := f(true)
	fmt.Printf("u261 float32 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u262() {
	f := func(b bool) float32 { if b { return 3 / 2 }; return v_float32 }
	x := f(true)
	fmt.Printf("u262 float32 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u263() {
	f := func(b bool) float32 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u263 float32 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u264() {
	f := func(b bool) float32 { if b { return 6 | 1 }; return v_float32 }
	x := f(true)
	fmt.Printf("u264 float32 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u265() {
	f := func(b bool) float32 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u265 float32 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u266() {
	f := func(b bool) float32 { if b { return ^7 }; return v_float32 }
	x := f(true)
	fmt.Printf("u266 float32 compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u267() {
	f := func(b bool) float32 { if b { return -1 }; return v_float32 }
	x := f(true)
	fmt.Printf("u267 float32 neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u268() {
	f := func(b bool) float32 { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u268 float32 neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u269() {
	f := func(b bool) float64 { return 7 }
	x := f(true)
	fmt.Printf("u269 float64 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u270() {
	f := func(b bool) float64 { if b { return 7 }; return v_float64 }
	x := f(true)
	fmt.Printf("u270 float64 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u271() {
	f := func(b bool) float64 { if b { return v_float64 }; return 7 }
	x := f(true)
	fmt.Printf("u271 float64 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u272() {
	f := func(b bool) float64 { if b { return 1 + 2 }; return v_float64 }
	x := f(true)
	fmt.Printf("u272 float64 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u273() {
	f := func(b bool) float64 { if b { return 'a' }; return v_float64 }
	x := f(true)
	fmt.Printf("u273 float64 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u274() {
	f := func(b bool) float64 { if b { return 1 << 3 }; return v_float64 }
	x := f(true)
	fmt.Printf("u274 float64 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u275() {
	f := func(b bool) float64 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u275 float64 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u276() {
	f := func(b bool) float64 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u276 float64 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u277() {
	f := func(b bool) (r float64) { if b { return 7 }; r = v_float64; return }
	x := f(true)
	fmt.Printf("u277 float64 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u278() {
	f := func(b bool) float64 { if b { return 6 / 2.0 }; return v_float64 }
	x := f(true)
	fmt.Printf("u278 float64 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u279() {
	f := func(b bool) float64 { g := func() float64 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u279 float64 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u280() {
	f := func(b bool) float64 { if b { return 2.5 }; return v_float64 }
	x := f(true)
	fmt.Printf("u280 float64 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u281() {
	f := func(b bool) float64 { if b { return float64(4) }; return 7 }
	x := f(true)
	fmt.Printf("u281 float64 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u282() {
	f := func(b bool) float64 { if b { return v_float64 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u282 float64 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u283() {
	f := func(b bool) float64 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u283 float64 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u284() {
	f := func(b bool) float64 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_float64 }
	x := f(true)
	fmt.Printf("u284 float64 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u285() {
	f := func(b bool) float64 { if b { return 3 / 2 }; return v_float64 }
	x := f(true)
	fmt.Printf("u285 float64 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u286() {
	f := func(b bool) float64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u286 float64 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u287() {
	f := func(b bool) float64 { if b { return 6 | 1 }; return v_float64 }
	x := f(true)
	fmt.Printf("u287 float64 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u288() {
	f := func(b bool) float64 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u288 float64 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u289() {
	f := func(b bool) float64 { if b { return ^7 }; return v_float64 }
	x := f(true)
	fmt.Printf("u289 float64 compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u290() {
	f := func(b bool) float64 { if b { return -1 }; return v_float64 }
	x := f(true)
	fmt.Printf("u290 float64 neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u291() {
	f := func(b bool) float64 { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u291 float64 neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u292() {
	f := func(b bool) complex64 { return 7 }
	x := f(true)
	fmt.Printf("u292 complex64 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u293() {
	f := func(b bool) complex64 { if b { return 7 }; return v_complex64 }
	x := f(true)
	fmt.Printf("u293 complex64 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u294() {
	f := func(b bool) complex64 { if b { return v_complex64 }; return 7 }
	x := f(true)
	fmt.Printf("u294 complex64 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u295() {
	f := func(b bool) complex64 { if b { return 1 + 2 }; return v_complex64 }
	x := f(true)
	fmt.Printf("u295 complex64 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u296() {
	f := func(b bool) complex64 { if b { return 'a' }; return v_complex64 }
	x := f(true)
	fmt.Printf("u296 complex64 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u297() {
	f := func(b bool) complex64 { if b { return 1 << 3 }; return v_complex64 }
	x := f(true)
	fmt.Printf("u297 complex64 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u298() {
	f := func(b bool) complex64 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u298 complex64 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u299() {
	f := func(b bool) complex64 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u299 complex64 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u300() {
	f := func(b bool) (r complex64) { if b { return 7 }; r = v_complex64; return }
	x := f(true)
	fmt.Printf("u300 complex64 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u301() {
	f := func(b bool) complex64 { if b { return 6 / 2.0 }; return v_complex64 }
	x := f(true)
	fmt.Printf("u301 complex64 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u302() {
	f := func(b bool) complex64 { g := func() complex64 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u302 complex64 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u303() {
	f := func(b bool) complex64 { if b { return 2.5 }; return v_complex64 }
	x := f(true)
	fmt.Printf("u303 complex64 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u304() {
	f := func(b bool) complex64 { if b { return complex64(4) }; return 7 }
	x := f(true)
	fmt.Printf("u304 complex64 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u305() {
	f := func(b bool) complex64 { if b { return v_complex64 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u305 complex64 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u306() {
	f := func(b bool) complex64 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u306 complex64 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u307() {
	f := func(b bool) complex64 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_complex64 }
	x := f(true)
	fmt.Printf("u307 complex64 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u308() {
	f := func(b bool) complex64 { if b { return 3 / 2 }; return v_complex64 }
	x := f(true)
	fmt.Printf("u308 complex64 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u309() {
	f := func(b bool) complex64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u309 complex64 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u310() {
	f := func(b bool) complex64 { if b { return 6 | 1 }; return v_complex64 }
	x := f(true)
	fmt.Printf("u310 complex64 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u311() {
	f := func(b bool) complex64 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u311 complex64 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u312() {
	f := func(b bool) complex64 { if b { return ^7 }; return v_complex64 }
	x := f(true)
	fmt.Printf("u312 complex64 compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u313() {
	f := func(b bool) complex64 { if b { return -1 }; return v_complex64 }
	x := f(true)
	fmt.Printf("u313 complex64 neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u314() {
	f := func(b bool) complex64 { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u314 complex64 neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u315() {
	f := func(b bool) complex64 { if b { return 2i }; return v_complex64 }
	x := f(true)
	fmt.Printf("u315 complex64 imag+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u316() {
	f := func(b bool) complex64 { if b { return 1 + 2i }; return 3 }
	x := f(true)
	fmt.Printf("u316 complex64 cplx %v %v %v %T\n", f != nil, x, f(false), x)
}

func u317() {
	f := func(b bool) complex128 { return 7 }
	x := f(true)
	fmt.Printf("u317 complex128 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u318() {
	f := func(b bool) complex128 { if b { return 7 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u318 complex128 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u319() {
	f := func(b bool) complex128 { if b { return v_complex128 }; return 7 }
	x := f(true)
	fmt.Printf("u319 complex128 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u320() {
	f := func(b bool) complex128 { if b { return 1 + 2 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u320 complex128 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u321() {
	f := func(b bool) complex128 { if b { return 'a' }; return v_complex128 }
	x := f(true)
	fmt.Printf("u321 complex128 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u322() {
	f := func(b bool) complex128 { if b { return 1 << 3 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u322 complex128 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u323() {
	f := func(b bool) complex128 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u323 complex128 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u324() {
	f := func(b bool) complex128 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u324 complex128 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u325() {
	f := func(b bool) (r complex128) { if b { return 7 }; r = v_complex128; return }
	x := f(true)
	fmt.Printf("u325 complex128 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u326() {
	f := func(b bool) complex128 { if b { return 6 / 2.0 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u326 complex128 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u327() {
	f := func(b bool) complex128 { g := func() complex128 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u327 complex128 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u328() {
	f := func(b bool) complex128 { if b { return 2.5 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u328 complex128 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u329() {
	f := func(b bool) complex128 { if b { return complex128(4) }; return 7 }
	x := f(true)
	fmt.Printf("u329 complex128 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u330() {
	f := func(b bool) complex128 { if b { return v_complex128 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u330 complex128 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u331() {
	f := func(b bool) complex128 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u331 complex128 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u332() {
	f := func(b bool) complex128 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_complex128 }
	x := f(true)
	fmt.Printf("u332 complex128 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u333() {
	f := func(b bool) complex128 { if b { return 3 / 2 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u333 complex128 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u334() {
	f := func(b bool) complex128 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u334 complex128 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u335() {
	f := func(b bool) complex128 { if b { return 6 | 1 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u335 complex128 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u336() {
	f := func(b bool) complex128 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u336 complex128 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u337() {
	f := func(b bool) complex128 { if b { return ^7 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u337 complex128 compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u338() {
	f := func(b bool) complex128 { if b { return -1 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u338 complex128 neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u339() {
	f := func(b bool) complex128 { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u339 complex128 neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u340() {
	f := func(b bool) complex128 { if b { return 2i }; return v_complex128 }
	x := f(true)
	fmt.Printf("u340 complex128 imag+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u341() {
	f := func(b bool) complex128 { if b { return 1 + 2i }; return 3 }
	x := f(true)
	fmt.Printf("u341 complex128 cplx %v %v %v %T\n", f != nil, x, f(false), x)
}

func u342() {
	f := func(b bool) MyInt { return 7 }
	x := f(true)
	fmt.Printf("u342 MyInt lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u343() {
	f := func(b bool) MyInt { if b { return 7 }; return v_MyInt }
	x := f(true)
	fmt.Printf("u343 MyInt lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u344() {
	f := func(b bool) MyInt { if b { return v_MyInt }; return 7 }
	x := f(true)
	fmt.Printf("u344 MyInt typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u345() {
	f := func(b bool) MyInt { if b { return 1 + 2 }; return v_MyInt }
	x := f(true)
	fmt.Printf("u345 MyInt expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u346() {
	f := func(b bool) MyInt { if b { return 'a' }; return v_MyInt }
	x := f(true)
	fmt.Printf("u346 MyInt rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u347() {
	f := func(b bool) MyInt { if b { return 1 << 3 }; return v_MyInt }
	x := f(true)
	fmt.Printf("u347 MyInt shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u348() {
	f := func(b bool) MyInt { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u348 MyInt lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u349() {
	f := func(b bool) MyInt { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u349 MyInt lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u350() {
	f := func(b bool) (r MyInt) { if b { return 7 }; r = v_MyInt; return }
	x := f(true)
	fmt.Printf("u350 MyInt named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u351() {
	f := func(b bool) MyInt { if b { return 6 / 2.0 }; return v_MyInt }
	x := f(true)
	fmt.Printf("u351 MyInt quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u352() {
	f := func(b bool) MyInt { g := func() MyInt { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u352 MyInt nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u353() {
	f := func(b bool) MyInt { if b { return 2.0 }; return v_MyInt }
	x := f(true)
	fmt.Printf("u353 MyInt flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u354() {
	f := func(b bool) MyInt { if b { return MyInt(4) }; return 7 }
	x := f(true)
	fmt.Printf("u354 MyInt conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u355() {
	f := func(b bool) MyInt { if b { return v_MyInt + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u355 MyInt arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u356() {
	f := func(b bool) MyInt { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u356 MyInt switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u357() {
	f := func(b bool) MyInt { for i := 0; i < 3; i++ { if b { return 5 } }; return v_MyInt }
	x := f(true)
	fmt.Printf("u357 MyInt loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u358() {
	f := func(b bool) MyInt { if b { return 3 / 2 }; return v_MyInt }
	x := f(true)
	fmt.Printf("u358 MyInt iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u359() {
	f := func(b bool) MyInt { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u359 MyInt iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u360() {
	f := func(b bool) MyInt { if b { return 6 | 1 }; return v_MyInt }
	x := f(true)
	fmt.Printf("u360 MyInt bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u361() {
	f := func(b bool) MyInt { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u361 MyInt quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u362() {
	f := func(b bool) MyInt { if b { return ^7 }; return v_MyInt }
	x := f(true)
	fmt.Printf("u362 MyInt compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u363() {
	f := func(b bool) MyInt { if b { return -1 }; return v_MyInt }
	x := f(true)
	fmt.Printf("u363 MyInt neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u364() {
	f := func(b bool) MyInt { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u364 MyInt neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u365() {
	f := func(b bool) MyInt { if b { return 0x7f &^ 3 }; return v_MyInt }
	x := f(true)
	fmt.Printf("u365 MyInt mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u366() {
	f := func(b bool) MyI64 { return 7 }
	x := f(true)
	fmt.Printf("u366 MyI64 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u367() {
	f := func(b bool) MyI64 { if b { return 7 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u367 MyI64 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u368() {
	f := func(b bool) MyI64 { if b { return v_MyI64 }; return 7 }
	x := f(true)
	fmt.Printf("u368 MyI64 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u369() {
	f := func(b bool) MyI64 { if b { return 1 + 2 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u369 MyI64 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u370() {
	f := func(b bool) MyI64 { if b { return 'a' }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u370 MyI64 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u371() {
	f := func(b bool) MyI64 { if b { return 1 << 3 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u371 MyI64 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u372() {
	f := func(b bool) MyI64 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u372 MyI64 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u373() {
	f := func(b bool) MyI64 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u373 MyI64 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u374() {
	f := func(b bool) (r MyI64) { if b { return 7 }; r = v_MyI64; return }
	x := f(true)
	fmt.Printf("u374 MyI64 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u375() {
	f := func(b bool) MyI64 { if b { return 6 / 2.0 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u375 MyI64 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u376() {
	f := func(b bool) MyI64 { g := func() MyI64 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u376 MyI64 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u377() {
	f := func(b bool) MyI64 { if b { return 2.0 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u377 MyI64 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u378() {
	f := func(b bool) MyI64 { if b { return MyI64(4) }; return 7 }
	x := f(true)
	fmt.Printf("u378 MyI64 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u379() {
	f := func(b bool) MyI64 { if b { return v_MyI64 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u379 MyI64 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u380() {
	f := func(b bool) MyI64 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u380 MyI64 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u381() {
	f := func(b bool) MyI64 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u381 MyI64 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u382() {
	f := func(b bool) MyI64 { if b { return 3 / 2 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u382 MyI64 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u383() {
	f := func(b bool) MyI64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u383 MyI64 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u384() {
	f := func(b bool) MyI64 { if b { return 6 | 1 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u384 MyI64 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u385() {
	f := func(b bool) MyI64 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u385 MyI64 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u386() {
	f := func(b bool) MyI64 { if b { return ^7 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u386 MyI64 compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u387() {
	f := func(b bool) MyI64 { if b { return -1 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u387 MyI64 neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u388() {
	f := func(b bool) MyI64 { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u388 MyI64 neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u389() {
	f := func(b bool) MyI64 { if b { return 0x7f &^ 3 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u389 MyI64 mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u390() {
	f := func(b bool) MyI32 { return 7 }
	x := f(true)
	fmt.Printf("u390 MyI32 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u391() {
	f := func(b bool) MyI32 { if b { return 7 }; return v_MyI32 }
	x := f(true)
	fmt.Printf("u391 MyI32 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u392() {
	f := func(b bool) MyI32 { if b { return v_MyI32 }; return 7 }
	x := f(true)
	fmt.Printf("u392 MyI32 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u393() {
	f := func(b bool) MyI32 { if b { return 1 + 2 }; return v_MyI32 }
	x := f(true)
	fmt.Printf("u393 MyI32 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u394() {
	f := func(b bool) MyI32 { if b { return 'a' }; return v_MyI32 }
	x := f(true)
	fmt.Printf("u394 MyI32 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u395() {
	f := func(b bool) MyI32 { if b { return 1 << 3 }; return v_MyI32 }
	x := f(true)
	fmt.Printf("u395 MyI32 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u396() {
	f := func(b bool) MyI32 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u396 MyI32 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u397() {
	f := func(b bool) MyI32 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u397 MyI32 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u398() {
	f := func(b bool) (r MyI32) { if b { return 7 }; r = v_MyI32; return }
	x := f(true)
	fmt.Printf("u398 MyI32 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u399() {
	f := func(b bool) MyI32 { if b { return 6 / 2.0 }; return v_MyI32 }
	x := f(true)
	fmt.Printf("u399 MyI32 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u400() {
	f := func(b bool) MyI32 { g := func() MyI32 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u400 MyI32 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u401() {
	f := func(b bool) MyI32 { if b { return 2.0 }; return v_MyI32 }
	x := f(true)
	fmt.Printf("u401 MyI32 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u402() {
	f := func(b bool) MyI32 { if b { return MyI32(4) }; return 7 }
	x := f(true)
	fmt.Printf("u402 MyI32 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u403() {
	f := func(b bool) MyI32 { if b { return v_MyI32 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u403 MyI32 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u404() {
	f := func(b bool) MyI32 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u404 MyI32 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u405() {
	f := func(b bool) MyI32 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_MyI32 }
	x := f(true)
	fmt.Printf("u405 MyI32 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u406() {
	f := func(b bool) MyI32 { if b { return 3 / 2 }; return v_MyI32 }
	x := f(true)
	fmt.Printf("u406 MyI32 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u407() {
	f := func(b bool) MyI32 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u407 MyI32 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u408() {
	f := func(b bool) MyI32 { if b { return 6 | 1 }; return v_MyI32 }
	x := f(true)
	fmt.Printf("u408 MyI32 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u409() {
	f := func(b bool) MyI32 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u409 MyI32 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u410() {
	f := func(b bool) MyI32 { if b { return ^7 }; return v_MyI32 }
	x := f(true)
	fmt.Printf("u410 MyI32 compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u411() {
	f := func(b bool) MyI32 { if b { return -1 }; return v_MyI32 }
	x := f(true)
	fmt.Printf("u411 MyI32 neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u412() {
	f := func(b bool) MyI32 { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u412 MyI32 neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u413() {
	f := func(b bool) MyI32 { if b { return 0x7f &^ 3 }; return v_MyI32 }
	x := f(true)
	fmt.Printf("u413 MyI32 mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u414() {
	f := func(b bool) MyI8 { return 7 }
	x := f(true)
	fmt.Printf("u414 MyI8 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u415() {
	f := func(b bool) MyI8 { if b { return 7 }; return v_MyI8 }
	x := f(true)
	fmt.Printf("u415 MyI8 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u416() {
	f := func(b bool) MyI8 { if b { return v_MyI8 }; return 7 }
	x := f(true)
	fmt.Printf("u416 MyI8 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u417() {
	f := func(b bool) MyI8 { if b { return 1 + 2 }; return v_MyI8 }
	x := f(true)
	fmt.Printf("u417 MyI8 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u418() {
	f := func(b bool) MyI8 { if b { return 'a' }; return v_MyI8 }
	x := f(true)
	fmt.Printf("u418 MyI8 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u419() {
	f := func(b bool) MyI8 { if b { return 1 << 3 }; return v_MyI8 }
	x := f(true)
	fmt.Printf("u419 MyI8 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u420() {
	f := func(b bool) MyI8 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u420 MyI8 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u421() {
	f := func(b bool) MyI8 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u421 MyI8 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u422() {
	f := func(b bool) (r MyI8) { if b { return 7 }; r = v_MyI8; return }
	x := f(true)
	fmt.Printf("u422 MyI8 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u423() {
	f := func(b bool) MyI8 { if b { return 6 / 2.0 }; return v_MyI8 }
	x := f(true)
	fmt.Printf("u423 MyI8 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u424() {
	f := func(b bool) MyI8 { g := func() MyI8 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u424 MyI8 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u425() {
	f := func(b bool) MyI8 { if b { return 2.0 }; return v_MyI8 }
	x := f(true)
	fmt.Printf("u425 MyI8 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u426() {
	f := func(b bool) MyI8 { if b { return MyI8(4) }; return 7 }
	x := f(true)
	fmt.Printf("u426 MyI8 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u427() {
	f := func(b bool) MyI8 { if b { return v_MyI8 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u427 MyI8 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u428() {
	f := func(b bool) MyI8 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u428 MyI8 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u429() {
	f := func(b bool) MyI8 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_MyI8 }
	x := f(true)
	fmt.Printf("u429 MyI8 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u430() {
	f := func(b bool) MyI8 { if b { return 3 / 2 }; return v_MyI8 }
	x := f(true)
	fmt.Printf("u430 MyI8 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u431() {
	f := func(b bool) MyI8 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u431 MyI8 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u432() {
	f := func(b bool) MyI8 { if b { return 6 | 1 }; return v_MyI8 }
	x := f(true)
	fmt.Printf("u432 MyI8 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u433() {
	f := func(b bool) MyI8 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u433 MyI8 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u434() {
	f := func(b bool) MyI8 { if b { return ^7 }; return v_MyI8 }
	x := f(true)
	fmt.Printf("u434 MyI8 compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u435() {
	f := func(b bool) MyI8 { if b { return -1 }; return v_MyI8 }
	x := f(true)
	fmt.Printf("u435 MyI8 neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u436() {
	f := func(b bool) MyI8 { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u436 MyI8 neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u437() {
	f := func(b bool) MyU8 { return 7 }
	x := f(true)
	fmt.Printf("u437 MyU8 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u438() {
	f := func(b bool) MyU8 { if b { return 7 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u438 MyU8 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u439() {
	f := func(b bool) MyU8 { if b { return v_MyU8 }; return 7 }
	x := f(true)
	fmt.Printf("u439 MyU8 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u440() {
	f := func(b bool) MyU8 { if b { return 1 + 2 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u440 MyU8 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u441() {
	f := func(b bool) MyU8 { if b { return 'a' }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u441 MyU8 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u442() {
	f := func(b bool) MyU8 { if b { return 1 << 3 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u442 MyU8 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u443() {
	f := func(b bool) MyU8 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u443 MyU8 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u444() {
	f := func(b bool) MyU8 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u444 MyU8 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u445() {
	f := func(b bool) (r MyU8) { if b { return 7 }; r = v_MyU8; return }
	x := f(true)
	fmt.Printf("u445 MyU8 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u446() {
	f := func(b bool) MyU8 { if b { return 6 / 2.0 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u446 MyU8 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u447() {
	f := func(b bool) MyU8 { g := func() MyU8 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u447 MyU8 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u448() {
	f := func(b bool) MyU8 { if b { return 2.0 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u448 MyU8 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u449() {
	f := func(b bool) MyU8 { if b { return MyU8(4) }; return 7 }
	x := f(true)
	fmt.Printf("u449 MyU8 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u450() {
	f := func(b bool) MyU8 { if b { return v_MyU8 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u450 MyU8 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u451() {
	f := func(b bool) MyU8 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u451 MyU8 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u452() {
	f := func(b bool) MyU8 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u452 MyU8 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u453() {
	f := func(b bool) MyU8 { if b { return 3 / 2 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u453 MyU8 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u454() {
	f := func(b bool) MyU8 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u454 MyU8 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u455() {
	f := func(b bool) MyU8 { if b { return 6 | 1 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u455 MyU8 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u456() {
	f := func(b bool) MyU8 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u456 MyU8 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u457() {
	f := func(b bool) MyU8 { if b { return 0x7f &^ 3 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u457 MyU8 mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u458() {
	f := func(b bool) MyU16 { return 7 }
	x := f(true)
	fmt.Printf("u458 MyU16 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u459() {
	f := func(b bool) MyU16 { if b { return 7 }; return v_MyU16 }
	x := f(true)
	fmt.Printf("u459 MyU16 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u460() {
	f := func(b bool) MyU16 { if b { return v_MyU16 }; return 7 }
	x := f(true)
	fmt.Printf("u460 MyU16 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u461() {
	f := func(b bool) MyU16 { if b { return 1 + 2 }; return v_MyU16 }
	x := f(true)
	fmt.Printf("u461 MyU16 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u462() {
	f := func(b bool) MyU16 { if b { return 'a' }; return v_MyU16 }
	x := f(true)
	fmt.Printf("u462 MyU16 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u463() {
	f := func(b bool) MyU16 { if b { return 1 << 3 }; return v_MyU16 }
	x := f(true)
	fmt.Printf("u463 MyU16 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u464() {
	f := func(b bool) MyU16 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u464 MyU16 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u465() {
	f := func(b bool) MyU16 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u465 MyU16 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u466() {
	f := func(b bool) (r MyU16) { if b { return 7 }; r = v_MyU16; return }
	x := f(true)
	fmt.Printf("u466 MyU16 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u467() {
	f := func(b bool) MyU16 { if b { return 6 / 2.0 }; return v_MyU16 }
	x := f(true)
	fmt.Printf("u467 MyU16 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u468() {
	f := func(b bool) MyU16 { g := func() MyU16 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u468 MyU16 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u469() {
	f := func(b bool) MyU16 { if b { return 2.0 }; return v_MyU16 }
	x := f(true)
	fmt.Printf("u469 MyU16 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u470() {
	f := func(b bool) MyU16 { if b { return MyU16(4) }; return 7 }
	x := f(true)
	fmt.Printf("u470 MyU16 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u471() {
	f := func(b bool) MyU16 { if b { return v_MyU16 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u471 MyU16 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u472() {
	f := func(b bool) MyU16 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u472 MyU16 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u473() {
	f := func(b bool) MyU16 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_MyU16 }
	x := f(true)
	fmt.Printf("u473 MyU16 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u474() {
	f := func(b bool) MyU16 { if b { return 3 / 2 }; return v_MyU16 }
	x := f(true)
	fmt.Printf("u474 MyU16 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u475() {
	f := func(b bool) MyU16 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u475 MyU16 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u476() {
	f := func(b bool) MyU16 { if b { return 6 | 1 }; return v_MyU16 }
	x := f(true)
	fmt.Printf("u476 MyU16 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u477() {
	f := func(b bool) MyU16 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u477 MyU16 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u478() {
	f := func(b bool) MyU16 { if b { return 0x7f &^ 3 }; return v_MyU16 }
	x := f(true)
	fmt.Printf("u478 MyU16 mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u479() {
	f := func(b bool) MyU64 { return 7 }
	x := f(true)
	fmt.Printf("u479 MyU64 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u480() {
	f := func(b bool) MyU64 { if b { return 7 }; return v_MyU64 }
	x := f(true)
	fmt.Printf("u480 MyU64 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u481() {
	f := func(b bool) MyU64 { if b { return v_MyU64 }; return 7 }
	x := f(true)
	fmt.Printf("u481 MyU64 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u482() {
	f := func(b bool) MyU64 { if b { return 1 + 2 }; return v_MyU64 }
	x := f(true)
	fmt.Printf("u482 MyU64 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u483() {
	f := func(b bool) MyU64 { if b { return 'a' }; return v_MyU64 }
	x := f(true)
	fmt.Printf("u483 MyU64 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u484() {
	f := func(b bool) MyU64 { if b { return 1 << 3 }; return v_MyU64 }
	x := f(true)
	fmt.Printf("u484 MyU64 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u485() {
	f := func(b bool) MyU64 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u485 MyU64 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u486() {
	f := func(b bool) MyU64 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u486 MyU64 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u487() {
	f := func(b bool) (r MyU64) { if b { return 7 }; r = v_MyU64; return }
	x := f(true)
	fmt.Printf("u487 MyU64 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u488() {
	f := func(b bool) MyU64 { if b { return 6 / 2.0 }; return v_MyU64 }
	x := f(true)
	fmt.Printf("u488 MyU64 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u489() {
	f := func(b bool) MyU64 { g := func() MyU64 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u489 MyU64 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u490() {
	f := func(b bool) MyU64 { if b { return 2.0 }; return v_MyU64 }
	x := f(true)
	fmt.Printf("u490 MyU64 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u491() {
	f := func(b bool) MyU64 { if b { return MyU64(4) }; return 7 }
	x := f(true)
	fmt.Printf("u491 MyU64 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u492() {
	f := func(b bool) MyU64 { if b { return v_MyU64 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u492 MyU64 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u493() {
	f := func(b bool) MyU64 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u493 MyU64 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u494() {
	f := func(b bool) MyU64 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_MyU64 }
	x := f(true)
	fmt.Printf("u494 MyU64 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u495() {
	f := func(b bool) MyU64 { if b { return 3 / 2 }; return v_MyU64 }
	x := f(true)
	fmt.Printf("u495 MyU64 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u496() {
	f := func(b bool) MyU64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u496 MyU64 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u497() {
	f := func(b bool) MyU64 { if b { return 6 | 1 }; return v_MyU64 }
	x := f(true)
	fmt.Printf("u497 MyU64 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u498() {
	f := func(b bool) MyU64 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u498 MyU64 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u499() {
	f := func(b bool) MyU64 { if b { return 0x7f &^ 3 }; return v_MyU64 }
	x := f(true)
	fmt.Printf("u499 MyU64 mask+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u500() {
	f := func(b bool) MyF { return 7 }
	x := f(true)
	fmt.Printf("u500 MyF lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u501() {
	f := func(b bool) MyF { if b { return 7 }; return v_MyF }
	x := f(true)
	fmt.Printf("u501 MyF lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u502() {
	f := func(b bool) MyF { if b { return v_MyF }; return 7 }
	x := f(true)
	fmt.Printf("u502 MyF typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u503() {
	f := func(b bool) MyF { if b { return 1 + 2 }; return v_MyF }
	x := f(true)
	fmt.Printf("u503 MyF expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u504() {
	f := func(b bool) MyF { if b { return 'a' }; return v_MyF }
	x := f(true)
	fmt.Printf("u504 MyF rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u505() {
	f := func(b bool) MyF { if b { return 1 << 3 }; return v_MyF }
	x := f(true)
	fmt.Printf("u505 MyF shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u506() {
	f := func(b bool) MyF { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u506 MyF lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u507() {
	f := func(b bool) MyF { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u507 MyF lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u508() {
	f := func(b bool) (r MyF) { if b { return 7 }; r = v_MyF; return }
	x := f(true)
	fmt.Printf("u508 MyF named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u509() {
	f := func(b bool) MyF { if b { return 6 / 2.0 }; return v_MyF }
	x := f(true)
	fmt.Printf("u509 MyF quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u510() {
	f := func(b bool) MyF { g := func() MyF { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u510 MyF nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u511() {
	f := func(b bool) MyF { if b { return 2.5 }; return v_MyF }
	x := f(true)
	fmt.Printf("u511 MyF flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u512() {
	f := func(b bool) MyF { if b { return MyF(4) }; return 7 }
	x := f(true)
	fmt.Printf("u512 MyF conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u513() {
	f := func(b bool) MyF { if b { return v_MyF + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u513 MyF arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u514() {
	f := func(b bool) MyF { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u514 MyF switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u515() {
	f := func(b bool) MyF { for i := 0; i < 3; i++ { if b { return 5 } }; return v_MyF }
	x := f(true)
	fmt.Printf("u515 MyF loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u516() {
	f := func(b bool) MyF { if b { return 3 / 2 }; return v_MyF }
	x := f(true)
	fmt.Printf("u516 MyF iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u517() {
	f := func(b bool) MyF { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u517 MyF iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u518() {
	f := func(b bool) MyF { if b { return 6 | 1 }; return v_MyF }
	x := f(true)
	fmt.Printf("u518 MyF bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u519() {
	f := func(b bool) MyF { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u519 MyF quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u520() {
	f := func(b bool) MyF { if b { return ^7 }; return v_MyF }
	x := f(true)
	fmt.Printf("u520 MyF compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u521() {
	f := func(b bool) MyF { if b { return -1 }; return v_MyF }
	x := f(true)
	fmt.Printf("u521 MyF neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u522() {
	f := func(b bool) MyF { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u522 MyF neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u523() {
	f := func(b bool) MyF32 { return 7 }
	x := f(true)
	fmt.Printf("u523 MyF32 lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u524() {
	f := func(b bool) MyF32 { if b { return 7 }; return v_MyF32 }
	x := f(true)
	fmt.Printf("u524 MyF32 lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u525() {
	f := func(b bool) MyF32 { if b { return v_MyF32 }; return 7 }
	x := f(true)
	fmt.Printf("u525 MyF32 typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u526() {
	f := func(b bool) MyF32 { if b { return 1 + 2 }; return v_MyF32 }
	x := f(true)
	fmt.Printf("u526 MyF32 expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u527() {
	f := func(b bool) MyF32 { if b { return 'a' }; return v_MyF32 }
	x := f(true)
	fmt.Printf("u527 MyF32 rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u528() {
	f := func(b bool) MyF32 { if b { return 1 << 3 }; return v_MyF32 }
	x := f(true)
	fmt.Printf("u528 MyF32 shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u529() {
	f := func(b bool) MyF32 { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u529 MyF32 lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u530() {
	f := func(b bool) MyF32 { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u530 MyF32 lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u531() {
	f := func(b bool) (r MyF32) { if b { return 7 }; r = v_MyF32; return }
	x := f(true)
	fmt.Printf("u531 MyF32 named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u532() {
	f := func(b bool) MyF32 { if b { return 6 / 2.0 }; return v_MyF32 }
	x := f(true)
	fmt.Printf("u532 MyF32 quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u533() {
	f := func(b bool) MyF32 { g := func() MyF32 { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u533 MyF32 nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u534() {
	f := func(b bool) MyF32 { if b { return 2.5 }; return v_MyF32 }
	x := f(true)
	fmt.Printf("u534 MyF32 flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u535() {
	f := func(b bool) MyF32 { if b { return MyF32(4) }; return 7 }
	x := f(true)
	fmt.Printf("u535 MyF32 conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u536() {
	f := func(b bool) MyF32 { if b { return v_MyF32 + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u536 MyF32 arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u537() {
	f := func(b bool) MyF32 { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u537 MyF32 switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u538() {
	f := func(b bool) MyF32 { for i := 0; i < 3; i++ { if b { return 5 } }; return v_MyF32 }
	x := f(true)
	fmt.Printf("u538 MyF32 loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u539() {
	f := func(b bool) MyF32 { if b { return 3 / 2 }; return v_MyF32 }
	x := f(true)
	fmt.Printf("u539 MyF32 iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u540() {
	f := func(b bool) MyF32 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u540 MyF32 iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u541() {
	f := func(b bool) MyF32 { if b { return 6 | 1 }; return v_MyF32 }
	x := f(true)
	fmt.Printf("u541 MyF32 bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u542() {
	f := func(b bool) MyF32 { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u542 MyF32 quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u543() {
	f := func(b bool) MyF32 { if b { return ^7 }; return v_MyF32 }
	x := f(true)
	fmt.Printf("u543 MyF32 compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u544() {
	f := func(b bool) MyF32 { if b { return -1 }; return v_MyF32 }
	x := f(true)
	fmt.Printf("u544 MyF32 neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u545() {
	f := func(b bool) MyF32 { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u545 MyF32 neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u546() {
	f := func(b bool) MyC { return 7 }
	x := f(true)
	fmt.Printf("u546 MyC lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u547() {
	f := func(b bool) MyC { if b { return 7 }; return v_MyC }
	x := f(true)
	fmt.Printf("u547 MyC lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u548() {
	f := func(b bool) MyC { if b { return v_MyC }; return 7 }
	x := f(true)
	fmt.Printf("u548 MyC typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u549() {
	f := func(b bool) MyC { if b { return 1 + 2 }; return v_MyC }
	x := f(true)
	fmt.Printf("u549 MyC expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u550() {
	f := func(b bool) MyC { if b { return 'a' }; return v_MyC }
	x := f(true)
	fmt.Printf("u550 MyC rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u551() {
	f := func(b bool) MyC { if b { return 1 << 3 }; return v_MyC }
	x := f(true)
	fmt.Printf("u551 MyC shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u552() {
	f := func(b bool) MyC { if b { return 7 }; return 1 << 3 }
	x := f(true)
	fmt.Printf("u552 MyC lit+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u553() {
	f := func(b bool) MyC { if b { return 7 }; return 'a' }
	x := f(true)
	fmt.Printf("u553 MyC lit+rune %v %v %v %T\n", f != nil, x, f(false), x)
}

func u554() {
	f := func(b bool) (r MyC) { if b { return 7 }; r = v_MyC; return }
	x := f(true)
	fmt.Printf("u554 MyC named %v %v %v %T\n", f != nil, x, f(false), x)
}

func u555() {
	f := func(b bool) MyC { if b { return 6 / 2.0 }; return v_MyC }
	x := f(true)
	fmt.Printf("u555 MyC quot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u556() {
	f := func(b bool) MyC { g := func() MyC { return 7 }; if b { return g() }; return 2 }
	x := f(true)
	fmt.Printf("u556 MyC nested %v %v %v %T\n", f != nil, x, f(false), x)
}

func u557() {
	f := func(b bool) MyC { if b { return 2.5 }; return v_MyC }
	x := f(true)
	fmt.Printf("u557 MyC flit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u558() {
	f := func(b bool) MyC { if b { return MyC(4) }; return 7 }
	x := f(true)
	fmt.Printf("u558 MyC conv+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u559() {
	f := func(b bool) MyC { if b { return v_MyC + 1 }; return 7 }
	x := f(true)
	fmt.Printf("u559 MyC arith+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u560() {
	f := func(b bool) MyC { switch { case b: return 1; default: return 2 } }
	x := f(true)
	fmt.Printf("u560 MyC switch %v %v %v %T\n", f != nil, x, f(false), x)
}

func u561() {
	f := func(b bool) MyC { for i := 0; i < 3; i++ { if b { return 5 } }; return v_MyC }
	x := f(true)
	fmt.Printf("u561 MyC loop %v %v %v %T\n", f != nil, x, f(false), x)
}

func u562() {
	f := func(b bool) MyC { if b { return 3 / 2 }; return v_MyC }
	x := f(true)
	fmt.Printf("u562 MyC iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u563() {
	f := func(b bool) MyC { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u563 MyC iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u564() {
	f := func(b bool) MyC { if b { return 6 | 1 }; return v_MyC }
	x := f(true)
	fmt.Printf("u564 MyC bit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u565() {
	f := func(b bool) MyC { if b { return 9 / 2 + 1 << 3 }; return 3 / 2 + 5 / 2 }
	x := f(true)
	fmt.Printf("u565 MyC quot+shift %v %v %v %T\n", f != nil, x, f(false), x)
}

func u566() {
	f := func(b bool) MyC { if b { return ^7 }; return v_MyC }
	x := f(true)
	fmt.Printf("u566 MyC compl+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u567() {
	f := func(b bool) MyC { if b { return -1 }; return v_MyC }
	x := f(true)
	fmt.Printf("u567 MyC neg+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u568() {
	f := func(b bool) MyC { if b { return -1 }; return +1 }
	x := f(true)
	fmt.Printf("u568 MyC neg %v %v %v %T\n", f != nil, x, f(false), x)
}

func u569() {
	f := func(b bool) MyC { if b { return 2i }; return v_MyC }
	x := f(true)
	fmt.Printf("u569 MyC imag+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u570() {
	f := func(b bool) MyC { if b { return 1 + 2i }; return 3 }
	x := f(true)
	fmt.Printf("u570 MyC cplx %v %v %v %T\n", f != nil, x, f(false), x)
}

func u571() {
	var f = func(b bool) int { return 7 }
	x := f(true)
	fmt.Printf("u571 int var/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u572() {
	var f = func(b bool) int { if b { return 7 }; return v_int }
	x := f(true)
	fmt.Printf("u572 int var/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u573() {
	var f = func(b bool) int { if b { return v_int }; return 7 }
	x := f(true)
	fmt.Printf("u573 int var/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u574() {
	var f = func(b bool) int { if b { return 1 + 2 }; return v_int }
	x := f(true)
	fmt.Printf("u574 int var/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u575() {
	var f = func(b bool) int { if b { return 'a' }; return v_int }
	x := f(true)
	fmt.Printf("u575 int var/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u576() {
	var f = func(b bool) int { if b { return 1 << 3 }; return v_int }
	x := f(true)
	fmt.Printf("u576 int var/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u577() {
	var f = func(b bool) int { if b { return 3 / 2 }; return v_int }
	x := f(true)
	fmt.Printf("u577 int var/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u578() {
	var f = func(b bool) int { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u578 int var/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u579() {
	var f func(bool) int = func(b bool) int { return 7 }
	x := f(true)
	fmt.Printf("u579 int vartyped/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u580() {
	var f func(bool) int = func(b bool) int { if b { return 7 }; return v_int }
	x := f(true)
	fmt.Printf("u580 int vartyped/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u581() {
	var f func(bool) int = func(b bool) int { if b { return v_int }; return 7 }
	x := f(true)
	fmt.Printf("u581 int vartyped/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u582() {
	var f func(bool) int = func(b bool) int { if b { return 1 + 2 }; return v_int }
	x := f(true)
	fmt.Printf("u582 int vartyped/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u583() {
	var f func(bool) int = func(b bool) int { if b { return 'a' }; return v_int }
	x := f(true)
	fmt.Printf("u583 int vartyped/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u584() {
	var f func(bool) int = func(b bool) int { if b { return 1 << 3 }; return v_int }
	x := f(true)
	fmt.Printf("u584 int vartyped/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u585() {
	var f func(bool) int = func(b bool) int { if b { return 3 / 2 }; return v_int }
	x := f(true)
	fmt.Printf("u585 int vartyped/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u586() {
	var f func(bool) int = func(b bool) int { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u586 int vartyped/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u587() {
	f := func(b bool) int { return v_int }
	f = func(b bool) int { return 7 }
	x := f(true)
	fmt.Printf("u587 int reassign/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u588() {
	f := func(b bool) int { return v_int }
	f = func(b bool) int { if b { return 7 }; return v_int }
	x := f(true)
	fmt.Printf("u588 int reassign/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u589() {
	f := func(b bool) int { return v_int }
	f = func(b bool) int { if b { return v_int }; return 7 }
	x := f(true)
	fmt.Printf("u589 int reassign/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u590() {
	f := func(b bool) int { return v_int }
	f = func(b bool) int { if b { return 1 + 2 }; return v_int }
	x := f(true)
	fmt.Printf("u590 int reassign/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u591() {
	f := func(b bool) int { return v_int }
	f = func(b bool) int { if b { return 'a' }; return v_int }
	x := f(true)
	fmt.Printf("u591 int reassign/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u592() {
	f := func(b bool) int { return v_int }
	f = func(b bool) int { if b { return 1 << 3 }; return v_int }
	x := f(true)
	fmt.Printf("u592 int reassign/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u593() {
	f := func(b bool) int { return v_int }
	f = func(b bool) int { if b { return 3 / 2 }; return v_int }
	x := f(true)
	fmt.Printf("u593 int reassign/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u594() {
	f := func(b bool) int { return v_int }
	f = func(b bool) int { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u594 int reassign/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u595() {
	var s struct{ f func(bool) int }
	s.f = func(b bool) int { return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u595 int field/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u596() {
	var s struct{ f func(bool) int }
	s.f = func(b bool) int { if b { return 7 }; return v_int }
	f := s.f
	x := f(true)
	fmt.Printf("u596 int field/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u597() {
	var s struct{ f func(bool) int }
	s.f = func(b bool) int { if b { return v_int }; return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u597 int field/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u598() {
	var s struct{ f func(bool) int }
	s.f = func(b bool) int { if b { return 1 + 2 }; return v_int }
	f := s.f
	x := f(true)
	fmt.Printf("u598 int field/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u599() {
	var s struct{ f func(bool) int }
	s.f = func(b bool) int { if b { return 'a' }; return v_int }
	f := s.f
	x := f(true)
	fmt.Printf("u599 int field/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u600() {
	var s struct{ f func(bool) int }
	s.f = func(b bool) int { if b { return 1 << 3 }; return v_int }
	f := s.f
	x := f(true)
	fmt.Printf("u600 int field/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u601() {
	var s struct{ f func(bool) int }
	s.f = func(b bool) int { if b { return 3 / 2 }; return v_int }
	f := s.f
	x := f(true)
	fmt.Printf("u601 int field/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u602() {
	var s struct{ f func(bool) int }
	s.f = func(b bool) int { if b { return 3 / 2 }; return 7 % 4 }
	f := s.f
	x := f(true)
	fmt.Printf("u602 int field/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u603() {
	m := map[string]func(bool) int{}
	m["a"] = func(b bool) int { return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u603 int mapel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u604() {
	m := map[string]func(bool) int{}
	m["a"] = func(b bool) int { if b { return 7 }; return v_int }
	f := m["a"]
	x := f(true)
	fmt.Printf("u604 int mapel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u605() {
	m := map[string]func(bool) int{}
	m["a"] = func(b bool) int { if b { return v_int }; return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u605 int mapel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u606() {
	m := map[string]func(bool) int{}
	m["a"] = func(b bool) int { if b { return 1 + 2 }; return v_int }
	f := m["a"]
	x := f(true)
	fmt.Printf("u606 int mapel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u607() {
	m := map[string]func(bool) int{}
	m["a"] = func(b bool) int { if b { return 'a' }; return v_int }
	f := m["a"]
	x := f(true)
	fmt.Printf("u607 int mapel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u608() {
	m := map[string]func(bool) int{}
	m["a"] = func(b bool) int { if b { return 1 << 3 }; return v_int }
	f := m["a"]
	x := f(true)
	fmt.Printf("u608 int mapel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u609() {
	m := map[string]func(bool) int{}
	m["a"] = func(b bool) int { if b { return 3 / 2 }; return v_int }
	f := m["a"]
	x := f(true)
	fmt.Printf("u609 int mapel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u610() {
	m := map[string]func(bool) int{}
	m["a"] = func(b bool) int { if b { return 3 / 2 }; return 7 % 4 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u610 int mapel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u611() {
	fs := make([]func(bool) int, 1)
	fs[0] = func(b bool) int { return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u611 int sliceel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u612() {
	fs := make([]func(bool) int, 1)
	fs[0] = func(b bool) int { if b { return 7 }; return v_int }
	f := fs[0]
	x := f(true)
	fmt.Printf("u612 int sliceel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u613() {
	fs := make([]func(bool) int, 1)
	fs[0] = func(b bool) int { if b { return v_int }; return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u613 int sliceel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u614() {
	fs := make([]func(bool) int, 1)
	fs[0] = func(b bool) int { if b { return 1 + 2 }; return v_int }
	f := fs[0]
	x := f(true)
	fmt.Printf("u614 int sliceel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u615() {
	fs := make([]func(bool) int, 1)
	fs[0] = func(b bool) int { if b { return 'a' }; return v_int }
	f := fs[0]
	x := f(true)
	fmt.Printf("u615 int sliceel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u616() {
	fs := make([]func(bool) int, 1)
	fs[0] = func(b bool) int { if b { return 1 << 3 }; return v_int }
	f := fs[0]
	x := f(true)
	fmt.Printf("u616 int sliceel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u617() {
	fs := make([]func(bool) int, 1)
	fs[0] = func(b bool) int { if b { return 3 / 2 }; return v_int }
	f := fs[0]
	x := f(true)
	fmt.Printf("u617 int sliceel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u618() {
	fs := make([]func(bool) int, 1)
	fs[0] = func(b bool) int { if b { return 3 / 2 }; return 7 % 4 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u618 int sliceel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u619() {
	f, g := func(b bool) int { return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u619 int pair/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u620() {
	f, g := func(b bool) int { if b { return 7 }; return v_int }, 5
	_ = g
	x := f(true)
	fmt.Printf("u620 int pair/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u621() {
	f, g := func(b bool) int { if b { return v_int }; return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u621 int pair/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u622() {
	f, g := func(b bool) int { if b { return 1 + 2 }; return v_int }, 5
	_ = g
	x := f(true)
	fmt.Printf("u622 int pair/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u623() {
	f, g := func(b bool) int { if b { return 'a' }; return v_int }, 5
	_ = g
	x := f(true)
	fmt.Printf("u623 int pair/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u624() {
	f, g := func(b bool) int { if b { return 1 << 3 }; return v_int }, 5
	_ = g
	x := f(true)
	fmt.Printf("u624 int pair/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u625() {
	f, g := func(b bool) int { if b { return 3 / 2 }; return v_int }, 5
	_ = g
	x := f(true)
	fmt.Printf("u625 int pair/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u626() {
	f, g := func(b bool) int { if b { return 3 / 2 }; return 7 % 4 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u626 int pair/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u627() {
	f := func(b bool) int { return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u627 int anyv/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u628() {
	f := func(b bool) int { if b { return 7 }; return v_int }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u628 int anyv/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u629() {
	f := func(b bool) int { if b { return v_int }; return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u629 int anyv/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u630() {
	f := func(b bool) int { if b { return 1 + 2 }; return v_int }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u630 int anyv/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u631() {
	f := func(b bool) int { if b { return 'a' }; return v_int }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u631 int anyv/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u632() {
	f := func(b bool) int { if b { return 1 << 3 }; return v_int }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u632 int anyv/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u633() {
	f := func(b bool) int { if b { return 3 / 2 }; return v_int }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u633 int anyv/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u634() {
	f := func(b bool) int { if b { return 3 / 2 }; return 7 % 4 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u634 int anyv/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u635() {
	var f = func(b bool) int64 { return 7 }
	x := f(true)
	fmt.Printf("u635 int64 var/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u636() {
	var f = func(b bool) int64 { if b { return 7 }; return v_int64 }
	x := f(true)
	fmt.Printf("u636 int64 var/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u637() {
	var f = func(b bool) int64 { if b { return v_int64 }; return 7 }
	x := f(true)
	fmt.Printf("u637 int64 var/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u638() {
	var f = func(b bool) int64 { if b { return 1 + 2 }; return v_int64 }
	x := f(true)
	fmt.Printf("u638 int64 var/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u639() {
	var f = func(b bool) int64 { if b { return 'a' }; return v_int64 }
	x := f(true)
	fmt.Printf("u639 int64 var/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u640() {
	var f = func(b bool) int64 { if b { return 1 << 3 }; return v_int64 }
	x := f(true)
	fmt.Printf("u640 int64 var/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u641() {
	var f = func(b bool) int64 { if b { return 3 / 2 }; return v_int64 }
	x := f(true)
	fmt.Printf("u641 int64 var/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u642() {
	var f = func(b bool) int64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u642 int64 var/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u643() {
	var f func(bool) int64 = func(b bool) int64 { return 7 }
	x := f(true)
	fmt.Printf("u643 int64 vartyped/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u644() {
	var f func(bool) int64 = func(b bool) int64 { if b { return 7 }; return v_int64 }
	x := f(true)
	fmt.Printf("u644 int64 vartyped/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u645() {
	var f func(bool) int64 = func(b bool) int64 { if b { return v_int64 }; return 7 }
	x := f(true)
	fmt.Printf("u645 int64 vartyped/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u646() {
	var f func(bool) int64 = func(b bool) int64 { if b { return 1 + 2 }; return v_int64 }
	x := f(true)
	fmt.Printf("u646 int64 vartyped/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u647() {
	var f func(bool) int64 = func(b bool) int64 { if b { return 'a' }; return v_int64 }
	x := f(true)
	fmt.Printf("u647 int64 vartyped/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u648() {
	var f func(bool) int64 = func(b bool) int64 { if b { return 1 << 3 }; return v_int64 }
	x := f(true)
	fmt.Printf("u648 int64 vartyped/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u649() {
	var f func(bool) int64 = func(b bool) int64 { if b { return 3 / 2 }; return v_int64 }
	x := f(true)
	fmt.Printf("u649 int64 vartyped/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u650() {
	var f func(bool) int64 = func(b bool) int64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u650 int64 vartyped/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u651() {
	f := func(b bool) int64 { return v_int64 }
	f = func(b bool) int64 { return 7 }
	x := f(true)
	fmt.Printf("u651 int64 reassign/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u652() {
	f := func(b bool) int64 { return v_int64 }
	f = func(b bool) int64 { if b { return 7 }; return v_int64 }
	x := f(true)
	fmt.Printf("u652 int64 reassign/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u653() {
	f := func(b bool) int64 { return v_int64 }
	f = func(b bool) int64 { if b { return v_int64 }; return 7 }
	x := f(true)
	fmt.Printf("u653 int64 reassign/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u654() {
	f := func(b bool) int64 { return v_int64 }
	f = func(b bool) int64 { if b { return 1 + 2 }; return v_int64 }
	x := f(true)
	fmt.Printf("u654 int64 reassign/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u655() {
	f := func(b bool) int64 { return v_int64 }
	f = func(b bool) int64 { if b { return 'a' }; return v_int64 }
	x := f(true)
	fmt.Printf("u655 int64 reassign/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u656() {
	f := func(b bool) int64 { return v_int64 }
	f = func(b bool) int64 { if b { return 1 << 3 }; return v_int64 }
	x := f(true)
	fmt.Printf("u656 int64 reassign/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u657() {
	f := func(b bool) int64 { return v_int64 }
	f = func(b bool) int64 { if b { return 3 / 2 }; return v_int64 }
	x := f(true)
	fmt.Printf("u657 int64 reassign/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u658() {
	f := func(b bool) int64 { return v_int64 }
	f = func(b bool) int64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u658 int64 reassign/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u659() {
	var s struct{ f func(bool) int64 }
	s.f = func(b bool) int64 { return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u659 int64 field/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u660() {
	var s struct{ f func(bool) int64 }
	s.f = func(b bool) int64 { if b { return 7 }; return v_int64 }
	f := s.f
	x := f(true)
	fmt.Printf("u660 int64 field/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u661() {
	var s struct{ f func(bool) int64 }
	s.f = func(b bool) int64 { if b { return v_int64 }; return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u661 int64 field/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u662() {
	var s struct{ f func(bool) int64 }
	s.f = func(b bool) int64 { if b { return 1 + 2 }; return v_int64 }
	f := s.f
	x := f(true)
	fmt.Printf("u662 int64 field/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u663() {
	var s struct{ f func(bool) int64 }
	s.f = func(b bool) int64 { if b { return 'a' }; return v_int64 }
	f := s.f
	x := f(true)
	fmt.Printf("u663 int64 field/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u664() {
	var s struct{ f func(bool) int64 }
	s.f = func(b bool) int64 { if b { return 1 << 3 }; return v_int64 }
	f := s.f
	x := f(true)
	fmt.Printf("u664 int64 field/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u665() {
	var s struct{ f func(bool) int64 }
	s.f = func(b bool) int64 { if b { return 3 / 2 }; return v_int64 }
	f := s.f
	x := f(true)
	fmt.Printf("u665 int64 field/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u666() {
	var s struct{ f func(bool) int64 }
	s.f = func(b bool) int64 { if b { return 3 / 2 }; return 7 % 4 }
	f := s.f
	x := f(true)
	fmt.Printf("u666 int64 field/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u667() {
	m := map[string]func(bool) int64{}
	m["a"] = func(b bool) int64 { return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u667 int64 mapel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u668() {
	m := map[string]func(bool) int64{}
	m["a"] = func(b bool) int64 { if b { return 7 }; return v_int64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u668 int64 mapel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u669() {
	m := map[string]func(bool) int64{}
	m["a"] = func(b bool) int64 { if b { return v_int64 }; return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u669 int64 mapel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u670() {
	m := map[string]func(bool) int64{}
	m["a"] = func(b bool) int64 { if b { return 1 + 2 }; return v_int64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u670 int64 mapel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u671() {
	m := map[string]func(bool) int64{}
	m["a"] = func(b bool) int64 { if b { return 'a' }; return v_int64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u671 int64 mapel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u672() {
	m := map[string]func(bool) int64{}
	m["a"] = func(b bool) int64 { if b { return 1 << 3 }; return v_int64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u672 int64 mapel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u673() {
	m := map[string]func(bool) int64{}
	m["a"] = func(b bool) int64 { if b { return 3 / 2 }; return v_int64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u673 int64 mapel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u674() {
	m := map[string]func(bool) int64{}
	m["a"] = func(b bool) int64 { if b { return 3 / 2 }; return 7 % 4 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u674 int64 mapel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u675() {
	fs := make([]func(bool) int64, 1)
	fs[0] = func(b bool) int64 { return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u675 int64 sliceel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u676() {
	fs := make([]func(bool) int64, 1)
	fs[0] = func(b bool) int64 { if b { return 7 }; return v_int64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u676 int64 sliceel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u677() {
	fs := make([]func(bool) int64, 1)
	fs[0] = func(b bool) int64 { if b { return v_int64 }; return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u677 int64 sliceel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u678() {
	fs := make([]func(bool) int64, 1)
	fs[0] = func(b bool) int64 { if b { return 1 + 2 }; return v_int64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u678 int64 sliceel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u679() {
	fs := make([]func(bool) int64, 1)
	fs[0] = func(b bool) int64 { if b { return 'a' }; return v_int64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u679 int64 sliceel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u680() {
	fs := make([]func(bool) int64, 1)
	fs[0] = func(b bool) int64 { if b { return 1 << 3 }; return v_int64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u680 int64 sliceel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u681() {
	fs := make([]func(bool) int64, 1)
	fs[0] = func(b bool) int64 { if b { return 3 / 2 }; return v_int64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u681 int64 sliceel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u682() {
	fs := make([]func(bool) int64, 1)
	fs[0] = func(b bool) int64 { if b { return 3 / 2 }; return 7 % 4 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u682 int64 sliceel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u683() {
	f, g := func(b bool) int64 { return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u683 int64 pair/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u684() {
	f, g := func(b bool) int64 { if b { return 7 }; return v_int64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u684 int64 pair/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u685() {
	f, g := func(b bool) int64 { if b { return v_int64 }; return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u685 int64 pair/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u686() {
	f, g := func(b bool) int64 { if b { return 1 + 2 }; return v_int64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u686 int64 pair/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u687() {
	f, g := func(b bool) int64 { if b { return 'a' }; return v_int64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u687 int64 pair/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u688() {
	f, g := func(b bool) int64 { if b { return 1 << 3 }; return v_int64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u688 int64 pair/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u689() {
	f, g := func(b bool) int64 { if b { return 3 / 2 }; return v_int64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u689 int64 pair/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u690() {
	f, g := func(b bool) int64 { if b { return 3 / 2 }; return 7 % 4 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u690 int64 pair/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u691() {
	f := func(b bool) int64 { return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u691 int64 anyv/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u692() {
	f := func(b bool) int64 { if b { return 7 }; return v_int64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u692 int64 anyv/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u693() {
	f := func(b bool) int64 { if b { return v_int64 }; return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u693 int64 anyv/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u694() {
	f := func(b bool) int64 { if b { return 1 + 2 }; return v_int64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u694 int64 anyv/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u695() {
	f := func(b bool) int64 { if b { return 'a' }; return v_int64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u695 int64 anyv/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u696() {
	f := func(b bool) int64 { if b { return 1 << 3 }; return v_int64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u696 int64 anyv/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u697() {
	f := func(b bool) int64 { if b { return 3 / 2 }; return v_int64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u697 int64 anyv/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u698() {
	f := func(b bool) int64 { if b { return 3 / 2 }; return 7 % 4 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u698 int64 anyv/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u699() {
	var f = func(b bool) uint8 { return 7 }
	x := f(true)
	fmt.Printf("u699 uint8 var/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u700() {
	var f = func(b bool) uint8 { if b { return 7 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u700 uint8 var/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u701() {
	var f = func(b bool) uint8 { if b { return v_uint8 }; return 7 }
	x := f(true)
	fmt.Printf("u701 uint8 var/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u702() {
	var f = func(b bool) uint8 { if b { return 1 + 2 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u702 uint8 var/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u703() {
	var f = func(b bool) uint8 { if b { return 'a' }; return v_uint8 }
	x := f(true)
	fmt.Printf("u703 uint8 var/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u704() {
	var f = func(b bool) uint8 { if b { return 1 << 3 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u704 uint8 var/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u705() {
	var f = func(b bool) uint8 { if b { return 3 / 2 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u705 uint8 var/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u706() {
	var f = func(b bool) uint8 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u706 uint8 var/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u707() {
	var f func(bool) uint8 = func(b bool) uint8 { return 7 }
	x := f(true)
	fmt.Printf("u707 uint8 vartyped/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u708() {
	var f func(bool) uint8 = func(b bool) uint8 { if b { return 7 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u708 uint8 vartyped/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u709() {
	var f func(bool) uint8 = func(b bool) uint8 { if b { return v_uint8 }; return 7 }
	x := f(true)
	fmt.Printf("u709 uint8 vartyped/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u710() {
	var f func(bool) uint8 = func(b bool) uint8 { if b { return 1 + 2 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u710 uint8 vartyped/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u711() {
	var f func(bool) uint8 = func(b bool) uint8 { if b { return 'a' }; return v_uint8 }
	x := f(true)
	fmt.Printf("u711 uint8 vartyped/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u712() {
	var f func(bool) uint8 = func(b bool) uint8 { if b { return 1 << 3 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u712 uint8 vartyped/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u713() {
	var f func(bool) uint8 = func(b bool) uint8 { if b { return 3 / 2 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u713 uint8 vartyped/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u714() {
	var f func(bool) uint8 = func(b bool) uint8 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u714 uint8 vartyped/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u715() {
	f := func(b bool) uint8 { return v_uint8 }
	f = func(b bool) uint8 { return 7 }
	x := f(true)
	fmt.Printf("u715 uint8 reassign/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u716() {
	f := func(b bool) uint8 { return v_uint8 }
	f = func(b bool) uint8 { if b { return 7 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u716 uint8 reassign/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u717() {
	f := func(b bool) uint8 { return v_uint8 }
	f = func(b bool) uint8 { if b { return v_uint8 }; return 7 }
	x := f(true)
	fmt.Printf("u717 uint8 reassign/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u718() {
	f := func(b bool) uint8 { return v_uint8 }
	f = func(b bool) uint8 { if b { return 1 + 2 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u718 uint8 reassign/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u719() {
	f := func(b bool) uint8 { return v_uint8 }
	f = func(b bool) uint8 { if b { return 'a' }; return v_uint8 }
	x := f(true)
	fmt.Printf("u719 uint8 reassign/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u720() {
	f := func(b bool) uint8 { return v_uint8 }
	f = func(b bool) uint8 { if b { return 1 << 3 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u720 uint8 reassign/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u721() {
	f := func(b bool) uint8 { return v_uint8 }
	f = func(b bool) uint8 { if b { return 3 / 2 }; return v_uint8 }
	x := f(true)
	fmt.Printf("u721 uint8 reassign/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u722() {
	f := func(b bool) uint8 { return v_uint8 }
	f = func(b bool) uint8 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u722 uint8 reassign/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u723() {
	var s struct{ f func(bool) uint8 }
	s.f = func(b bool) uint8 { return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u723 uint8 field/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u724() {
	var s struct{ f func(bool) uint8 }
	s.f = func(b bool) uint8 { if b { return 7 }; return v_uint8 }
	f := s.f
	x := f(true)
	fmt.Printf("u724 uint8 field/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u725() {
	var s struct{ f func(bool) uint8 }
	s.f = func(b bool) uint8 { if b { return v_uint8 }; return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u725 uint8 field/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u726() {
	var s struct{ f func(bool) uint8 }
	s.f = func(b bool) uint8 { if b { return 1 + 2 }; return v_uint8 }
	f := s.f
	x := f(true)
	fmt.Printf("u726 uint8 field/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u727() {
	var s struct{ f func(bool) uint8 }
	s.f = func(b bool) uint8 { if b { return 'a' }; return v_uint8 }
	f := s.f
	x := f(true)
	fmt.Printf("u727 uint8 field/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u728() {
	var s struct{ f func(bool) uint8 }
	s.f = func(b bool) uint8 { if b { return 1 << 3 }; return v_uint8 }
	f := s.f
	x := f(true)
	fmt.Printf("u728 uint8 field/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u729() {
	var s struct{ f func(bool) uint8 }
	s.f = func(b bool) uint8 { if b { return 3 / 2 }; return v_uint8 }
	f := s.f
	x := f(true)
	fmt.Printf("u729 uint8 field/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u730() {
	var s struct{ f func(bool) uint8 }
	s.f = func(b bool) uint8 { if b { return 3 / 2 }; return 7 % 4 }
	f := s.f
	x := f(true)
	fmt.Printf("u730 uint8 field/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u731() {
	m := map[string]func(bool) uint8{}
	m["a"] = func(b bool) uint8 { return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u731 uint8 mapel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u732() {
	m := map[string]func(bool) uint8{}
	m["a"] = func(b bool) uint8 { if b { return 7 }; return v_uint8 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u732 uint8 mapel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u733() {
	m := map[string]func(bool) uint8{}
	m["a"] = func(b bool) uint8 { if b { return v_uint8 }; return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u733 uint8 mapel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u734() {
	m := map[string]func(bool) uint8{}
	m["a"] = func(b bool) uint8 { if b { return 1 + 2 }; return v_uint8 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u734 uint8 mapel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u735() {
	m := map[string]func(bool) uint8{}
	m["a"] = func(b bool) uint8 { if b { return 'a' }; return v_uint8 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u735 uint8 mapel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u736() {
	m := map[string]func(bool) uint8{}
	m["a"] = func(b bool) uint8 { if b { return 1 << 3 }; return v_uint8 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u736 uint8 mapel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u737() {
	m := map[string]func(bool) uint8{}
	m["a"] = func(b bool) uint8 { if b { return 3 / 2 }; return v_uint8 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u737 uint8 mapel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u738() {
	m := map[string]func(bool) uint8{}
	m["a"] = func(b bool) uint8 { if b { return 3 / 2 }; return 7 % 4 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u738 uint8 mapel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u739() {
	fs := make([]func(bool) uint8, 1)
	fs[0] = func(b bool) uint8 { return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u739 uint8 sliceel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u740() {
	fs := make([]func(bool) uint8, 1)
	fs[0] = func(b bool) uint8 { if b { return 7 }; return v_uint8 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u740 uint8 sliceel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u741() {
	fs := make([]func(bool) uint8, 1)
	fs[0] = func(b bool) uint8 { if b { return v_uint8 }; return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u741 uint8 sliceel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u742() {
	fs := make([]func(bool) uint8, 1)
	fs[0] = func(b bool) uint8 { if b { return 1 + 2 }; return v_uint8 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u742 uint8 sliceel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u743() {
	fs := make([]func(bool) uint8, 1)
	fs[0] = func(b bool) uint8 { if b { return 'a' }; return v_uint8 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u743 uint8 sliceel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u744() {
	fs := make([]func(bool) uint8, 1)
	fs[0] = func(b bool) uint8 { if b { return 1 << 3 }; return v_uint8 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u744 uint8 sliceel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u745() {
	fs := make([]func(bool) uint8, 1)
	fs[0] = func(b bool) uint8 { if b { return 3 / 2 }; return v_uint8 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u745 uint8 sliceel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u746() {
	fs := make([]func(bool) uint8, 1)
	fs[0] = func(b bool) uint8 { if b { return 3 / 2 }; return 7 % 4 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u746 uint8 sliceel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u747() {
	f, g := func(b bool) uint8 { return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u747 uint8 pair/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u748() {
	f, g := func(b bool) uint8 { if b { return 7 }; return v_uint8 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u748 uint8 pair/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u749() {
	f, g := func(b bool) uint8 { if b { return v_uint8 }; return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u749 uint8 pair/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u750() {
	f, g := func(b bool) uint8 { if b { return 1 + 2 }; return v_uint8 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u750 uint8 pair/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u751() {
	f, g := func(b bool) uint8 { if b { return 'a' }; return v_uint8 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u751 uint8 pair/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u752() {
	f, g := func(b bool) uint8 { if b { return 1 << 3 }; return v_uint8 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u752 uint8 pair/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u753() {
	f, g := func(b bool) uint8 { if b { return 3 / 2 }; return v_uint8 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u753 uint8 pair/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u754() {
	f, g := func(b bool) uint8 { if b { return 3 / 2 }; return 7 % 4 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u754 uint8 pair/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u755() {
	f := func(b bool) uint8 { return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u755 uint8 anyv/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u756() {
	f := func(b bool) uint8 { if b { return 7 }; return v_uint8 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u756 uint8 anyv/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u757() {
	f := func(b bool) uint8 { if b { return v_uint8 }; return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u757 uint8 anyv/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u758() {
	f := func(b bool) uint8 { if b { return 1 + 2 }; return v_uint8 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u758 uint8 anyv/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u759() {
	f := func(b bool) uint8 { if b { return 'a' }; return v_uint8 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u759 uint8 anyv/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u760() {
	f := func(b bool) uint8 { if b { return 1 << 3 }; return v_uint8 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u760 uint8 anyv/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u761() {
	f := func(b bool) uint8 { if b { return 3 / 2 }; return v_uint8 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u761 uint8 anyv/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u762() {
	f := func(b bool) uint8 { if b { return 3 / 2 }; return 7 % 4 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u762 uint8 anyv/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u763() {
	var f = func(b bool) uint16 { return 7 }
	x := f(true)
	fmt.Printf("u763 uint16 var/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u764() {
	var f = func(b bool) uint16 { if b { return 7 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u764 uint16 var/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u765() {
	var f = func(b bool) uint16 { if b { return v_uint16 }; return 7 }
	x := f(true)
	fmt.Printf("u765 uint16 var/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u766() {
	var f = func(b bool) uint16 { if b { return 1 + 2 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u766 uint16 var/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u767() {
	var f = func(b bool) uint16 { if b { return 'a' }; return v_uint16 }
	x := f(true)
	fmt.Printf("u767 uint16 var/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u768() {
	var f = func(b bool) uint16 { if b { return 1 << 3 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u768 uint16 var/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u769() {
	var f = func(b bool) uint16 { if b { return 3 / 2 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u769 uint16 var/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u770() {
	var f = func(b bool) uint16 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u770 uint16 var/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u771() {
	var f func(bool) uint16 = func(b bool) uint16 { return 7 }
	x := f(true)
	fmt.Printf("u771 uint16 vartyped/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u772() {
	var f func(bool) uint16 = func(b bool) uint16 { if b { return 7 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u772 uint16 vartyped/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u773() {
	var f func(bool) uint16 = func(b bool) uint16 { if b { return v_uint16 }; return 7 }
	x := f(true)
	fmt.Printf("u773 uint16 vartyped/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u774() {
	var f func(bool) uint16 = func(b bool) uint16 { if b { return 1 + 2 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u774 uint16 vartyped/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u775() {
	var f func(bool) uint16 = func(b bool) uint16 { if b { return 'a' }; return v_uint16 }
	x := f(true)
	fmt.Printf("u775 uint16 vartyped/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u776() {
	var f func(bool) uint16 = func(b bool) uint16 { if b { return 1 << 3 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u776 uint16 vartyped/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u777() {
	var f func(bool) uint16 = func(b bool) uint16 { if b { return 3 / 2 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u777 uint16 vartyped/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u778() {
	var f func(bool) uint16 = func(b bool) uint16 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u778 uint16 vartyped/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u779() {
	f := func(b bool) uint16 { return v_uint16 }
	f = func(b bool) uint16 { return 7 }
	x := f(true)
	fmt.Printf("u779 uint16 reassign/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u780() {
	f := func(b bool) uint16 { return v_uint16 }
	f = func(b bool) uint16 { if b { return 7 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u780 uint16 reassign/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u781() {
	f := func(b bool) uint16 { return v_uint16 }
	f = func(b bool) uint16 { if b { return v_uint16 }; return 7 }
	x := f(true)
	fmt.Printf("u781 uint16 reassign/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u782() {
	f := func(b bool) uint16 { return v_uint16 }
	f = func(b bool) uint16 { if b { return 1 + 2 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u782 uint16 reassign/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u783() {
	f := func(b bool) uint16 { return v_uint16 }
	f = func(b bool) uint16 { if b { return 'a' }; return v_uint16 }
	x := f(true)
	fmt.Printf("u783 uint16 reassign/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u784() {
	f := func(b bool) uint16 { return v_uint16 }
	f = func(b bool) uint16 { if b { return 1 << 3 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u784 uint16 reassign/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u785() {
	f := func(b bool) uint16 { return v_uint16 }
	f = func(b bool) uint16 { if b { return 3 / 2 }; return v_uint16 }
	x := f(true)
	fmt.Printf("u785 uint16 reassign/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u786() {
	f := func(b bool) uint16 { return v_uint16 }
	f = func(b bool) uint16 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u786 uint16 reassign/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u787() {
	var s struct{ f func(bool) uint16 }
	s.f = func(b bool) uint16 { return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u787 uint16 field/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u788() {
	var s struct{ f func(bool) uint16 }
	s.f = func(b bool) uint16 { if b { return 7 }; return v_uint16 }
	f := s.f
	x := f(true)
	fmt.Printf("u788 uint16 field/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u789() {
	var s struct{ f func(bool) uint16 }
	s.f = func(b bool) uint16 { if b { return v_uint16 }; return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u789 uint16 field/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u790() {
	var s struct{ f func(bool) uint16 }
	s.f = func(b bool) uint16 { if b { return 1 + 2 }; return v_uint16 }
	f := s.f
	x := f(true)
	fmt.Printf("u790 uint16 field/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u791() {
	var s struct{ f func(bool) uint16 }
	s.f = func(b bool) uint16 { if b { return 'a' }; return v_uint16 }
	f := s.f
	x := f(true)
	fmt.Printf("u791 uint16 field/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u792() {
	var s struct{ f func(bool) uint16 }
	s.f = func(b bool) uint16 { if b { return 1 << 3 }; return v_uint16 }
	f := s.f
	x := f(true)
	fmt.Printf("u792 uint16 field/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u793() {
	var s struct{ f func(bool) uint16 }
	s.f = func(b bool) uint16 { if b { return 3 / 2 }; return v_uint16 }
	f := s.f
	x := f(true)
	fmt.Printf("u793 uint16 field/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u794() {
	var s struct{ f func(bool) uint16 }
	s.f = func(b bool) uint16 { if b { return 3 / 2 }; return 7 % 4 }
	f := s.f
	x := f(true)
	fmt.Printf("u794 uint16 field/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u795() {
	m := map[string]func(bool) uint16{}
	m["a"] = func(b bool) uint16 { return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u795 uint16 mapel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u796() {
	m := map[string]func(bool) uint16{}
	m["a"] = func(b bool) uint16 { if b { return 7 }; return v_uint16 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u796 uint16 mapel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u797() {
	m := map[string]func(bool) uint16{}
	m["a"] = func(b bool) uint16 { if b { return v_uint16 }; return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u797 uint16 mapel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u798() {
	m := map[string]func(bool) uint16{}
	m["a"] = func(b bool) uint16 { if b { return 1 + 2 }; return v_uint16 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u798 uint16 mapel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u799() {
	m := map[string]func(bool) uint16{}
	m["a"] = func(b bool) uint16 { if b { return 'a' }; return v_uint16 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u799 uint16 mapel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u800() {
	m := map[string]func(bool) uint16{}
	m["a"] = func(b bool) uint16 { if b { return 1 << 3 }; return v_uint16 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u800 uint16 mapel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u801() {
	m := map[string]func(bool) uint16{}
	m["a"] = func(b bool) uint16 { if b { return 3 / 2 }; return v_uint16 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u801 uint16 mapel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u802() {
	m := map[string]func(bool) uint16{}
	m["a"] = func(b bool) uint16 { if b { return 3 / 2 }; return 7 % 4 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u802 uint16 mapel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u803() {
	fs := make([]func(bool) uint16, 1)
	fs[0] = func(b bool) uint16 { return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u803 uint16 sliceel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u804() {
	fs := make([]func(bool) uint16, 1)
	fs[0] = func(b bool) uint16 { if b { return 7 }; return v_uint16 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u804 uint16 sliceel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u805() {
	fs := make([]func(bool) uint16, 1)
	fs[0] = func(b bool) uint16 { if b { return v_uint16 }; return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u805 uint16 sliceel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u806() {
	fs := make([]func(bool) uint16, 1)
	fs[0] = func(b bool) uint16 { if b { return 1 + 2 }; return v_uint16 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u806 uint16 sliceel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u807() {
	fs := make([]func(bool) uint16, 1)
	fs[0] = func(b bool) uint16 { if b { return 'a' }; return v_uint16 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u807 uint16 sliceel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u808() {
	fs := make([]func(bool) uint16, 1)
	fs[0] = func(b bool) uint16 { if b { return 1 << 3 }; return v_uint16 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u808 uint16 sliceel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u809() {
	fs := make([]func(bool) uint16, 1)
	fs[0] = func(b bool) uint16 { if b { return 3 / 2 }; return v_uint16 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u809 uint16 sliceel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u810() {
	fs := make([]func(bool) uint16, 1)
	fs[0] = func(b bool) uint16 { if b { return 3 / 2 }; return 7 % 4 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u810 uint16 sliceel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u811() {
	f, g := func(b bool) uint16 { return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u811 uint16 pair/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u812() {
	f, g := func(b bool) uint16 { if b { return 7 }; return v_uint16 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u812 uint16 pair/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u813() {
	f, g := func(b bool) uint16 { if b { return v_uint16 }; return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u813 uint16 pair/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u814() {
	f, g := func(b bool) uint16 { if b { return 1 + 2 }; return v_uint16 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u814 uint16 pair/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u815() {
	f, g := func(b bool) uint16 { if b { return 'a' }; return v_uint16 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u815 uint16 pair/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u816() {
	f, g := func(b bool) uint16 { if b { return 1 << 3 }; return v_uint16 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u816 uint16 pair/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u817() {
	f, g := func(b bool) uint16 { if b { return 3 / 2 }; return v_uint16 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u817 uint16 pair/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u818() {
	f, g := func(b bool) uint16 { if b { return 3 / 2 }; return 7 % 4 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u818 uint16 pair/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u819() {
	f := func(b bool) uint16 { return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u819 uint16 anyv/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u820() {
	f := func(b bool) uint16 { if b { return 7 }; return v_uint16 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u820 uint16 anyv/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u821() {
	f := func(b bool) uint16 { if b { return v_uint16 }; return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u821 uint16 anyv/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u822() {
	f := func(b bool) uint16 { if b { return 1 + 2 }; return v_uint16 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u822 uint16 anyv/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u823() {
	f := func(b bool) uint16 { if b { return 'a' }; return v_uint16 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u823 uint16 anyv/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u824() {
	f := func(b bool) uint16 { if b { return 1 << 3 }; return v_uint16 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u824 uint16 anyv/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u825() {
	f := func(b bool) uint16 { if b { return 3 / 2 }; return v_uint16 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u825 uint16 anyv/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u826() {
	f := func(b bool) uint16 { if b { return 3 / 2 }; return 7 % 4 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u826 uint16 anyv/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u827() {
	var f = func(b bool) float64 { return 7 }
	x := f(true)
	fmt.Printf("u827 float64 var/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u828() {
	var f = func(b bool) float64 { if b { return 7 }; return v_float64 }
	x := f(true)
	fmt.Printf("u828 float64 var/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u829() {
	var f = func(b bool) float64 { if b { return v_float64 }; return 7 }
	x := f(true)
	fmt.Printf("u829 float64 var/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u830() {
	var f = func(b bool) float64 { if b { return 1 + 2 }; return v_float64 }
	x := f(true)
	fmt.Printf("u830 float64 var/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u831() {
	var f = func(b bool) float64 { if b { return 'a' }; return v_float64 }
	x := f(true)
	fmt.Printf("u831 float64 var/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u832() {
	var f = func(b bool) float64 { if b { return 1 << 3 }; return v_float64 }
	x := f(true)
	fmt.Printf("u832 float64 var/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u833() {
	var f = func(b bool) float64 { if b { return 3 / 2 }; return v_float64 }
	x := f(true)
	fmt.Printf("u833 float64 var/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u834() {
	var f = func(b bool) float64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u834 float64 var/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u835() {
	var f func(bool) float64 = func(b bool) float64 { return 7 }
	x := f(true)
	fmt.Printf("u835 float64 vartyped/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u836() {
	var f func(bool) float64 = func(b bool) float64 { if b { return 7 }; return v_float64 }
	x := f(true)
	fmt.Printf("u836 float64 vartyped/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u837() {
	var f func(bool) float64 = func(b bool) float64 { if b { return v_float64 }; return 7 }
	x := f(true)
	fmt.Printf("u837 float64 vartyped/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u838() {
	var f func(bool) float64 = func(b bool) float64 { if b { return 1 + 2 }; return v_float64 }
	x := f(true)
	fmt.Printf("u838 float64 vartyped/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u839() {
	var f func(bool) float64 = func(b bool) float64 { if b { return 'a' }; return v_float64 }
	x := f(true)
	fmt.Printf("u839 float64 vartyped/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u840() {
	var f func(bool) float64 = func(b bool) float64 { if b { return 1 << 3 }; return v_float64 }
	x := f(true)
	fmt.Printf("u840 float64 vartyped/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u841() {
	var f func(bool) float64 = func(b bool) float64 { if b { return 3 / 2 }; return v_float64 }
	x := f(true)
	fmt.Printf("u841 float64 vartyped/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u842() {
	var f func(bool) float64 = func(b bool) float64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u842 float64 vartyped/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u843() {
	f := func(b bool) float64 { return v_float64 }
	f = func(b bool) float64 { return 7 }
	x := f(true)
	fmt.Printf("u843 float64 reassign/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u844() {
	f := func(b bool) float64 { return v_float64 }
	f = func(b bool) float64 { if b { return 7 }; return v_float64 }
	x := f(true)
	fmt.Printf("u844 float64 reassign/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u845() {
	f := func(b bool) float64 { return v_float64 }
	f = func(b bool) float64 { if b { return v_float64 }; return 7 }
	x := f(true)
	fmt.Printf("u845 float64 reassign/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u846() {
	f := func(b bool) float64 { return v_float64 }
	f = func(b bool) float64 { if b { return 1 + 2 }; return v_float64 }
	x := f(true)
	fmt.Printf("u846 float64 reassign/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u847() {
	f := func(b bool) float64 { return v_float64 }
	f = func(b bool) float64 { if b { return 'a' }; return v_float64 }
	x := f(true)
	fmt.Printf("u847 float64 reassign/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u848() {
	f := func(b bool) float64 { return v_float64 }
	f = func(b bool) float64 { if b { return 1 << 3 }; return v_float64 }
	x := f(true)
	fmt.Printf("u848 float64 reassign/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u849() {
	f := func(b bool) float64 { return v_float64 }
	f = func(b bool) float64 { if b { return 3 / 2 }; return v_float64 }
	x := f(true)
	fmt.Printf("u849 float64 reassign/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u850() {
	f := func(b bool) float64 { return v_float64 }
	f = func(b bool) float64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u850 float64 reassign/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u851() {
	var s struct{ f func(bool) float64 }
	s.f = func(b bool) float64 { return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u851 float64 field/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u852() {
	var s struct{ f func(bool) float64 }
	s.f = func(b bool) float64 { if b { return 7 }; return v_float64 }
	f := s.f
	x := f(true)
	fmt.Printf("u852 float64 field/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u853() {
	var s struct{ f func(bool) float64 }
	s.f = func(b bool) float64 { if b { return v_float64 }; return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u853 float64 field/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u854() {
	var s struct{ f func(bool) float64 }
	s.f = func(b bool) float64 { if b { return 1 + 2 }; return v_float64 }
	f := s.f
	x := f(true)
	fmt.Printf("u854 float64 field/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u855() {
	var s struct{ f func(bool) float64 }
	s.f = func(b bool) float64 { if b { return 'a' }; return v_float64 }
	f := s.f
	x := f(true)
	fmt.Printf("u855 float64 field/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u856() {
	var s struct{ f func(bool) float64 }
	s.f = func(b bool) float64 { if b { return 1 << 3 }; return v_float64 }
	f := s.f
	x := f(true)
	fmt.Printf("u856 float64 field/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u857() {
	var s struct{ f func(bool) float64 }
	s.f = func(b bool) float64 { if b { return 3 / 2 }; return v_float64 }
	f := s.f
	x := f(true)
	fmt.Printf("u857 float64 field/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u858() {
	var s struct{ f func(bool) float64 }
	s.f = func(b bool) float64 { if b { return 3 / 2 }; return 7 % 4 }
	f := s.f
	x := f(true)
	fmt.Printf("u858 float64 field/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u859() {
	m := map[string]func(bool) float64{}
	m["a"] = func(b bool) float64 { return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u859 float64 mapel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u860() {
	m := map[string]func(bool) float64{}
	m["a"] = func(b bool) float64 { if b { return 7 }; return v_float64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u860 float64 mapel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u861() {
	m := map[string]func(bool) float64{}
	m["a"] = func(b bool) float64 { if b { return v_float64 }; return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u861 float64 mapel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u862() {
	m := map[string]func(bool) float64{}
	m["a"] = func(b bool) float64 { if b { return 1 + 2 }; return v_float64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u862 float64 mapel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u863() {
	m := map[string]func(bool) float64{}
	m["a"] = func(b bool) float64 { if b { return 'a' }; return v_float64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u863 float64 mapel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u864() {
	m := map[string]func(bool) float64{}
	m["a"] = func(b bool) float64 { if b { return 1 << 3 }; return v_float64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u864 float64 mapel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u865() {
	m := map[string]func(bool) float64{}
	m["a"] = func(b bool) float64 { if b { return 3 / 2 }; return v_float64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u865 float64 mapel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u866() {
	m := map[string]func(bool) float64{}
	m["a"] = func(b bool) float64 { if b { return 3 / 2 }; return 7 % 4 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u866 float64 mapel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u867() {
	fs := make([]func(bool) float64, 1)
	fs[0] = func(b bool) float64 { return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u867 float64 sliceel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u868() {
	fs := make([]func(bool) float64, 1)
	fs[0] = func(b bool) float64 { if b { return 7 }; return v_float64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u868 float64 sliceel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u869() {
	fs := make([]func(bool) float64, 1)
	fs[0] = func(b bool) float64 { if b { return v_float64 }; return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u869 float64 sliceel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u870() {
	fs := make([]func(bool) float64, 1)
	fs[0] = func(b bool) float64 { if b { return 1 + 2 }; return v_float64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u870 float64 sliceel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u871() {
	fs := make([]func(bool) float64, 1)
	fs[0] = func(b bool) float64 { if b { return 'a' }; return v_float64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u871 float64 sliceel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u872() {
	fs := make([]func(bool) float64, 1)
	fs[0] = func(b bool) float64 { if b { return 1 << 3 }; return v_float64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u872 float64 sliceel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u873() {
	fs := make([]func(bool) float64, 1)
	fs[0] = func(b bool) float64 { if b { return 3 / 2 }; return v_float64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u873 float64 sliceel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u874() {
	fs := make([]func(bool) float64, 1)
	fs[0] = func(b bool) float64 { if b { return 3 / 2 }; return 7 % 4 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u874 float64 sliceel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u875() {
	f, g := func(b bool) float64 { return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u875 float64 pair/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u876() {
	f, g := func(b bool) float64 { if b { return 7 }; return v_float64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u876 float64 pair/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u877() {
	f, g := func(b bool) float64 { if b { return v_float64 }; return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u877 float64 pair/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u878() {
	f, g := func(b bool) float64 { if b { return 1 + 2 }; return v_float64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u878 float64 pair/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u879() {
	f, g := func(b bool) float64 { if b { return 'a' }; return v_float64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u879 float64 pair/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u880() {
	f, g := func(b bool) float64 { if b { return 1 << 3 }; return v_float64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u880 float64 pair/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u881() {
	f, g := func(b bool) float64 { if b { return 3 / 2 }; return v_float64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u881 float64 pair/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u882() {
	f, g := func(b bool) float64 { if b { return 3 / 2 }; return 7 % 4 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u882 float64 pair/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u883() {
	f := func(b bool) float64 { return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u883 float64 anyv/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u884() {
	f := func(b bool) float64 { if b { return 7 }; return v_float64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u884 float64 anyv/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u885() {
	f := func(b bool) float64 { if b { return v_float64 }; return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u885 float64 anyv/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u886() {
	f := func(b bool) float64 { if b { return 1 + 2 }; return v_float64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u886 float64 anyv/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u887() {
	f := func(b bool) float64 { if b { return 'a' }; return v_float64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u887 float64 anyv/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u888() {
	f := func(b bool) float64 { if b { return 1 << 3 }; return v_float64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u888 float64 anyv/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u889() {
	f := func(b bool) float64 { if b { return 3 / 2 }; return v_float64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u889 float64 anyv/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u890() {
	f := func(b bool) float64 { if b { return 3 / 2 }; return 7 % 4 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u890 float64 anyv/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u891() {
	var f = func(b bool) complex128 { return 7 }
	x := f(true)
	fmt.Printf("u891 complex128 var/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u892() {
	var f = func(b bool) complex128 { if b { return 7 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u892 complex128 var/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u893() {
	var f = func(b bool) complex128 { if b { return v_complex128 }; return 7 }
	x := f(true)
	fmt.Printf("u893 complex128 var/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u894() {
	var f = func(b bool) complex128 { if b { return 1 + 2 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u894 complex128 var/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u895() {
	var f = func(b bool) complex128 { if b { return 'a' }; return v_complex128 }
	x := f(true)
	fmt.Printf("u895 complex128 var/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u896() {
	var f = func(b bool) complex128 { if b { return 1 << 3 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u896 complex128 var/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u897() {
	var f = func(b bool) complex128 { if b { return 3 / 2 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u897 complex128 var/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u898() {
	var f = func(b bool) complex128 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u898 complex128 var/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u899() {
	var f func(bool) complex128 = func(b bool) complex128 { return 7 }
	x := f(true)
	fmt.Printf("u899 complex128 vartyped/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u900() {
	var f func(bool) complex128 = func(b bool) complex128 { if b { return 7 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u900 complex128 vartyped/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u901() {
	var f func(bool) complex128 = func(b bool) complex128 { if b { return v_complex128 }; return 7 }
	x := f(true)
	fmt.Printf("u901 complex128 vartyped/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u902() {
	var f func(bool) complex128 = func(b bool) complex128 { if b { return 1 + 2 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u902 complex128 vartyped/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u903() {
	var f func(bool) complex128 = func(b bool) complex128 { if b { return 'a' }; return v_complex128 }
	x := f(true)
	fmt.Printf("u903 complex128 vartyped/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u904() {
	var f func(bool) complex128 = func(b bool) complex128 { if b { return 1 << 3 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u904 complex128 vartyped/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u905() {
	var f func(bool) complex128 = func(b bool) complex128 { if b { return 3 / 2 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u905 complex128 vartyped/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u906() {
	var f func(bool) complex128 = func(b bool) complex128 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u906 complex128 vartyped/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u907() {
	f := func(b bool) complex128 { return v_complex128 }
	f = func(b bool) complex128 { return 7 }
	x := f(true)
	fmt.Printf("u907 complex128 reassign/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u908() {
	f := func(b bool) complex128 { return v_complex128 }
	f = func(b bool) complex128 { if b { return 7 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u908 complex128 reassign/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u909() {
	f := func(b bool) complex128 { return v_complex128 }
	f = func(b bool) complex128 { if b { return v_complex128 }; return 7 }
	x := f(true)
	fmt.Printf("u909 complex128 reassign/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u910() {
	f := func(b bool) complex128 { return v_complex128 }
	f = func(b bool) complex128 { if b { return 1 + 2 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u910 complex128 reassign/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u911() {
	f := func(b bool) complex128 { return v_complex128 }
	f = func(b bool) complex128 { if b { return 'a' }; return v_complex128 }
	x := f(true)
	fmt.Printf("u911 complex128 reassign/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u912() {
	f := func(b bool) complex128 { return v_complex128 }
	f = func(b bool) complex128 { if b { return 1 << 3 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u912 complex128 reassign/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u913() {
	f := func(b bool) complex128 { return v_complex128 }
	f = func(b bool) complex128 { if b { return 3 / 2 }; return v_complex128 }
	x := f(true)
	fmt.Printf("u913 complex128 reassign/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u914() {
	f := func(b bool) complex128 { return v_complex128 }
	f = func(b bool) complex128 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u914 complex128 reassign/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u915() {
	var s struct{ f func(bool) complex128 }
	s.f = func(b bool) complex128 { return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u915 complex128 field/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u916() {
	var s struct{ f func(bool) complex128 }
	s.f = func(b bool) complex128 { if b { return 7 }; return v_complex128 }
	f := s.f
	x := f(true)
	fmt.Printf("u916 complex128 field/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u917() {
	var s struct{ f func(bool) complex128 }
	s.f = func(b bool) complex128 { if b { return v_complex128 }; return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u917 complex128 field/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u918() {
	var s struct{ f func(bool) complex128 }
	s.f = func(b bool) complex128 { if b { return 1 + 2 }; return v_complex128 }
	f := s.f
	x := f(true)
	fmt.Printf("u918 complex128 field/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u919() {
	var s struct{ f func(bool) complex128 }
	s.f = func(b bool) complex128 { if b { return 'a' }; return v_complex128 }
	f := s.f
	x := f(true)
	fmt.Printf("u919 complex128 field/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u920() {
	var s struct{ f func(bool) complex128 }
	s.f = func(b bool) complex128 { if b { return 1 << 3 }; return v_complex128 }
	f := s.f
	x := f(true)
	fmt.Printf("u920 complex128 field/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u921() {
	var s struct{ f func(bool) complex128 }
	s.f = func(b bool) complex128 { if b { return 3 / 2 }; return v_complex128 }
	f := s.f
	x := f(true)
	fmt.Printf("u921 complex128 field/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u922() {
	var s struct{ f func(bool) complex128 }
	s.f = func(b bool) complex128 { if b { return 3 / 2 }; return 7 % 4 }
	f := s.f
	x := f(true)
	fmt.Printf("u922 complex128 field/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u923() {
	m := map[string]func(bool) complex128{}
	m["a"] = func(b bool) complex128 { return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u923 complex128 mapel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u924() {
	m := map[string]func(bool) complex128{}
	m["a"] = func(b bool) complex128 { if b { return 7 }; return v_complex128 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u924 complex128 mapel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u925() {
	m := map[string]func(bool) complex128{}
	m["a"] = func(b bool) complex128 { if b { return v_complex128 }; return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u925 complex128 mapel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u926() {
	m := map[string]func(bool) complex128{}
	m["a"] = func(b bool) complex128 { if b { return 1 + 2 }; return v_complex128 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u926 complex128 mapel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u927() {
	m := map[string]func(bool) complex128{}
	m["a"] = func(b bool) complex128 { if b { return 'a' }; return v_complex128 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u927 complex128 mapel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u928() {
	m := map[string]func(bool) complex128{}
	m["a"] = func(b bool) complex128 { if b { return 1 << 3 }; return v_complex128 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u928 complex128 mapel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u929() {
	m := map[string]func(bool) complex128{}
	m["a"] = func(b bool) complex128 { if b { return 3 / 2 }; return v_complex128 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u929 complex128 mapel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u930() {
	m := map[string]func(bool) complex128{}
	m["a"] = func(b bool) complex128 { if b { return 3 / 2 }; return 7 % 4 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u930 complex128 mapel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u931() {
	fs := make([]func(bool) complex128, 1)
	fs[0] = func(b bool) complex128 { return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u931 complex128 sliceel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u932() {
	fs := make([]func(bool) complex128, 1)
	fs[0] = func(b bool) complex128 { if b { return 7 }; return v_complex128 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u932 complex128 sliceel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u933() {
	fs := make([]func(bool) complex128, 1)
	fs[0] = func(b bool) complex128 { if b { return v_complex128 }; return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u933 complex128 sliceel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u934() {
	fs := make([]func(bool) complex128, 1)
	fs[0] = func(b bool) complex128 { if b { return 1 + 2 }; return v_complex128 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u934 complex128 sliceel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u935() {
	fs := make([]func(bool) complex128, 1)
	fs[0] = func(b bool) complex128 { if b { return 'a' }; return v_complex128 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u935 complex128 sliceel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u936() {
	fs := make([]func(bool) complex128, 1)
	fs[0] = func(b bool) complex128 { if b { return 1 << 3 }; return v_complex128 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u936 complex128 sliceel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u937() {
	fs := make([]func(bool) complex128, 1)
	fs[0] = func(b bool) complex128 { if b { return 3 / 2 }; return v_complex128 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u937 complex128 sliceel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u938() {
	fs := make([]func(bool) complex128, 1)
	fs[0] = func(b bool) complex128 { if b { return 3 / 2 }; return 7 % 4 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u938 complex128 sliceel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u939() {
	f, g := func(b bool) complex128 { return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u939 complex128 pair/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u940() {
	f, g := func(b bool) complex128 { if b { return 7 }; return v_complex128 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u940 complex128 pair/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u941() {
	f, g := func(b bool) complex128 { if b { return v_complex128 }; return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u941 complex128 pair/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u942() {
	f, g := func(b bool) complex128 { if b { return 1 + 2 }; return v_complex128 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u942 complex128 pair/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u943() {
	f, g := func(b bool) complex128 { if b { return 'a' }; return v_complex128 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u943 complex128 pair/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u944() {
	f, g := func(b bool) complex128 { if b { return 1 << 3 }; return v_complex128 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u944 complex128 pair/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u945() {
	f, g := func(b bool) complex128 { if b { return 3 / 2 }; return v_complex128 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u945 complex128 pair/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u946() {
	f, g := func(b bool) complex128 { if b { return 3 / 2 }; return 7 % 4 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u946 complex128 pair/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u947() {
	f := func(b bool) complex128 { return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u947 complex128 anyv/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u948() {
	f := func(b bool) complex128 { if b { return 7 }; return v_complex128 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u948 complex128 anyv/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u949() {
	f := func(b bool) complex128 { if b { return v_complex128 }; return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u949 complex128 anyv/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u950() {
	f := func(b bool) complex128 { if b { return 1 + 2 }; return v_complex128 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u950 complex128 anyv/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u951() {
	f := func(b bool) complex128 { if b { return 'a' }; return v_complex128 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u951 complex128 anyv/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u952() {
	f := func(b bool) complex128 { if b { return 1 << 3 }; return v_complex128 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u952 complex128 anyv/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u953() {
	f := func(b bool) complex128 { if b { return 3 / 2 }; return v_complex128 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u953 complex128 anyv/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u954() {
	f := func(b bool) complex128 { if b { return 3 / 2 }; return 7 % 4 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u954 complex128 anyv/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u955() {
	var f = func(b bool) MyU8 { return 7 }
	x := f(true)
	fmt.Printf("u955 MyU8 var/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u956() {
	var f = func(b bool) MyU8 { if b { return 7 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u956 MyU8 var/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u957() {
	var f = func(b bool) MyU8 { if b { return v_MyU8 }; return 7 }
	x := f(true)
	fmt.Printf("u957 MyU8 var/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u958() {
	var f = func(b bool) MyU8 { if b { return 1 + 2 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u958 MyU8 var/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u959() {
	var f = func(b bool) MyU8 { if b { return 'a' }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u959 MyU8 var/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u960() {
	var f = func(b bool) MyU8 { if b { return 1 << 3 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u960 MyU8 var/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u961() {
	var f = func(b bool) MyU8 { if b { return 3 / 2 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u961 MyU8 var/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u962() {
	var f = func(b bool) MyU8 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u962 MyU8 var/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u963() {
	var f func(bool) MyU8 = func(b bool) MyU8 { return 7 }
	x := f(true)
	fmt.Printf("u963 MyU8 vartyped/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u964() {
	var f func(bool) MyU8 = func(b bool) MyU8 { if b { return 7 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u964 MyU8 vartyped/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u965() {
	var f func(bool) MyU8 = func(b bool) MyU8 { if b { return v_MyU8 }; return 7 }
	x := f(true)
	fmt.Printf("u965 MyU8 vartyped/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u966() {
	var f func(bool) MyU8 = func(b bool) MyU8 { if b { return 1 + 2 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u966 MyU8 vartyped/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u967() {
	var f func(bool) MyU8 = func(b bool) MyU8 { if b { return 'a' }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u967 MyU8 vartyped/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u968() {
	var f func(bool) MyU8 = func(b bool) MyU8 { if b { return 1 << 3 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u968 MyU8 vartyped/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u969() {
	var f func(bool) MyU8 = func(b bool) MyU8 { if b { return 3 / 2 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u969 MyU8 vartyped/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u970() {
	var f func(bool) MyU8 = func(b bool) MyU8 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u970 MyU8 vartyped/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u971() {
	f := func(b bool) MyU8 { return v_MyU8 }
	f = func(b bool) MyU8 { return 7 }
	x := f(true)
	fmt.Printf("u971 MyU8 reassign/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u972() {
	f := func(b bool) MyU8 { return v_MyU8 }
	f = func(b bool) MyU8 { if b { return 7 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u972 MyU8 reassign/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u973() {
	f := func(b bool) MyU8 { return v_MyU8 }
	f = func(b bool) MyU8 { if b { return v_MyU8 }; return 7 }
	x := f(true)
	fmt.Printf("u973 MyU8 reassign/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u974() {
	f := func(b bool) MyU8 { return v_MyU8 }
	f = func(b bool) MyU8 { if b { return 1 + 2 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u974 MyU8 reassign/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u975() {
	f := func(b bool) MyU8 { return v_MyU8 }
	f = func(b bool) MyU8 { if b { return 'a' }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u975 MyU8 reassign/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u976() {
	f := func(b bool) MyU8 { return v_MyU8 }
	f = func(b bool) MyU8 { if b { return 1 << 3 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u976 MyU8 reassign/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u977() {
	f := func(b bool) MyU8 { return v_MyU8 }
	f = func(b bool) MyU8 { if b { return 3 / 2 }; return v_MyU8 }
	x := f(true)
	fmt.Printf("u977 MyU8 reassign/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u978() {
	f := func(b bool) MyU8 { return v_MyU8 }
	f = func(b bool) MyU8 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u978 MyU8 reassign/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u979() {
	var s struct{ f func(bool) MyU8 }
	s.f = func(b bool) MyU8 { return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u979 MyU8 field/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u980() {
	var s struct{ f func(bool) MyU8 }
	s.f = func(b bool) MyU8 { if b { return 7 }; return v_MyU8 }
	f := s.f
	x := f(true)
	fmt.Printf("u980 MyU8 field/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u981() {
	var s struct{ f func(bool) MyU8 }
	s.f = func(b bool) MyU8 { if b { return v_MyU8 }; return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u981 MyU8 field/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u982() {
	var s struct{ f func(bool) MyU8 }
	s.f = func(b bool) MyU8 { if b { return 1 + 2 }; return v_MyU8 }
	f := s.f
	x := f(true)
	fmt.Printf("u982 MyU8 field/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u983() {
	var s struct{ f func(bool) MyU8 }
	s.f = func(b bool) MyU8 { if b { return 'a' }; return v_MyU8 }
	f := s.f
	x := f(true)
	fmt.Printf("u983 MyU8 field/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u984() {
	var s struct{ f func(bool) MyU8 }
	s.f = func(b bool) MyU8 { if b { return 1 << 3 }; return v_MyU8 }
	f := s.f
	x := f(true)
	fmt.Printf("u984 MyU8 field/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u985() {
	var s struct{ f func(bool) MyU8 }
	s.f = func(b bool) MyU8 { if b { return 3 / 2 }; return v_MyU8 }
	f := s.f
	x := f(true)
	fmt.Printf("u985 MyU8 field/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u986() {
	var s struct{ f func(bool) MyU8 }
	s.f = func(b bool) MyU8 { if b { return 3 / 2 }; return 7 % 4 }
	f := s.f
	x := f(true)
	fmt.Printf("u986 MyU8 field/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u987() {
	m := map[string]func(bool) MyU8{}
	m["a"] = func(b bool) MyU8 { return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u987 MyU8 mapel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u988() {
	m := map[string]func(bool) MyU8{}
	m["a"] = func(b bool) MyU8 { if b { return 7 }; return v_MyU8 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u988 MyU8 mapel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u989() {
	m := map[string]func(bool) MyU8{}
	m["a"] = func(b bool) MyU8 { if b { return v_MyU8 }; return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u989 MyU8 mapel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u990() {
	m := map[string]func(bool) MyU8{}
	m["a"] = func(b bool) MyU8 { if b { return 1 + 2 }; return v_MyU8 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u990 MyU8 mapel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u991() {
	m := map[string]func(bool) MyU8{}
	m["a"] = func(b bool) MyU8 { if b { return 'a' }; return v_MyU8 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u991 MyU8 mapel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u992() {
	m := map[string]func(bool) MyU8{}
	m["a"] = func(b bool) MyU8 { if b { return 1 << 3 }; return v_MyU8 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u992 MyU8 mapel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u993() {
	m := map[string]func(bool) MyU8{}
	m["a"] = func(b bool) MyU8 { if b { return 3 / 2 }; return v_MyU8 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u993 MyU8 mapel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u994() {
	m := map[string]func(bool) MyU8{}
	m["a"] = func(b bool) MyU8 { if b { return 3 / 2 }; return 7 % 4 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u994 MyU8 mapel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u995() {
	fs := make([]func(bool) MyU8, 1)
	fs[0] = func(b bool) MyU8 { return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u995 MyU8 sliceel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u996() {
	fs := make([]func(bool) MyU8, 1)
	fs[0] = func(b bool) MyU8 { if b { return 7 }; return v_MyU8 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u996 MyU8 sliceel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u997() {
	fs := make([]func(bool) MyU8, 1)
	fs[0] = func(b bool) MyU8 { if b { return v_MyU8 }; return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u997 MyU8 sliceel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u998() {
	fs := make([]func(bool) MyU8, 1)
	fs[0] = func(b bool) MyU8 { if b { return 1 + 2 }; return v_MyU8 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u998 MyU8 sliceel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u999() {
	fs := make([]func(bool) MyU8, 1)
	fs[0] = func(b bool) MyU8 { if b { return 'a' }; return v_MyU8 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u999 MyU8 sliceel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1000() {
	fs := make([]func(bool) MyU8, 1)
	fs[0] = func(b bool) MyU8 { if b { return 1 << 3 }; return v_MyU8 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1000 MyU8 sliceel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1001() {
	fs := make([]func(bool) MyU8, 1)
	fs[0] = func(b bool) MyU8 { if b { return 3 / 2 }; return v_MyU8 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1001 MyU8 sliceel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1002() {
	fs := make([]func(bool) MyU8, 1)
	fs[0] = func(b bool) MyU8 { if b { return 3 / 2 }; return 7 % 4 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1002 MyU8 sliceel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1003() {
	f, g := func(b bool) MyU8 { return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1003 MyU8 pair/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1004() {
	f, g := func(b bool) MyU8 { if b { return 7 }; return v_MyU8 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1004 MyU8 pair/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1005() {
	f, g := func(b bool) MyU8 { if b { return v_MyU8 }; return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1005 MyU8 pair/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1006() {
	f, g := func(b bool) MyU8 { if b { return 1 + 2 }; return v_MyU8 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1006 MyU8 pair/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1007() {
	f, g := func(b bool) MyU8 { if b { return 'a' }; return v_MyU8 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1007 MyU8 pair/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1008() {
	f, g := func(b bool) MyU8 { if b { return 1 << 3 }; return v_MyU8 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1008 MyU8 pair/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1009() {
	f, g := func(b bool) MyU8 { if b { return 3 / 2 }; return v_MyU8 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1009 MyU8 pair/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1010() {
	f, g := func(b bool) MyU8 { if b { return 3 / 2 }; return 7 % 4 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1010 MyU8 pair/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1011() {
	f := func(b bool) MyU8 { return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1011 MyU8 anyv/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1012() {
	f := func(b bool) MyU8 { if b { return 7 }; return v_MyU8 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1012 MyU8 anyv/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1013() {
	f := func(b bool) MyU8 { if b { return v_MyU8 }; return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1013 MyU8 anyv/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1014() {
	f := func(b bool) MyU8 { if b { return 1 + 2 }; return v_MyU8 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1014 MyU8 anyv/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1015() {
	f := func(b bool) MyU8 { if b { return 'a' }; return v_MyU8 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1015 MyU8 anyv/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1016() {
	f := func(b bool) MyU8 { if b { return 1 << 3 }; return v_MyU8 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1016 MyU8 anyv/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1017() {
	f := func(b bool) MyU8 { if b { return 3 / 2 }; return v_MyU8 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1017 MyU8 anyv/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1018() {
	f := func(b bool) MyU8 { if b { return 3 / 2 }; return 7 % 4 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1018 MyU8 anyv/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1019() {
	var f = func(b bool) MyF { return 7 }
	x := f(true)
	fmt.Printf("u1019 MyF var/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1020() {
	var f = func(b bool) MyF { if b { return 7 }; return v_MyF }
	x := f(true)
	fmt.Printf("u1020 MyF var/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1021() {
	var f = func(b bool) MyF { if b { return v_MyF }; return 7 }
	x := f(true)
	fmt.Printf("u1021 MyF var/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1022() {
	var f = func(b bool) MyF { if b { return 1 + 2 }; return v_MyF }
	x := f(true)
	fmt.Printf("u1022 MyF var/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1023() {
	var f = func(b bool) MyF { if b { return 'a' }; return v_MyF }
	x := f(true)
	fmt.Printf("u1023 MyF var/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1024() {
	var f = func(b bool) MyF { if b { return 1 << 3 }; return v_MyF }
	x := f(true)
	fmt.Printf("u1024 MyF var/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1025() {
	var f = func(b bool) MyF { if b { return 3 / 2 }; return v_MyF }
	x := f(true)
	fmt.Printf("u1025 MyF var/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1026() {
	var f = func(b bool) MyF { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u1026 MyF var/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1027() {
	var f func(bool) MyF = func(b bool) MyF { return 7 }
	x := f(true)
	fmt.Printf("u1027 MyF vartyped/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1028() {
	var f func(bool) MyF = func(b bool) MyF { if b { return 7 }; return v_MyF }
	x := f(true)
	fmt.Printf("u1028 MyF vartyped/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1029() {
	var f func(bool) MyF = func(b bool) MyF { if b { return v_MyF }; return 7 }
	x := f(true)
	fmt.Printf("u1029 MyF vartyped/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1030() {
	var f func(bool) MyF = func(b bool) MyF { if b { return 1 + 2 }; return v_MyF }
	x := f(true)
	fmt.Printf("u1030 MyF vartyped/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1031() {
	var f func(bool) MyF = func(b bool) MyF { if b { return 'a' }; return v_MyF }
	x := f(true)
	fmt.Printf("u1031 MyF vartyped/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1032() {
	var f func(bool) MyF = func(b bool) MyF { if b { return 1 << 3 }; return v_MyF }
	x := f(true)
	fmt.Printf("u1032 MyF vartyped/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1033() {
	var f func(bool) MyF = func(b bool) MyF { if b { return 3 / 2 }; return v_MyF }
	x := f(true)
	fmt.Printf("u1033 MyF vartyped/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1034() {
	var f func(bool) MyF = func(b bool) MyF { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u1034 MyF vartyped/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1035() {
	f := func(b bool) MyF { return v_MyF }
	f = func(b bool) MyF { return 7 }
	x := f(true)
	fmt.Printf("u1035 MyF reassign/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1036() {
	f := func(b bool) MyF { return v_MyF }
	f = func(b bool) MyF { if b { return 7 }; return v_MyF }
	x := f(true)
	fmt.Printf("u1036 MyF reassign/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1037() {
	f := func(b bool) MyF { return v_MyF }
	f = func(b bool) MyF { if b { return v_MyF }; return 7 }
	x := f(true)
	fmt.Printf("u1037 MyF reassign/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1038() {
	f := func(b bool) MyF { return v_MyF }
	f = func(b bool) MyF { if b { return 1 + 2 }; return v_MyF }
	x := f(true)
	fmt.Printf("u1038 MyF reassign/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1039() {
	f := func(b bool) MyF { return v_MyF }
	f = func(b bool) MyF { if b { return 'a' }; return v_MyF }
	x := f(true)
	fmt.Printf("u1039 MyF reassign/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1040() {
	f := func(b bool) MyF { return v_MyF }
	f = func(b bool) MyF { if b { return 1 << 3 }; return v_MyF }
	x := f(true)
	fmt.Printf("u1040 MyF reassign/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1041() {
	f := func(b bool) MyF { return v_MyF }
	f = func(b bool) MyF { if b { return 3 / 2 }; return v_MyF }
	x := f(true)
	fmt.Printf("u1041 MyF reassign/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1042() {
	f := func(b bool) MyF { return v_MyF }
	f = func(b bool) MyF { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u1042 MyF reassign/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1043() {
	var s struct{ f func(bool) MyF }
	s.f = func(b bool) MyF { return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u1043 MyF field/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1044() {
	var s struct{ f func(bool) MyF }
	s.f = func(b bool) MyF { if b { return 7 }; return v_MyF }
	f := s.f
	x := f(true)
	fmt.Printf("u1044 MyF field/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1045() {
	var s struct{ f func(bool) MyF }
	s.f = func(b bool) MyF { if b { return v_MyF }; return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u1045 MyF field/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1046() {
	var s struct{ f func(bool) MyF }
	s.f = func(b bool) MyF { if b { return 1 + 2 }; return v_MyF }
	f := s.f
	x := f(true)
	fmt.Printf("u1046 MyF field/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1047() {
	var s struct{ f func(bool) MyF }
	s.f = func(b bool) MyF { if b { return 'a' }; return v_MyF }
	f := s.f
	x := f(true)
	fmt.Printf("u1047 MyF field/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1048() {
	var s struct{ f func(bool) MyF }
	s.f = func(b bool) MyF { if b { return 1 << 3 }; return v_MyF }
	f := s.f
	x := f(true)
	fmt.Printf("u1048 MyF field/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1049() {
	var s struct{ f func(bool) MyF }
	s.f = func(b bool) MyF { if b { return 3 / 2 }; return v_MyF }
	f := s.f
	x := f(true)
	fmt.Printf("u1049 MyF field/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1050() {
	var s struct{ f func(bool) MyF }
	s.f = func(b bool) MyF { if b { return 3 / 2 }; return 7 % 4 }
	f := s.f
	x := f(true)
	fmt.Printf("u1050 MyF field/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1051() {
	m := map[string]func(bool) MyF{}
	m["a"] = func(b bool) MyF { return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1051 MyF mapel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1052() {
	m := map[string]func(bool) MyF{}
	m["a"] = func(b bool) MyF { if b { return 7 }; return v_MyF }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1052 MyF mapel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1053() {
	m := map[string]func(bool) MyF{}
	m["a"] = func(b bool) MyF { if b { return v_MyF }; return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1053 MyF mapel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1054() {
	m := map[string]func(bool) MyF{}
	m["a"] = func(b bool) MyF { if b { return 1 + 2 }; return v_MyF }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1054 MyF mapel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1055() {
	m := map[string]func(bool) MyF{}
	m["a"] = func(b bool) MyF { if b { return 'a' }; return v_MyF }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1055 MyF mapel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1056() {
	m := map[string]func(bool) MyF{}
	m["a"] = func(b bool) MyF { if b { return 1 << 3 }; return v_MyF }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1056 MyF mapel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1057() {
	m := map[string]func(bool) MyF{}
	m["a"] = func(b bool) MyF { if b { return 3 / 2 }; return v_MyF }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1057 MyF mapel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1058() {
	m := map[string]func(bool) MyF{}
	m["a"] = func(b bool) MyF { if b { return 3 / 2 }; return 7 % 4 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1058 MyF mapel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1059() {
	fs := make([]func(bool) MyF, 1)
	fs[0] = func(b bool) MyF { return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1059 MyF sliceel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1060() {
	fs := make([]func(bool) MyF, 1)
	fs[0] = func(b bool) MyF { if b { return 7 }; return v_MyF }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1060 MyF sliceel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1061() {
	fs := make([]func(bool) MyF, 1)
	fs[0] = func(b bool) MyF { if b { return v_MyF }; return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1061 MyF sliceel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1062() {
	fs := make([]func(bool) MyF, 1)
	fs[0] = func(b bool) MyF { if b { return 1 + 2 }; return v_MyF }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1062 MyF sliceel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1063() {
	fs := make([]func(bool) MyF, 1)
	fs[0] = func(b bool) MyF { if b { return 'a' }; return v_MyF }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1063 MyF sliceel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1064() {
	fs := make([]func(bool) MyF, 1)
	fs[0] = func(b bool) MyF { if b { return 1 << 3 }; return v_MyF }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1064 MyF sliceel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1065() {
	fs := make([]func(bool) MyF, 1)
	fs[0] = func(b bool) MyF { if b { return 3 / 2 }; return v_MyF }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1065 MyF sliceel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1066() {
	fs := make([]func(bool) MyF, 1)
	fs[0] = func(b bool) MyF { if b { return 3 / 2 }; return 7 % 4 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1066 MyF sliceel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1067() {
	f, g := func(b bool) MyF { return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1067 MyF pair/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1068() {
	f, g := func(b bool) MyF { if b { return 7 }; return v_MyF }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1068 MyF pair/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1069() {
	f, g := func(b bool) MyF { if b { return v_MyF }; return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1069 MyF pair/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1070() {
	f, g := func(b bool) MyF { if b { return 1 + 2 }; return v_MyF }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1070 MyF pair/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1071() {
	f, g := func(b bool) MyF { if b { return 'a' }; return v_MyF }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1071 MyF pair/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1072() {
	f, g := func(b bool) MyF { if b { return 1 << 3 }; return v_MyF }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1072 MyF pair/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1073() {
	f, g := func(b bool) MyF { if b { return 3 / 2 }; return v_MyF }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1073 MyF pair/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1074() {
	f, g := func(b bool) MyF { if b { return 3 / 2 }; return 7 % 4 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1074 MyF pair/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1075() {
	f := func(b bool) MyF { return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1075 MyF anyv/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1076() {
	f := func(b bool) MyF { if b { return 7 }; return v_MyF }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1076 MyF anyv/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1077() {
	f := func(b bool) MyF { if b { return v_MyF }; return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1077 MyF anyv/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1078() {
	f := func(b bool) MyF { if b { return 1 + 2 }; return v_MyF }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1078 MyF anyv/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1079() {
	f := func(b bool) MyF { if b { return 'a' }; return v_MyF }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1079 MyF anyv/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1080() {
	f := func(b bool) MyF { if b { return 1 << 3 }; return v_MyF }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1080 MyF anyv/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1081() {
	f := func(b bool) MyF { if b { return 3 / 2 }; return v_MyF }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1081 MyF anyv/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1082() {
	f := func(b bool) MyF { if b { return 3 / 2 }; return 7 % 4 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1082 MyF anyv/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1083() {
	var f = func(b bool) MyI64 { return 7 }
	x := f(true)
	fmt.Printf("u1083 MyI64 var/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1084() {
	var f = func(b bool) MyI64 { if b { return 7 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1084 MyI64 var/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1085() {
	var f = func(b bool) MyI64 { if b { return v_MyI64 }; return 7 }
	x := f(true)
	fmt.Printf("u1085 MyI64 var/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1086() {
	var f = func(b bool) MyI64 { if b { return 1 + 2 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1086 MyI64 var/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1087() {
	var f = func(b bool) MyI64 { if b { return 'a' }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1087 MyI64 var/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1088() {
	var f = func(b bool) MyI64 { if b { return 1 << 3 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1088 MyI64 var/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1089() {
	var f = func(b bool) MyI64 { if b { return 3 / 2 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1089 MyI64 var/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1090() {
	var f = func(b bool) MyI64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u1090 MyI64 var/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1091() {
	var f func(bool) MyI64 = func(b bool) MyI64 { return 7 }
	x := f(true)
	fmt.Printf("u1091 MyI64 vartyped/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1092() {
	var f func(bool) MyI64 = func(b bool) MyI64 { if b { return 7 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1092 MyI64 vartyped/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1093() {
	var f func(bool) MyI64 = func(b bool) MyI64 { if b { return v_MyI64 }; return 7 }
	x := f(true)
	fmt.Printf("u1093 MyI64 vartyped/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1094() {
	var f func(bool) MyI64 = func(b bool) MyI64 { if b { return 1 + 2 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1094 MyI64 vartyped/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1095() {
	var f func(bool) MyI64 = func(b bool) MyI64 { if b { return 'a' }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1095 MyI64 vartyped/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1096() {
	var f func(bool) MyI64 = func(b bool) MyI64 { if b { return 1 << 3 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1096 MyI64 vartyped/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1097() {
	var f func(bool) MyI64 = func(b bool) MyI64 { if b { return 3 / 2 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1097 MyI64 vartyped/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1098() {
	var f func(bool) MyI64 = func(b bool) MyI64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u1098 MyI64 vartyped/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1099() {
	f := func(b bool) MyI64 { return v_MyI64 }
	f = func(b bool) MyI64 { return 7 }
	x := f(true)
	fmt.Printf("u1099 MyI64 reassign/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1100() {
	f := func(b bool) MyI64 { return v_MyI64 }
	f = func(b bool) MyI64 { if b { return 7 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1100 MyI64 reassign/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1101() {
	f := func(b bool) MyI64 { return v_MyI64 }
	f = func(b bool) MyI64 { if b { return v_MyI64 }; return 7 }
	x := f(true)
	fmt.Printf("u1101 MyI64 reassign/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1102() {
	f := func(b bool) MyI64 { return v_MyI64 }
	f = func(b bool) MyI64 { if b { return 1 + 2 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1102 MyI64 reassign/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1103() {
	f := func(b bool) MyI64 { return v_MyI64 }
	f = func(b bool) MyI64 { if b { return 'a' }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1103 MyI64 reassign/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1104() {
	f := func(b bool) MyI64 { return v_MyI64 }
	f = func(b bool) MyI64 { if b { return 1 << 3 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1104 MyI64 reassign/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1105() {
	f := func(b bool) MyI64 { return v_MyI64 }
	f = func(b bool) MyI64 { if b { return 3 / 2 }; return v_MyI64 }
	x := f(true)
	fmt.Printf("u1105 MyI64 reassign/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1106() {
	f := func(b bool) MyI64 { return v_MyI64 }
	f = func(b bool) MyI64 { if b { return 3 / 2 }; return 7 % 4 }
	x := f(true)
	fmt.Printf("u1106 MyI64 reassign/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1107() {
	var s struct{ f func(bool) MyI64 }
	s.f = func(b bool) MyI64 { return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u1107 MyI64 field/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1108() {
	var s struct{ f func(bool) MyI64 }
	s.f = func(b bool) MyI64 { if b { return 7 }; return v_MyI64 }
	f := s.f
	x := f(true)
	fmt.Printf("u1108 MyI64 field/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1109() {
	var s struct{ f func(bool) MyI64 }
	s.f = func(b bool) MyI64 { if b { return v_MyI64 }; return 7 }
	f := s.f
	x := f(true)
	fmt.Printf("u1109 MyI64 field/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1110() {
	var s struct{ f func(bool) MyI64 }
	s.f = func(b bool) MyI64 { if b { return 1 + 2 }; return v_MyI64 }
	f := s.f
	x := f(true)
	fmt.Printf("u1110 MyI64 field/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1111() {
	var s struct{ f func(bool) MyI64 }
	s.f = func(b bool) MyI64 { if b { return 'a' }; return v_MyI64 }
	f := s.f
	x := f(true)
	fmt.Printf("u1111 MyI64 field/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1112() {
	var s struct{ f func(bool) MyI64 }
	s.f = func(b bool) MyI64 { if b { return 1 << 3 }; return v_MyI64 }
	f := s.f
	x := f(true)
	fmt.Printf("u1112 MyI64 field/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1113() {
	var s struct{ f func(bool) MyI64 }
	s.f = func(b bool) MyI64 { if b { return 3 / 2 }; return v_MyI64 }
	f := s.f
	x := f(true)
	fmt.Printf("u1113 MyI64 field/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1114() {
	var s struct{ f func(bool) MyI64 }
	s.f = func(b bool) MyI64 { if b { return 3 / 2 }; return 7 % 4 }
	f := s.f
	x := f(true)
	fmt.Printf("u1114 MyI64 field/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1115() {
	m := map[string]func(bool) MyI64{}
	m["a"] = func(b bool) MyI64 { return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1115 MyI64 mapel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1116() {
	m := map[string]func(bool) MyI64{}
	m["a"] = func(b bool) MyI64 { if b { return 7 }; return v_MyI64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1116 MyI64 mapel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1117() {
	m := map[string]func(bool) MyI64{}
	m["a"] = func(b bool) MyI64 { if b { return v_MyI64 }; return 7 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1117 MyI64 mapel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1118() {
	m := map[string]func(bool) MyI64{}
	m["a"] = func(b bool) MyI64 { if b { return 1 + 2 }; return v_MyI64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1118 MyI64 mapel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1119() {
	m := map[string]func(bool) MyI64{}
	m["a"] = func(b bool) MyI64 { if b { return 'a' }; return v_MyI64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1119 MyI64 mapel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1120() {
	m := map[string]func(bool) MyI64{}
	m["a"] = func(b bool) MyI64 { if b { return 1 << 3 }; return v_MyI64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1120 MyI64 mapel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1121() {
	m := map[string]func(bool) MyI64{}
	m["a"] = func(b bool) MyI64 { if b { return 3 / 2 }; return v_MyI64 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1121 MyI64 mapel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1122() {
	m := map[string]func(bool) MyI64{}
	m["a"] = func(b bool) MyI64 { if b { return 3 / 2 }; return 7 % 4 }
	f := m["a"]
	x := f(true)
	fmt.Printf("u1122 MyI64 mapel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1123() {
	fs := make([]func(bool) MyI64, 1)
	fs[0] = func(b bool) MyI64 { return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1123 MyI64 sliceel/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1124() {
	fs := make([]func(bool) MyI64, 1)
	fs[0] = func(b bool) MyI64 { if b { return 7 }; return v_MyI64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1124 MyI64 sliceel/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1125() {
	fs := make([]func(bool) MyI64, 1)
	fs[0] = func(b bool) MyI64 { if b { return v_MyI64 }; return 7 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1125 MyI64 sliceel/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1126() {
	fs := make([]func(bool) MyI64, 1)
	fs[0] = func(b bool) MyI64 { if b { return 1 + 2 }; return v_MyI64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1126 MyI64 sliceel/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1127() {
	fs := make([]func(bool) MyI64, 1)
	fs[0] = func(b bool) MyI64 { if b { return 'a' }; return v_MyI64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1127 MyI64 sliceel/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1128() {
	fs := make([]func(bool) MyI64, 1)
	fs[0] = func(b bool) MyI64 { if b { return 1 << 3 }; return v_MyI64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1128 MyI64 sliceel/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1129() {
	fs := make([]func(bool) MyI64, 1)
	fs[0] = func(b bool) MyI64 { if b { return 3 / 2 }; return v_MyI64 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1129 MyI64 sliceel/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1130() {
	fs := make([]func(bool) MyI64, 1)
	fs[0] = func(b bool) MyI64 { if b { return 3 / 2 }; return 7 % 4 }
	f := fs[0]
	x := f(true)
	fmt.Printf("u1130 MyI64 sliceel/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1131() {
	f, g := func(b bool) MyI64 { return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1131 MyI64 pair/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1132() {
	f, g := func(b bool) MyI64 { if b { return 7 }; return v_MyI64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1132 MyI64 pair/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1133() {
	f, g := func(b bool) MyI64 { if b { return v_MyI64 }; return 7 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1133 MyI64 pair/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1134() {
	f, g := func(b bool) MyI64 { if b { return 1 + 2 }; return v_MyI64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1134 MyI64 pair/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1135() {
	f, g := func(b bool) MyI64 { if b { return 'a' }; return v_MyI64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1135 MyI64 pair/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1136() {
	f, g := func(b bool) MyI64 { if b { return 1 << 3 }; return v_MyI64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1136 MyI64 pair/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1137() {
	f, g := func(b bool) MyI64 { if b { return 3 / 2 }; return v_MyI64 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1137 MyI64 pair/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1138() {
	f, g := func(b bool) MyI64 { if b { return 3 / 2 }; return 7 % 4 }, 5
	_ = g
	x := f(true)
	fmt.Printf("u1138 MyI64 pair/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1139() {
	f := func(b bool) MyI64 { return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1139 MyI64 anyv/lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1140() {
	f := func(b bool) MyI64 { if b { return 7 }; return v_MyI64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1140 MyI64 anyv/lit+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1141() {
	f := func(b bool) MyI64 { if b { return v_MyI64 }; return 7 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1141 MyI64 anyv/typed+lit %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1142() {
	f := func(b bool) MyI64 { if b { return 1 + 2 }; return v_MyI64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1142 MyI64 anyv/expr+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1143() {
	f := func(b bool) MyI64 { if b { return 'a' }; return v_MyI64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1143 MyI64 anyv/rune+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1144() {
	f := func(b bool) MyI64 { if b { return 1 << 3 }; return v_MyI64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1144 MyI64 anyv/shift+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1145() {
	f := func(b bool) MyI64 { if b { return 3 / 2 }; return v_MyI64 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1145 MyI64 anyv/iquot+typed %v %v %v %T\n", f != nil, x, f(false), x)
}

func u1146() {
	f := func(b bool) MyI64 { if b { return 3 / 2 }; return 7 % 4 }
	var a any = f
	fmt.Printf("%T ", a)
	x := f(true)
	fmt.Printf("u1146 MyI64 anyv/iquot+rem %v %v %v %T\n", f != nil, x, f(false), x)
}

func main() {
	u001()
	u002()
	u003()
	u004()
	u005()
	u006()
	u007()
	u008()
	u009()
	u010()
	u011()
	u012()
	u013()
	u014()
	u015()
	u016()
	u017()
	u018()
	u019()
	u020()
	u021()
	u022()
	u023()
	u024()
	u025()
	u026()
	u027()
	u028()
	u029()
	u030()
	u031()
	u032()
	u033()
	u034()
	u035()
	u036()
	u037()
	u038()
	u039()
	u040()
	u041()
	u042()
	u043()
	u044()
	u045()
	u046()
	u047()
	u048()
	u049()
	u050()
	u051()
	u052()
	u053()
	u054()
	u055()
	u056()
	u057()
	u058()
	u059()
	u060()
	u061()
	u062()
	u063()
	u064()
	u065()
	u066()
	u067()
	u068()
	u069()
	u070()
	u071()
	u072()
	u073()
	u074()
	u075()
	u076()
	u077()
	u078()
	u079()
	u080()
	u081()
	u082()
	u083()
	u084()
	u085()
	u086()
	u087()
	u088()
	u089()
	u090()
	u091()
	u092()
	u093()
	u094()
	u095()
	u096()
	u097()
	u098()
	u099()
	u100()
	u101()
	u102()
	u103()
	u104()
	u105()
	u106()
	u107()
	u108()
	u109()
	u110()
	u111()
	u112()
	u113()
	u114()
	u115()
	u116()
	u117()
	u118()
	u119()
	u120()
	u121()
	u122()
	u123()
	u124()
	u125()
	u126()
	u127()
	u128()
	u129()
	u130()
	u131()
	u132()
	u133()
	u134()
	u135()
	u136()
	u137()
	u138()
	u139()
	u140()
	u141()
	u142()
	u143()
	u144()
	u145()
	u146()
	u147()
	u148()
	u149()
	u150()
	u151()
	u152()
	u153()
	u154()
	u155()
	u156()
	u157()
	u158()
	u159()
	u160()
	u161()
	u162()
	u163()
	u164()
	u165()
	u166()
	u167()
	u168()
	u169()
	u170()
	u171()
	u172()
	u173()
	u174()
	u175()
	u176()
	u177()
	u178()
	u179()
	u180()
	u181()
	u182()
	u183()
	u184()
	u185()
	u186()
	u187()
	u188()
	u189()
	u190()
	u191()
	u192()
	u193()
	u194()
	u195()
	u196()
	u197()
	u198()
	u199()
	u200()
	u201()
	u202()
	u203()
	u204()
	u205()
	u206()
	u207()
	u208()
	u209()
	u210()
	u211()
	u212()
	u213()
	u214()
	u215()
	u216()
	u217()
	u218()
	u219()
	u220()
	u221()
	u222()
	u223()
	u224()
	u225()
	u226()
	u227()
	u228()
	u229()
	u230()
	u231()
	u232()
	u233()
	u234()
	u235()
	u236()
	u237()
	u238()
	u239()
	u240()
	u241()
	u242()
	u243()
	u244()
	u245()
	u246()
	u247()
	u248()
	u249()
	u250()
	u251()
	u252()
	u253()
	u254()
	u255()
	u256()
	u257()
	u258()
	u259()
	u260()
	u261()
	u262()
	u263()
	u264()
	u265()
	u266()
	u267()
	u268()
	u269()
	u270()
	u271()
	u272()
	u273()
	u274()
	u275()
	u276()
	u277()
	u278()
	u279()
	u280()
	u281()
	u282()
	u283()
	u284()
	u285()
	u286()
	u287()
	u288()
	u289()
	u290()
	u291()
	u292()
	u293()
	u294()
	u295()
	u296()
	u297()
	u298()
	u299()
	u300()
	u301()
	u302()
	u303()
	u304()
	u305()
	u306()
	u307()
	u308()
	u309()
	u310()
	u311()
	u312()
	u313()
	u314()
	u315()
	u316()
	u317()
	u318()
	u319()
	u320()
	u321()
	u322()
	u323()
	u324()
	u325()
	u326()
	u327()
	u328()
	u329()
	u330()
	u331()
	u332()
	u333()
	u334()
	u335()
	u336()
	u337()
	u338()
	u339()
	u340()
	u341()
	u342()
	u343()
	u344()
	u345()
	u346()
	u347()
	u348()
	u349()
	u350()
	u351()
	u352()
	u353()
	u354()
	u355()
	u356()
	u357()
	u358()
	u359()
	u360()
	u361()
	u362()
	u363()
	u364()
	u365()
	u366()
	u367()
	u368()
	u369()
	u370()
	u371()
	u372()
	u373()
	u374()
	u375()
	u376()
	u377()
	u378()
	u379()
	u380()
	u381()
	u382()
	u383()
	u384()
	u385()
	u386()
	u387()
	u388()
	u389()
	u390()
	u391()
	u392()
	u393()
	u394()
	u395()
	u396()
	u397()
	u398()
	u399()
	u400()
	u401()
	u402()
	u403()
	u404()
	u405()
	u406()
	u407()
	u408()
	u409()
	u410()
	u411()
	u412()
	u413()
	u414()
	u415()
	u416()
	u417()
	u418()
	u419()
	u420()
	u421()
	u422()
	u423()
	u424()
	u425()
	u426()
	u427()
	u428()
	u429()
	u430()
	u431()
	u432()
	u433()
	u434()
	u435()
	u436()
	u437()
	u438()
	u439()
	u440()
	u441()
	u442()
	u443()
	u444()
	u445()
	u446()
	u447()
	u448()
	u449()
	u450()
	u451()
	u452()
	u453()
	u454()
	u455()
	u456()
	u457()
	u458()
	u459()
	u460()
	u461()
	u462()
	u463()
	u464()
	u465()
	u466()
	u467()
	u468()
	u469()
	u470()
	u471()
	u472()
	u473()
	u474()
	u475()
	u476()
	u477()
	u478()
	u479()
	u480()
	u481()
	u482()
	u483()
	u484()
	u485()
	u486()
	u487()
	u488()
	u489()
	u490()
	u491()
	u492()
	u493()
	u494()
	u495()
	u496()
	u497()
	u498()
	u499()
	u500()
	u501()
	u502()
	u503()
	u504()
	u505()
	u506()
	u507()
	u508()
	u509()
	u510()
	u511()
	u512()
	u513()
	u514()
	u515()
	u516()
	u517()
	u518()
	u519()
	u520()
	u521()
	u522()
	u523()
	u524()
	u525()
	u526()
	u527()
	u528()
	u529()
	u530()
	u531()
	u532()
	u533()
	u534()
	u535()
	u536()
	u537()
	u538()
	u539()
	u540()
	u541()
	u542()
	u543()
	u544()
	u545()
	u546()
	u547()
	u548()
	u549()
	u550()
	u551()
	u552()
	u553()
	u554()
	u555()
	u556()
	u557()
	u558()
	u559()
	u560()
	u561()
	u562()
	u563()
	u564()
	u565()
	u566()
	u567()
	u568()
	u569()
	u570()
	u571()
	u572()
	u573()
	u574()
	u575()
	u576()
	u577()
	u578()
	u579()
	u580()
	u581()
	u582()
	u583()
	u584()
	u585()
	u586()
	u587()
	u588()
	u589()
	u590()
	u591()
	u592()
	u593()
	u594()
	u595()
	u596()
	u597()
	u598()
	u599()
	u600()
	u601()
	u602()
	u603()
	u604()
	u605()
	u606()
	u607()
	u608()
	u609()
	u610()
	u611()
	u612()
	u613()
	u614()
	u615()
	u616()
	u617()
	u618()
	u619()
	u620()
	u621()
	u622()
	u623()
	u624()
	u625()
	u626()
	u627()
	u628()
	u629()
	u630()
	u631()
	u632()
	u633()
	u634()
	u635()
	u636()
	u637()
	u638()
	u639()
	u640()
	u641()
	u642()
	u643()
	u644()
	u645()
	u646()
	u647()
	u648()
	u649()
	u650()
	u651()
	u652()
	u653()
	u654()
	u655()
	u656()
	u657()
	u658()
	u659()
	u660()
	u661()
	u662()
	u663()
	u664()
	u665()
	u666()
	u667()
	u668()
	u669()
	u670()
	u671()
	u672()
	u673()
	u674()
	u675()
	u676()
	u677()
	u678()
	u679()
	u680()
	u681()
	u682()
	u683()
	u684()
	u685()
	u686()
	u687()
	u688()
	u689()
	u690()
	u691()
	u692()
	u693()
	u694()
	u695()
	u696()
	u697()
	u698()
	u699()
	u700()
	u701()
	u702()
	u703()
	u704()
	u705()
	u706()
	u707()
	u708()
	u709()
	u710()
	u711()
	u712()
	u713()
	u714()
	u715()
	u716()
	u717()
	u718()
	u719()
	u720()
	u721()
	u722()
	u723()
	u724()
	u725()
	u726()
	u727()
	u728()
	u729()
	u730()
	u731()
	u732()
	u733()
	u734()
	u735()
	u736()
	u737()
	u738()
	u739()
	u740()
	u741()
	u742()
	u743()
	u744()
	u745()
	u746()
	u747()
	u748()
	u749()
	u750()
	u751()
	u752()
	u753()
	u754()
	u755()
	u756()
	u757()
	u758()
	u759()
	u760()
	u761()
	u762()
	u763()
	u764()
	u765()
	u766()
	u767()
	u768()
	u769()
	u770()
	u771()
	u772()
	u773()
	u774()
	u775()
	u776()
	u777()
	u778()
	u779()
	u780()
	u781()
	u782()
	u783()
	u784()
	u785()
	u786()
	u787()
	u788()
	u789()
	u790()
	u791()
	u792()
	u793()
	u794()
	u795()
	u796()
	u797()
	u798()
	u799()
	u800()
	u801()
	u802()
	u803()
	u804()
	u805()
	u806()
	u807()
	u808()
	u809()
	u810()
	u811()
	u812()
	u813()
	u814()
	u815()
	u816()
	u817()
	u818()
	u819()
	u820()
	u821()
	u822()
	u823()
	u824()
	u825()
	u826()
	u827()
	u828()
	u829()
	u830()
	u831()
	u832()
	u833()
	u834()
	u835()
	u836()
	u837()
	u838()
	u839()
	u840()
	u841()
	u842()
	u843()
	u844()
	u845()
	u846()
	u847()
	u848()
	u849()
	u850()
	u851()
	u852()
	u853()
	u854()
	u855()
	u856()
	u857()
	u858()
	u859()
	u860()
	u861()
	u862()
	u863()
	u864()
	u865()
	u866()
	u867()
	u868()
	u869()
	u870()
	u871()
	u872()
	u873()
	u874()
	u875()
	u876()
	u877()
	u878()
	u879()
	u880()
	u881()
	u882()
	u883()
	u884()
	u885()
	u886()
	u887()
	u888()
	u889()
	u890()
	u891()
	u892()
	u893()
	u894()
	u895()
	u896()
	u897()
	u898()
	u899()
	u900()
	u901()
	u902()
	u903()
	u904()
	u905()
	u906()
	u907()
	u908()
	u909()
	u910()
	u911()
	u912()
	u913()
	u914()
	u915()
	u916()
	u917()
	u918()
	u919()
	u920()
	u921()
	u922()
	u923()
	u924()
	u925()
	u926()
	u927()
	u928()
	u929()
	u930()
	u931()
	u932()
	u933()
	u934()
	u935()
	u936()
	u937()
	u938()
	u939()
	u940()
	u941()
	u942()
	u943()
	u944()
	u945()
	u946()
	u947()
	u948()
	u949()
	u950()
	u951()
	u952()
	u953()
	u954()
	u955()
	u956()
	u957()
	u958()
	u959()
	u960()
	u961()
	u962()
	u963()
	u964()
	u965()
	u966()
	u967()
	u968()
	u969()
	u970()
	u971()
	u972()
	u973()
	u974()
	u975()
	u976()
	u977()
	u978()
	u979()
	u980()
	u981()
	u982()
	u983()
	u984()
	u985()
	u986()
	u987()
	u988()
	u989()
	u990()
	u991()
	u992()
	u993()
	u994()
	u995()
	u996()
	u997()
	u998()
	u999()
	u1000()
	u1001()
	u1002()
	u1003()
	u1004()
	u1005()
	u1006()
	u1007()
	u1008()
	u1009()
	u1010()
	u1011()
	u1012()
	u1013()
	u1014()
	u1015()
	u1016()
	u1017()
	u1018()
	u1019()
	u1020()
	u1021()
	u1022()
	u1023()
	u1024()
	u1025()
	u1026()
	u1027()
	u1028()
	u1029()
	u1030()
	u1031()
	u1032()
	u1033()
	u1034()
	u1035()
	u1036()
	u1037()
	u1038()
	u1039()
	u1040()
	u1041()
	u1042()
	u1043()
	u1044()
	u1045()
	u1046()
	u1047()
	u1048()
	u1049()
	u1050()
	u1051()
	u1052()
	u1053()
	u1054()
	u1055()
	u1056()
	u1057()
	u1058()
	u1059()
	u1060()
	u1061()
	u1062()
	u1063()
	u1064()
	u1065()
	u1066()
	u1067()
	u1068()
	u1069()
	u1070()
	u1071()
	u1072()
	u1073()
	u1074()
	u1075()
	u1076()
	u1077()
	u1078()
	u1079()
	u1080()
	u1081()
	u1082()
	u1083()
	u1084()
	u1085()
	u1086()
	u1087()
	u1088()
	u1089()
	u1090()
	u1091()
	u1092()
	u1093()
	u1094()
	u1095()
	u1096()
	u1097()
	u1098()
	u1099()
	u1100()
	u1101()
	u1102()
	u1103()
	u1104()
	u1105()
	u1106()
	u1107()
	u1108()
	u1109()
	u1110()
	u1111()
	u1112()
	u1113()
	u1114()
	u1115()
	u1116()
	u1117()
	u1118()
	u1119()
	u1120()
	u1121()
	u1122()
	u1123()
	u1124()
	u1125()
	u1126()
	u1127()
	u1128()
	u1129()
	u1130()
	u1131()
	u1132()
	u1133()
	u1134()
	u1135()
	u1136()
	u1137()
	u1138()
	u1139()
	u1140()
	u1141()
	u1142()
	u1143()
	u1144()
	u1145()
	u1146()
}
