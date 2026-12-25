package main

import "fmt"

type U8 uint8
type I8 int8
type U16 uint16
type I16 int16
type U32 uint32
type I32 int32
type I64 int64
type U64 uint64
type F32 float32
type F64 float64
type N int
type UP uintptr

const small = 7

func two[T any](a, b T) T    { return b }
func vari[T any](v ...T) []T { return v }

func main() {
	fmt.Printf("U8 a %T %v\n", two(U8(5), 1+2), two(U8(5), 1+2))
	{
		x := two(U8(5), 100+20)
		x += 100
		fmt.Println("U8 b", x)
	}
	{
		var a any = two(U8(5), 1+2)
		_, ok := a.(U8)
		fmt.Println("U8 c", ok)
	}
	fmt.Printf("U8 d %T %T %T\n", two(U8(5), 3), two(U8(5), small*2), two(U8(5), 'a'-'a'))
	fmt.Printf("U8 e %T %T\n", vari(U8(5), 1+2), vari(U8(5), 1, 2))
	fmt.Printf("U8 f %T %T\n", two(U8(5), small), two(1+2, U8(5)))
	fmt.Printf("I8 a %T %v\n", two(I8(5), 1+2), two(I8(5), 1+2))
	{
		x := two(I8(5), 100+20)
		x += 100
		fmt.Println("I8 b", x)
	}
	{
		var a any = two(I8(5), 1+2)
		_, ok := a.(I8)
		fmt.Println("I8 c", ok)
	}
	fmt.Printf("I8 d %T %T %T\n", two(I8(5), 3), two(I8(5), small*2), two(I8(5), 'a'-'a'))
	fmt.Printf("I8 e %T %T\n", vari(I8(5), 1+2), vari(I8(5), 1, 2))
	fmt.Printf("I8 f %T %T\n", two(I8(5), small), two(1+2, I8(5)))
	fmt.Printf("U16 a %T %v\n", two(U16(5), 1+2), two(U16(5), 1+2))
	{
		x := two(U16(5), 100+20)
		x += 100
		fmt.Println("U16 b", x)
	}
	{
		var a any = two(U16(5), 1+2)
		_, ok := a.(U16)
		fmt.Println("U16 c", ok)
	}
	fmt.Printf("U16 d %T %T %T\n", two(U16(5), 3), two(U16(5), small*2), two(U16(5), 'a'-'a'))
	fmt.Printf("U16 e %T %T\n", vari(U16(5), 1+2), vari(U16(5), 1, 2))
	fmt.Printf("U16 f %T %T\n", two(U16(5), small), two(1+2, U16(5)))
	fmt.Printf("I16 a %T %v\n", two(I16(5), 1+2), two(I16(5), 1+2))
	{
		x := two(I16(5), 100+20)
		x += 100
		fmt.Println("I16 b", x)
	}
	{
		var a any = two(I16(5), 1+2)
		_, ok := a.(I16)
		fmt.Println("I16 c", ok)
	}
	fmt.Printf("I16 d %T %T %T\n", two(I16(5), 3), two(I16(5), small*2), two(I16(5), 'a'-'a'))
	fmt.Printf("I16 e %T %T\n", vari(I16(5), 1+2), vari(I16(5), 1, 2))
	fmt.Printf("I16 f %T %T\n", two(I16(5), small), two(1+2, I16(5)))
	fmt.Printf("I64 a %T %v\n", two(I64(5), 1+2), two(I64(5), 1+2))
	{
		x := two(I64(5), 100+20)
		x += 100
		fmt.Println("I64 b", x)
	}
	{
		var a any = two(I64(5), 1+2)
		_, ok := a.(I64)
		fmt.Println("I64 c", ok)
	}
	fmt.Printf("I64 d %T %T %T\n", two(I64(5), 3), two(I64(5), small*2), two(I64(5), 'a'-'a'))
	fmt.Printf("I64 e %T %T\n", vari(I64(5), 1+2), vari(I64(5), 1, 2))
	fmt.Printf("I64 f %T %T\n", two(I64(5), small), two(1+2, I64(5)))
	fmt.Printf("N a %T %v\n", two(N(5), 1+2), two(N(5), 1+2))
	{
		x := two(N(5), 100+20)
		x += 100
		fmt.Println("N b", x)
	}
	{
		var a any = two(N(5), 1+2)
		_, ok := a.(N)
		fmt.Println("N c", ok)
	}
	fmt.Printf("N d %T %T %T\n", two(N(5), 3), two(N(5), small*2), two(N(5), 'a'-'a'))
	fmt.Printf("N e %T %T\n", vari(N(5), 1+2), vari(N(5), 1, 2))
	fmt.Printf("N f %T %T\n", two(N(5), small), two(1+2, N(5)))
	fmt.Printf("uint8 a %T %v\n", two(uint8(5), 1+2), two(uint8(5), 1+2))
	{
		x := two(uint8(5), 100+20)
		x += 100
		fmt.Println("uint8 b", x)
	}
	{
		var a any = two(uint8(5), 1+2)
		_, ok := a.(uint8)
		fmt.Println("uint8 c", ok)
	}
	fmt.Printf("uint8 d %T %T %T\n", two(uint8(5), 3), two(uint8(5), small*2), two(uint8(5), 'a'-'a'))
	fmt.Printf("uint8 e %T %T\n", vari(uint8(5), 1+2), vari(uint8(5), 1, 2))
	fmt.Printf("uint8 f %T %T\n", two(uint8(5), small), two(1+2, uint8(5)))
	fmt.Printf("int16 a %T %v\n", two(int16(5), 1+2), two(int16(5), 1+2))
	{
		x := two(int16(5), 100+20)
		x += 100
		fmt.Println("int16 b", x)
	}
	{
		var a any = two(int16(5), 1+2)
		_, ok := a.(int16)
		fmt.Println("int16 c", ok)
	}
	fmt.Printf("int16 d %T %T %T\n", two(int16(5), 3), two(int16(5), small*2), two(int16(5), 'a'-'a'))
	fmt.Printf("int16 e %T %T\n", vari(int16(5), 1+2), vari(int16(5), 1, 2))
	fmt.Printf("int16 f %T %T\n", two(int16(5), small), two(1+2, int16(5)))
	fmt.Printf("float32 a %T %v\n", two(float32(5), 1+2), two(float32(5), 1+2))
	{
		x := two(float32(5), 100+20)
		x += 100
		fmt.Println("float32 b", x)
	}
	{
		var a any = two(float32(5), 1+2)
		_, ok := a.(float32)
		fmt.Println("float32 c", ok)
	}
	fmt.Printf("float32 d %T %T %T\n", two(float32(5), 3), two(float32(5), small*2), two(float32(5), 'a'-'a'))
	fmt.Printf("float32 e %T %T\n", vari(float32(5), 1+2), vari(float32(5), 1, 2))
	fmt.Printf("float32 f %T %T\n", two(float32(5), small), two(1+2, float32(5)))
}
