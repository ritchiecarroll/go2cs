package main

import (
	"fmt"
	"sort"
	"sync"
)

func main() {
	// classic 3-clause: per-iteration variable
	var fs []func() int
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { return i })
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
	// body modifies loop var: copy carried into next iteration
	var gs []func() int
	for i := 0; i < 6; i++ {
		gs = append(gs, func() int { return i })
		i++
	}
	for _, g := range gs {
		fmt.Print(g(), " ")
	}
	fmt.Println()
	// closure modifies loop var after capture, within same iteration
	var hs []func() int
	for i := 0; i < 3; i++ {
		h := func() int { return i * 10 }
		i += 0
		hs = append(hs, h)
	}
	for _, h := range hs {
		fmt.Print(h(), " ")
	}
	fmt.Println()
	// closure increments the captured loop var: affects the loop
	n := 0
	for i := 0; i < 10; i++ {
		inc := func() { i += 2 }
		inc()
		n++
	}
	fmt.Println("iterations", n)
	// range value capture
	var ps []*int
	for _, v := range []int{7, 8, 9} {
		ps = append(ps, &v)
	}
	for _, p := range ps {
		fmt.Print(*p, " ")
	}
	fmt.Println()
	// goroutines capturing loop var
	var mu sync.Mutex
	var got []int
	var wg sync.WaitGroup
	for i := range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			got = append(got, i)
			mu.Unlock()
		}()
	}
	wg.Wait()
	sort.Ints(got)
	fmt.Println(got)
	// address of loop var compared across iterations
	var addrs []*int
	for i := 0; i < 2; i++ {
		addrs = append(addrs, &i)
	}
	fmt.Println("distinct", addrs[0] != addrs[1], *addrs[0], *addrs[1])
	// continue skips post? post statement uses the per-iteration copy
	var ks []func() int
	for i := 0; i < 5; i++ {
		if i%2 == 0 {
			continue
		}
		ks = append(ks, func() int { return i })
	}
	for _, k := range ks {
		fmt.Print(k(), " ")
	}
	fmt.Println()
	// labeled continue with closures
	var ls []func() string
outer:
	for i := 0; i < 2; i++ {
		for j := 0; j < 3; j++ {
			ls = append(ls, func() string { return fmt.Sprint(i, j) })
			if j == 1 {
				continue outer
			}
		}
	}
	for _, l := range ls {
		fmt.Print(l(), " ")
	}
	fmt.Println()
	// defer closure in loop sees per-iteration values
	func() {
		for i := 0; i < 3; i++ {
			defer func() { fmt.Print("d", i, " ") }()
		}
	}()
	fmt.Println()
}
