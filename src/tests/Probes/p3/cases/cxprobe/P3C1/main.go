package main

import "fmt"

type Name string

type Small uint8

const bb byte = 200
const nm Name = "nm"
const u8 uint8 = 3
const sm Small = 7
const f32 float32 = 1.5

func gen[T any](v T) string { return fmt.Sprintf("%T %v", v, v) }

func show(tag string, v any) { fmt.Printf("%s %T %v\n", tag, v, v) }

func rec(f func()) (r any) {
	defer func() { r = recover() }()
	f()
	return
}

func main() {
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
	fmt.Println("b1", (1<<100)>>98, (1<<64)>>60, (1<<64)%1000, (1<<65-1)&0xff)
}
