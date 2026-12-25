package main

import (
	"fmt"
	"sync"
)

type c struct{ n int }

func (x c) get() int   { return x.n }
func (x *c) ptr() int  { return x.n }
func (x c) show(k int) { fmt.Println("deferred", x.n, k) }

type getter interface{ get() int }

func run(name string, fs []func() int) {
	fmt.Print(name)
	for _, f := range fs {
		fmt.Print(" ", f())
	}
	fmt.Println()
}

func ifInit() {
	i := 0
	var fs []func() int
again:
	if x := i * 2; x < 100 {
		fs = append(fs, func() int { return x })
	}
	i++
	if i < 3 {
		goto again
	}
	run("ifInit", fs)
}

func switchInit() {
	i := 0
	var fs []func() int
again:
	switch x := i * 3; {
	case x >= 0:
		fs = append(fs, func() int { return x })
	}
	switch v := any(i).(type) {
	case int:
		fs = append(fs, func() int { return v })
	}
	i++
	if i < 3 {
		goto again
	}
	run("switchInit", fs)
}

func forInit() {
	i := 0
	var fs []func() int
again:
	for k, j := i*10, 0; j < 2; j++ {
		fs = append(fs, func() int { return k + j })
	}
	for _, r := range []int{i, i + 1} {
		fs = append(fs, func() int { return r })
	}
	i++
	if i < 3 {
		goto again
	}
	run("forInit", fs)
}

func deferred() {
	i := 0
again:
	v := c{i}
	defer v.show(i)
	defer func(k int) { fmt.Println("literal", v.n, k) }(i)
	i++
	if i < 3 {
		goto again
	}
	fmt.Println("deferred end")
}

func goStmt() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	sum := map[int]int{}
	add := func(a, b int) { mu.Lock(); sum[a] += b; mu.Unlock(); wg.Done() }
	i := 0
	gate := make(chan bool)
again:
	wg.Add(3)
	go add(i, i*10)
	x := i
	go func() { <-gate; add(x+100, 1) }()
	go func(k int) { <-gate; add(k+200, k) }(i)
	i++
	if i < 4 {
		goto again
	}
	close(gate)
	wg.Wait()
	fmt.Println("go", sum)
}

func selects() {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	var fs []func() int
	i := 0
again:
	select {
	case v := <-ch:
		fs = append(fs, func() int { return v })
	default:
	}
	i++
	if i < 3 {
		goto again
	}
	run("select", fs)
}

func inCase(n int) (r int) {
	var fs []func() int
	switch n {
	case 1:
		i := 0
	again:
		x := i
		p := &x
		fs = append(fs, func() int { *p++; return x })
		i++
		if i < 3 {
			goto again
		}
		run("case", fs)
		fallthrough
	case 2:
		r = len(fs)
	default:
		r = -1
	}
	return
}

func twoLabels() {
	var fs []func() int
	i := 0
outer:
	a := i * 100
	j := 0
inner:
	b := a + j
	fs = append(fs, func() int { return a*1000 + b })
	j++
	if j < 2 {
		goto inner
	}
	i++
	if i < 2 {
		goto outer
	}
	run("two", fs)
}

func forward() {
	var fs []func() int
	i := 0
again:
	x, y := i, i+1
	if x == 1 {
		goto next
	}
	fs = append(fs, func() int { x++; return x*10 + y })
next:
	i++
	if i < 4 {
		goto again
	}
	run("forward", fs)
	run("forward", fs)
}

func outerVar() {
	var fs []func() int
	i := 0
	last := 0
again:
	last = i
	fs = append(fs, func() int { return last + i })
	i++
	if i < 3 {
		goto again
	}
	run("outer", fs)
}

func methods() {
	var fs []func() int
	i := 0
again:
	s := []c{{i}, {i + 1}}
	v := &c{i * 7}
	fs = append(fs, s[1].get, v.ptr, getter(c{i + 50}).get, v.get)
	v.n = -1
	i++
	if i < 2 {
		goto again
	}
	run("methods", fs)
}

func labeledLoop() {
	var fs []func() int
	n := 0
retry:
	x := n
loop:
	for i := 0; i < 3; i++ {
		for {
			if i == 1 {
				continue loop
			}
			fs = append(fs, func() int { return x*10 + i })
			if n == 0 && i == 2 {
				break loop
			}
			break
		}
	}
	n++
	if n < 2 {
		goto retry
	}
	run("labeled", fs)
}

func retval(k int) func() int {
again:
	x := k
	f := func() int { return x }
	if k > 0 {
		k--
		goto again
	}
	return f
}

func main() {
	ifInit()
	switchInit()
	forInit()
	deferred()
	goStmt()
	selects()
	fmt.Println(inCase(1), inCase(2), inCase(3))
	twoLabels()
	forward()
	outerVar()
	methods()
	labeledLoop()
	fmt.Println(retval(3)())
}
