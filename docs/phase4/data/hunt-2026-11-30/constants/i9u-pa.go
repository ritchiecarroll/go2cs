package main

import "fmt"

const big = 1 << 62

const m = 0xc6a4a7935bd1e995

const prime = 1099511628211

const bias = 1023

type Num int64

//go:noinline
func typed(x int64, u uint64, n Num, s int) {
	a := (x + big) / 3
	b := (x+big)/3 > 0
	c := (x + big + big) >> 1
	d := (u * prime) >> 33
	e := (u*prime)%1000 == 7
	f := (n + big) / 3
	g := (x*big)/2 < 0
	h := -(x + big) / 3
	fmt.Println(a, b, c, d, e, f, g, h)
	fmt.Println((x+big)/3, (u*prime)>>33, (u+m)/3, (u+m)%7, (u-1)/big)
	if (x+big)/3 < 0 {
		fmt.Println("wrapped")
	}
	if x+big < 0 {
		fmt.Println("wrapped sum")
	}
	if x+big+big < 0 {
		fmt.Println("wrapped sum 2")
	}
	if u+m < m {
		fmt.Println("wrapped unsigned sum")
	}
	if u*prime > u {
		fmt.Println("product above")
	}
}

//go:noinline
func shifts(s int, x int64, u uint64) {
	a := (big - 1) << s
	b := ((big - 1) << s) / 3
	c := ((big - 1) << s) > 0
	d := ((big - 1) << s) >> 1
	e := uint64((big-1)<<s) >> 1
	f := int64((bias+1)<<s) / 3
	fmt.Println(a, b, c, d, e, f)
	fmt.Println((big-1)<<s, ((big-1)<<s)/3, ((big-1)<<s) > 0, (bias+1)<<s)
	var i interface{} = (bias + 1) << s
	fmt.Println(i)
	if (bias+1)<<s < 0 {
		fmt.Println("shift wrapped")
	}
	if x < (bias+1)<<s {
		fmt.Println("x below")
	}
	if u < (bias+1)<<s {
		fmt.Println("u below")
	}
	var w uint64 = (bias + 1) << s
	var v int64 = (bias + 1) << s
	fmt.Println(w, v, w>>1, v>>1, (bias+1)<<s>>1)
	arr := []int{1, 2, 3}
	fmt.Println(arr[(bias+1)<<s>>63&1])
}

func main() {
	typed(big, 1<<63+5, big, 1)
	typed(-big, 3, -big, 1)
	shifts(1, 5, 7)
	shifts(53, 5, 7)
}
