package main

import "fmt"

type arr [5]int

func main() {
	a := [5]int{1, 2, 3, 4, 5}
	p := &a
	s := a[:]
	d := &arr{1, 2, 3, 4, 5}
	var i64 int64 = 2
	var u64 uint64 = 3
	var u32 uint32 = 1
	var up uintptr = 4
	fmt.Println(p[i64], p[u64], p[u32], p[up])
	fmt.Println(a[i64], a[u64], s[i64], s[u64], "hello"[i64])
	fmt.Println(d[i64], d[u64])
	p[i64] = 7
	p[u64]++
	p[up] += 2
	d[i64] = 9
	q := &p[i64]
	*q = 8
	fmt.Println(a, *d, p[i64:], p[:u64])
}
