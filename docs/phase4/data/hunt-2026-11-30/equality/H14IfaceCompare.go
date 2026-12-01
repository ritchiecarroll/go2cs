package main

import "fmt"

type T struct{ X int }
type U struct{ X int }
type MyInt int

func main() {
	var a, b any = 1, 1
	fmt.Println(a == b)
	b = int64(1)
	fmt.Println(a == b)
	b = MyInt(1)
	fmt.Println(a == b)
	fmt.Println(any(T{1}) == any(T{1}), any(T{1}) == any(U{1}))
	var p *T
	var i any = p
	fmt.Println(i == nil, i == (*T)(nil), p == nil)
	var e error
	fmt.Println(e == nil)
	fmt.Println(any("s") == any("s"), any(1.0) == any(1))
	var x any = 3
	fmt.Println(x == 3, x == 3.0)
	t1, t2 := &T{1}, &T{1}
	fmt.Println(any(t1) == any(t2), any(t1) == any(t1))
}
