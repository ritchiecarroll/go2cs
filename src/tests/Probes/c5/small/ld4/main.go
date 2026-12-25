package main

import "fmt"

func main() {
	a := 1.5
	for x, i := a, 0; i < 2; i++ {
		p := &x
		*p++
		fmt.Println(x)
	}
	var fs []func() int
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { return i })
	}
	fmt.Println(fs[0]())
	var gs []func() string
	for s := "a"; len(s) < 4; s += "b" {
		gs = append(gs, func() string { return s })
	}
	fmt.Println(gs[0]())
}
