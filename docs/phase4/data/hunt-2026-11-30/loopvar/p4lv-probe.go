package main

import (
	"fmt"
	"sync"
)

type S struct {
	a [2]int
	n int
}

func threeClause() {
	var fs []func() int
	for i, j := 0, 10; i < 3; i, j = i+1, j-1 {
		fs = append(fs, func() int { return i + j })
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	var ps []*int
	for i := 0; i < 3; i++ {
		ps = append(ps, &i)
	}
	fmt.Println(*ps[0], *ps[2], ps[0] == ps[2])
	for i := 0; i < 3; i++ {
		f := func() { i++ }
		f()
		fmt.Print(i, " ")
	}
	fmt.Println()
}

func ranges() {
	xs := []int{1, 2, 3}
	var fs []func() int
	for i := range xs {
		fs = append(fs, func() int { return i })
	}
	for i, v := range xs {
		fs = append(fs, func() int { return v })
		_ = i
	}
	for k, v := range map[string]int{"a": 1} {
		fs = append(fs, func() int { return len(k) + v })
	}
	for i, r := range "ab" {
		fs = append(fs, func() int { return i + int(r) })
	}
	arr := [2]S{{[2]int{1, 2}, 1}, {[2]int{3, 4}, 2}}
	var sp []*S
	for _, s := range arr {
		sp = append(sp, &s)
	}
	for _, s := range &arr {
		fs = append(fs, func() int { return s.a[1] + s.n })
	}
	ch := make(chan int, 2)
	ch <- 7
	ch <- 8
	close(ch)
	for c := range ch {
		fs = append(fs, func() int { return c })
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println(sp[0] == sp[1], sp[0].a, sp[1].n)
}

func shadow() {
	v := 100
	var fs []func() int
	for _, v := range []int{1, 2} {
		fs = append(fs, func() int { return v })
		for _, v := range []int{10, 20} {
			fs = append(fs, func() int { return v })
		}
	}
	for _, v := range []int{5, 6} {
		v := v
		fs = append(fs, func() int { return v })
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println(v)
}

func labeled() {
	var fs []func() string
outer:
	for i, s := range []string{"a", "b", "c"} {
		for _, t := range []string{"x", "b"} {
			if s == t {
				continue outer
			}
			if i == 2 {
				break outer
			}
		}
		fs = append(fs, func() string { return s })
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}

func deferGo() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	sum := 0
	for _, v := range []int{1, 2, 3} {
		defer func() { fmt.Print("d", v, " ") }()
		defer fmt.Print("p", v, " ")
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			mu.Lock()
			sum += w
			mu.Unlock()
		}(v)
	}
	wg.Wait()
	fmt.Println(sum)
}

func generic[T any](xs []T) []func() T {
	var fs []func() T
	for _, x := range xs {
		fs = append(fs, func() T { return x })
	}
	return fs
}

func sw(k int) {
	switch k {
	case 1:
		var fs []func() int
		for _, v := range []int{1, 2} {
			fs = append(fs, func() int { return v })
		}
		fmt.Println(fs[0]())
	}
	if k == 1 {
		for _, v := range []int{3, 4} {
			defer func() { fmt.Print(v, " ") }()
		}
	}
}

func main() {
	threeClause()
	ranges()
	shadow()
	labeled()
	deferGo()
	fmt.Println()
	for _, f := range generic([]string{"p", "q"}) {
		fmt.Print(f(), " ")
	}
	fmt.Println()
	sw(1)
	fmt.Println()
	var x int
	c2 := make(chan int, 2)
	c2 <- 4
	c2 <- 5
	close(c2)
	for x = range c2 {
	}
	fmt.Println(x)
}
