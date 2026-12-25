package main

import (
	"fmt"

	"fa3/lib"
)

type MyKey lib.Key
type own [3]int
type MyOwn own

func main() {
	var v MyKey
	var u [4]byte
	fmt.Println(v == u)
	fmt.Println(u == v)
	var mo MyOwn
	var o own
	var n [3]int
	fmt.Println(mo == n)
	fmt.Println(n == mo)
	fmt.Println(o == n)
	var lk lib.Key
	fmt.Println(lk == u)
	fmt.Println(v == [4]byte{1})
	fmt.Println(v != u, u != v)
	fmt.Println(v == MyKey(lk), lib.Key(v) == lk)
}
