// A constant expression of a narrow integer type, or of a named string type, keeps its Go type where
// Go hands the value over with its type: an interface slot, a type parameter, a panic value. C# computes
// narrow arithmetic in int and concatenates named strings as string, so the converter casts the
// expression there. A typed destination needs no cast and keeps the Go text.
package main

import (
	"errors"
	"fmt"
	"os"
)

type Name string

type Small uint8

type S8 int8

const bb byte = 200
const nm Name = "nm"
const us = "u"
const u8 uint8 = 3
const i8 int8 = -3
const sm Small = 7
const f32 float32 = 1.5

type Box[T any] struct{ v T }

func (b *Box[T]) Set(v T) { b.v = v }

func gen[T any](v T) string { return fmt.Sprintf("%T %v", v, v) }

func genv[T any](vs ...T) string { return fmt.Sprintf("%T %v", vs[0], vs) }

func id[T any](v T) T { return v }

func show(tag string, v any) { fmt.Printf("%s %T %v\n", tag, v, v) }

func takeName(n Name) string { return string(n) }

func takeU8(vs ...uint8) int { return len(vs) }

func two() (any, error) { return u8 + 1, nil }

func rec(f func()) (r any) {
	defer func() { r = recover() }()
	f()
	return
}

func main() {
	narrowIntegers()
	namedStrings()
	moreSlots()
}

func narrowIntegers() {
	show("a1", any(uint8(3)+1))
	fmt.Println("a2", gen(uint16(1)+1))
	show("a3", rec(func() { panic(bb + 1) }))
	show("a4", any(nm+"x"))
	show("a5", u8+1)
	show("a6", u8*2)
	var i interface{} = int8(1) << 3
	show("a7", i)
	show("a8", uint8(250)+5)
	show("a9", f32+1)
	show("a10", -int16(5))
	show("a11", ^uint8(1))
	show("a12", int64(1)+2)
	show("a13", uint(1)+2)
	show("a14", uintptr(4)*2)
	show("a15", rune('a')+1)
	show("a16", byte('a')+1)
	show("a17", sm+1)
	show("a18", sm<<1)
	show("a19", bb-u8)
	show("a20", uint32(1)<<31)
	show("a21", int32(7)/2)
	show("a22", uint16(7)%4)
	show("a23", u8&1)
	show("a24", u8|8)
	show("a25", u8^1)
	show("a26", u8&^1)
	show("a27", bb>>1)
	show("a28", float32(3)/2)
	show("a29", complex64(1)+2)
	show("a30", nm+nm)
	fmt.Println("a31", gen(u8+1), gen(sm+1), gen(nm+"y"))
	var e interface{} = bb + 1
	_, isByte := e.(byte)
	fmt.Println("a32", isByte)
	m := map[any]int{u8 + 1: 1}
	fmt.Println("a33", m[uint8(4)], m[int32(4)])
	s := []any{u8 + 1, bb + 1, sm + 1}
	fmt.Printf("a34 %T %T %T\n", s[0], s[1], s[2])
	fmt.Printf("a35 %T %v\n", u8+1, u8+1)
	x := u8 + 1
	show("a36", x)
}

func namedStrings() {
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
	fmt.Println("e10", gen(nm+"g"+"h"))
	sl := []any{nm + "x", "p" + "q", nm}
	fmt.Printf("e11 %T %T %T\n", sl[0], sl[1], sl[2])
	fmt.Println("e12", fmt.Sprint(nm+"x"), fmt.Sprintf("%v|%T", nm+"x", nm+"x"), errors.New(string(nm+"e")))
	var ia any = nm + "i"
	_, isName := ia.(Name)
	fmt.Println("e13", isName, ia == any(Name("nmi")), ia == nm+"i")
	// A raw string that spans lines, or a string holding a raw byte, beside the named constant: still a Name
	// in a type slot. The cast such a literal takes beside a defined string type also reaches `+=` on a
	// field, an element, a map entry and through a pointer.
	fmt.Printf("e14 %T %q\n", any(nm+`
r`), nm+`
r`)
	fmt.Printf("e15 %T %d %q\n", any(nm+"\xff"), len(nm+"\xff"), gen(nm+`
g`))
	type holder struct{ f Name }
	h := holder{f: "h"}
	h.f += `
a`
	arr := []Name{"e"}
	arr[0] += `
b`
	mp := map[string]Name{"k": "m"}
	mp["k"] += `
c`
	p := &h.f
	*p += `
d`
	fmt.Printf("e16 %q %q %q %q\n", h.f, arr[0], mp["k"], *p)
	var ir any = nm + `
i`
	_, isRawName := ir.(Name)
	fmt.Println("e17", isRawName, len(nm+`
x`+"y"), nm+`
q` == Name("nm\nq"))
}

func moreSlots() {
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
}
