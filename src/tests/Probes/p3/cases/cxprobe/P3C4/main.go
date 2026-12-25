package main

import (
	"errors"
	"fmt"
	"os"
)

type Name string

type Small uint8

type M uint32

type D int64

type S8 int8

const bb byte = 200
const nm Name = "nm"
const us = "u"
const u8 uint8 = 3
const i8 int8 = -3
const sm Small = 7
const big = 1 << 100

type Box[T any] struct{ v T }

func (b *Box[T]) Set(v T) { b.v = v }

func gen[T any](v T) string { return fmt.Sprintf("%T %v", v, v) }

func genv[T any](vs ...T) string { return fmt.Sprintf("%T %v", vs[0], vs) }

func id[T any](v T) T { return v }

func show(tag string, v any) { fmt.Printf("%s %T %v\n", tag, v, v) }

func takeName(n Name) string { return string(n) }

func takeU8(vs ...uint8) int { return len(vs) }

func two() (any, error) { return u8 + 1, nil }

type stringer interface{ String() string }

func (n Name) String() string { return "N:" + string(n) }

func main() {
	// named string constants
	show("e1", nm+"x"+"y")
	show("e2", "x"+nm)
	show("e3", Name("a")+"b")
	const ln Name = "l"
	show("e4", ln+"x")
	show("e5", nm+us)
	n := Name("n")
	show("e6", nm+"x"+n)
	fmt.Println("e7", nm+"x" == n, n == nm+"x", takeName(nm+"x"), string(nm+"x"), len(nm+"x"), []byte(nm+"x"))
	mk := map[Name]int{nm + "x": 1}
	fmt.Println("e8", mk[nm+"x"], mk)
	switch n {
	case nm + "x":
		fmt.Println("e9 hit")
	default:
		fmt.Println("e9 miss")
	}
	var st stringer = nm + "s"
	fmt.Println("e10", st.String(), gen(nm+"g"+"h"))
	sl := []any{nm + "x", "p" + "q", nm}
	fmt.Printf("e11 %T %T %T\n", sl[0], sl[1], sl[2])
	fmt.Println("e12", fmt.Sprint(nm+"x"), fmt.Sprintf("%v|%T", nm+"x", nm+"x"), errors.New(string(nm+"e")))
	var ia any = nm + "i"
	_, isName := ia.(Name)
	fmt.Println("e13", isName, ia == any(Name("nmi")), ia == nm+"i")
	// narrow constants in more slots
	a, b := u8+1, i8-1
	show("f1", a)
	show("f2", b)
	fmt.Println("f3", takeU8(u8+1, bb-1), genv(u8+1, u8+2), gen(id(u8+1)))
	var bx Box[any]
	bx.Set(u8 + 1)
	show("f4", bx.v)
	var b8 Box[uint8]
	b8.Set(u8 + 1)
	show("f5", b8.v)
	r, _ := two()
	show("f6", r)
	arr := [...]any{u8 + 1: "x"}
	fmt.Println("f7", len(arr))
	for i := range u8 + 1 {
		if i == 3 {
			show("f8", i)
		}
	}
	fmt.Fprintln(os.Stdout, "f9", u8+1, i8*2)
	fn := show
	fn("f11", u8+1)
	var nested = map[string][]any{"k": {u8 + 1, i8 - 1}}
	fmt.Printf("f12 %T %T\n", nested["k"][0], nested["k"][1])
	type pt struct {
		a any
		b []any
	}
	p := pt{a: i8 + 1, b: []any{bb + 1}}
	fmt.Printf("f13 %T %T\n", p.a, p.b[0])
	var x8 uint8 = 4
	fmt.Println("f14", x8 == u8+1, any(x8) == any(u8+1), x8+(u8+1), x8<<(u8+1), []int{1, 2, 3, 4, 5}[u8+1])
	var sx Small = sm + 1
	show("f15", sx)
	show("f16", S8(i8)+1)
	show("f17", uint8(1)<<3|u8)
	show("f18", ^u8&0xf)
	show("f19", u8+1 > 3)
	var pe *any = new(any)
	*pe = -i8
	show("f20", *pe)
	// values past 64 bits in more targets
	var m M = (1 << 64) >> 40
	var d D = -(1 << 63)
	var f32 float32 = (1 << 70) >> 68
	var r32 rune = (1 << 70) >> 68
	var s8 int8 = (1 << 100) >> 98
	var q16 uint16 = (1 << 100) >> 90
	var sn S8 = (1 << 100) >> 98
	fmt.Println("g1", m, d, f32, r32, s8, q16, sn)
	var buf [(1 << 100) >> 98]int
	xs := []int{1, 2, 3, 4, 5}
	fmt.Println("g2", len(buf), xs[(1<<70)>>69], 1<<((1<<70)>>68), x8&((1<<64-1)>>60))
	var v32 uint32 = 0xff
	var vi = 7
	fmt.Println("g3", v32&((1<<64)>>40-1), vi+(1<<100)>>98, vi == (1<<70)>>68, float64(vi)+(1<<70)>>68)
	show("g4", (1<<100)>>98)
	show("g5", int8((1<<100)>>98))
	show("g6", big>>98)
	var u32 uint32 = 4000000000 + 4000000000 - 4000000000
	var u32b uint32 = 0xffffffff + 1 - 1
	var i64 int64 = 0x7fffffff + 1 - 1
	var u8v uint8 = 200 + 100 - 250
	fmt.Println("g7", u32, u32b, i64, u8v, 0x7fffffff+1-1, 0xffffffff-1, uint64(0xffffffff*0xffffffff))
	var w64 uint64 = 5 - 10 + 20
	var keep uint64 = 0xffffffff - 1
	var keep2 uint64 = 1<<32 - 1
	var neg int64 = -(1 << 40)
	fmt.Println("g8", w64, keep, keep2, neg, -(1 << 62), -1<<63, 1.0<<3, -2.0<<2, 2e3<<1, 1<<3.0)
	var sh uint = 3
	var ish int = 1.0 << sh
	fmt.Println("g9", ish, uint8(1.0)<<sh)
	switch vi {
	case (1 << 70) >> 68:
		fmt.Println("g10 hit")
	case 7:
		fmt.Println("g10 seven")
	}
	const lc = (1 << 64) >> 62
	var tb = [...]int64{(1 << 64) >> 62, -(1 << 63), lc}
	fmt.Println("g11", tb, complex(float64((1<<70)>>68), 0))
}
