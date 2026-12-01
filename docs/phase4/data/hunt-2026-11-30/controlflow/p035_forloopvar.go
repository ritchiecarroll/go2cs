package main

import "fmt"

func main() {
	var fs []func() int
	for i := 0; i < 6; i++ {
		fs = append(fs, func() int { return i })
		i++
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
	var ps []*int
	for i := 0; i < 3; i++ {
		ps = append(ps, &i)
	}
	for _, p := range ps {
		fmt.Print(*p, " ")
	}
	fmt.Println()
	var gs []func()
	for i := 0; i < 3; i++ {
		gs = append(gs, func() { i += 10; fmt.Print(i, " ") })
	}
	for _, g := range gs {
		g()
	}
	fmt.Println()
	// closure modifies loop var: affects the loop's next iteration
	for i := 0; i < 5; i++ {
		bump := func() { i += 2 }
		bump()
		fmt.Print(i, " ")
	}
	fmt.Println()
	// condition closure captures per-iteration var
	var cond []func() bool
	for i := 0; i < 3; i++ {
		cond = append(cond, func() bool { return i < 3 })
	}
	fmt.Println(cond[0](), cond[2]())
	// labeled continue with closures
	var hs []func() int
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 1 {
				hs = append(hs, func() int { return i*10 + j })
				continue outer
			}
		}
	}
	for _, h := range hs {
		fmt.Print(h(), " ")
	}
	fmt.Println()
}
