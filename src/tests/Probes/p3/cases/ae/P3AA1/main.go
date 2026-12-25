package main

import "fmt"

const c = 3
const big = 1 << 40

func main() {
	var bs []byte
	bs = append(bs, 'a'+1)
	bs = append(bs, 1+2)
	bs = append(bs, c+1)
	bs = append(bs, 1<<3)
	bs = append(bs, ('b'))
	bs = append(bs, -(-5))
	bs = append(bs, 0x80|0x40)
	bs = append(bs, c, 'z', 7)
	bs = append(bs, big>>38)
	bs = append(bs, 2.5*2)
	fmt.Println(bs)
	var i8 []int8
	i8 = append(i8, -1+2)
	i8 = append(i8, c-5)
	i8 = append(i8, 1<<6)
	i8 = append(i8, -128, 127)
	fmt.Println(i8)
	var u16 []uint16
	u16 = append(u16, 1<<15)
	u16 = append(u16, 0xFFFF)
	u16 = append(u16, c*1000)
	u16 = append(u16, 'a'+1)
	fmt.Println(u16)
	var i16 []int16
	i16 = append(i16, -32768)
	i16 = append(i16, 1<<14+1)
	fmt.Println(i16)
	fmt.Printf("%T %T %T %T\n", bs, i8, u16, i16)
}
