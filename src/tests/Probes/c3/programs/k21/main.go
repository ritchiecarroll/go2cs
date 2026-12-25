package main

import "fmt"

func one() any { type T int; return T(1) }
func two() any { type T int; return T(2) }

func check() {
	defer func() {
		r := recover()
		fmt.Println(r)
		fmt.Printf("%T\n", r)
	}()
	type T int
	_ = one().(T)
}

func main() {
	fmt.Println(one() == two())
	check()
	x := []int{1, 2, 3}
	for _, i := range []uint64{5, 1 << 63, 1<<64 - 1} {
		func() {
			defer func() { fmt.Println(recover()) }()
			fmt.Println(x[i])
		}()
		func() {
			defer func() { fmt.Println(recover()) }()
			fmt.Println(x[:i])
		}()
		func() {
			defer func() { fmt.Println(recover()) }()
			fmt.Println(x[i:])
		}()
		func() {
			defer func() { fmt.Println(recover()) }()
			fmt.Println("abc"[:i], x[:2:i])
		}()
	}
}
