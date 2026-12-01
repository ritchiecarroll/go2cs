package main

import "fmt"

func main() {
	var fib func(int) int
	fib = func(n int) int {
		if n < 2 {
			return n
		}
		return fib(n-1) + fib(n-2)
	}
	fmt.Println(fib(15))
	g := fib
	fib = func(n int) int { return -1 }
	fmt.Println(g(5))
	makeAcc := func() (func(int), func() int) {
		total := 0
		return func(d int) { total += d }, func() int { return total }
	}
	add, get := makeAcc()
	add(3)
	add(4)
	add2, get2 := makeAcc()
	add2(100)
	fmt.Println(get(), get2())
	x := 1
	inc := func() { x++ }
	show := func() int { return x }
	inc()
	x = 10
	inc()
	fmt.Println(show(), x)
	var fs [3]func() int
	for i := range fs {
		j := i * i
		fs[i] = func() int { j++; return j }
	}
	fmt.Println(fs[2](), fs[2](), fs[1]())
}
