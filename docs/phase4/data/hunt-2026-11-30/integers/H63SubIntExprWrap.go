package main

import "fmt"

func main() {
	var a, b byte = 200, 100
	fmt.Println(a+b, a*b, b-a, -a, ^a, a<<1, a+b > 250)
	fmt.Printf("%T %T %T\n", a+b, ^a, -a)
	var c, d int8 = 100, 100
	fmt.Println(c+d, c*d, -(-128+c-c-0), ^c, c<<1)
	var u uint16 = 0x1234
	fmt.Println(u<<8, u*u, u+0xFFFF, ^u)
	var i32 int32 = 1 << 30
	fmt.Println(i32*4, i32+i32+i32, i32*4 == 0)
	var u32 uint32 = 4000000000
	fmt.Println(u32+u32, u32*3/3)
	x := a + b
	y := int(a) + int(b)
	fmt.Println(x, y, int(a+b))
	fmt.Println((a + b) / 2)
}
