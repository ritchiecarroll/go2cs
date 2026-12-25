package main

import "fmt"

const c = 3
const big = 1 << 40

func main() {
	var is []int
	is = append(is, 1+2)
	is = append(is, c+1)
	is = append(is, big)
	is = append(is, 'a'+1)
	fmt.Println(is)
	var i64 []int64
	i64 = append(i64, 1+2)
	i64 = append(i64, big+1)
	i64 = append(i64, c)
	fmt.Println(i64)
	var f32 []float32
	f32 = append(f32, 1+2)
	f32 = append(f32, 1.5*2)
	f32 = append(f32, c)
	fmt.Println(f32)
	var f64 []float64
	f64 = append(f64, 1+2)
	f64 = append(f64, 1/2)
	f64 = append(f64, 1/2.0)
	f64 = append(f64, c)
	fmt.Println(f64)
	var rs []rune
	rs = append(rs, 'a'+1)
	rs = append(rs, 1+2)
	fmt.Println(rs)
	var i32 []int32
	i32 = append(i32, 1+2, c)
	fmt.Println(i32)
	fmt.Printf("%T %T %T %T %T\n", is, i64, f32, f64, rs)
}
