package main

import "fmt"

const c = 3
const big = 1 << 40

type Ints []int
type I64s []int64
type U64s []uint64
type F64s []float64
type I32s []int32
type U8s []uint8

func main() {
	var is []int
	is = append(is, 1<<40)
	is = append(is, 1<<40+1)
	is = append(is, 1<<32>>1)
	is = append(is, 1<<31)
	is = append(is, big/2+1)
	fmt.Println(is)
	var ints Ints
	ints = append(ints, 1<<40)
	ints = append(ints, 1<<40+1)
	ints = append(ints, 1<<32>>1)
	ints = append(ints, 1<<31, 1<<4, 5%3, 7/2)
	ints = append(ints, big/2+1, c/2, c*c)
	fmt.Println(ints)
	var i64 I64s
	i64 = append(i64, 1<<40>>30+1)
	i64 = append(i64, 1<<40, 1+2, -1<<63)
	i64 = append(i64, c, big, big>>38, 'a')
	fmt.Println(i64)
	var u64 U64s
	u64 = append(u64, 1<<40>>30+1)
	u64 = append(u64, 1<<63+1, 1<<64-1)
	u64 = append(u64, 0xFFFFFFFF, 0xFFFFFFFF+1, 1<<31, 1<<31+1)
	fmt.Println(u64)
	var u64b []uint64
	u64b = append(u64b, 1<<40>>30+1)
	u64b = append(u64b, 1<<31+1, 1<<32-1)
	fmt.Println(u64b)
	var fs F64s
	fs = append(fs, 1<<3)
	fs = append(fs, 'a'+1)
	fs = append(fs, 1/2, c/2, c/2.0, 7/2, 7/2.0, 1+2)
	fmt.Println(fs)
	var fsb []float64
	fsb = append(fsb, 1<<3, 'a'+1, c/2, 7/2)
	fmt.Println(fsb)
	var i32 I32s
	i32 = append(i32, 'a'+1, 1+2, c, 1<<30, 'a')
	fmt.Println(i32)
	var u8 U8s
	u8 = append(u8, 'a'+1, 1+2, c, 1<<7, 255, 0x7f+0x80)
	fmt.Println(u8)
}
