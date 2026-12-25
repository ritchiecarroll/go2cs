package main

import "fmt"

func main() {
	var v any = [3]int{1, 2, 3}
	_, ok := v.([4]int)
	fmt.Println(ok)
	a, ok := v.([3]int)
	fmt.Println(a, ok)
	var f any = func() error { return nil }
	switch f.(type) {
	case func() any:
		fmt.Println("any")
	case func() error:
		fmt.Println("error")
	}
	var p any = &[3]int{}
	_, ok = p.(*[4]int)
	fmt.Println(ok)
}
