package main

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
)

type base struct{ name string }

func (b *base) hello(c chan string, tag string) { c <- b.name + ":" + tag }

type outer struct {
	base
	n int
}

func collect(c chan string, n int) []string {
	var r []string
	for i := 0; i < n; i++ {
		r = append(r, <-c)
	}
	slices.Sort(r)
	return r
}

func sum(c chan int, xs ...int) {
	t := 0
	for _, x := range xs {
		t += x
	}
	c <- t
}

func main() {
	c := make(chan string, 64)

	// 1: loop forms capturing their variables in goroutines.
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	for k, v := range m {
		go func() { c <- fmt.Sprint(k, v) }()
	}
	fmt.Println("1 map", collect(c, 3))
	for i, r := range "héllo" {
		go func() { c <- fmt.Sprint(i, string(r)) }()
	}
	fmt.Println("1 string", collect(c, 5))
	for i := range 4 {
		go func() { c <- fmt.Sprint(i) }()
	}
	fmt.Println("1 int", collect(c, 4))
	for i := 0; i < 6; i++ {
		if i%2 == 1 {
			i++ // modifies this iteration's copy; the next iteration copies it
		}
		go func() { c <- fmt.Sprint(i) }()
	}
	fmt.Println("1 three-clause modified", collect(c, 4))
	src := make(chan int, 3)
	src <- 7
	src <- 8
	src <- 9
	close(src)
	for v := range src {
		go func() { c <- fmt.Sprint(v) }()
	}
	fmt.Println("1 chan", collect(c, 3))
outerLoop:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j > i {
				continue outerLoop
			}
			go func() { c <- fmt.Sprint(i, j) }()
		}
	}
	fmt.Println("1 labelled", collect(c, 6))
	var fs []func()
	for i := 0; i < 3; i++ {
		fs = append(fs, func() { c <- fmt.Sprint("f", i) })
	}
	for _, f := range fs {
		go f()
	}
	fmt.Println("1 stored closures", collect(c, 3))

	// 2: arguments evaluated at the go statement; variadic and spread.
	ic := make(chan int, 4)
	x := 1
	go sum(ic, x, x+1, x+2)
	xs := []int{10, 20}
	go sum(ic, xs[0], xs[1])
	x = 100
	xs[0] = 1000 // the spread slice is shared, so this write may or may not be seen; wait first
	a, b := <-ic, <-ic
	fmt.Println("2", a+b == 36 || a+b == 1026)

	// 3: promoted method through embedding as a goroutine body.
	o := &outer{base{"emb"}, 1}
	go o.hello(c, "go")
	ov := outer{base{"val"}, 2}
	go ov.hello(c, "addr")
	fmt.Println("3", collect(c, 2))

	// 4: Goexit inside nested calls runs defers in order.
	var wg sync.WaitGroup
	var log []string
	var lmu sync.Mutex
	add := func(s string) { lmu.Lock(); log = append(log, s); lmu.Unlock() }
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer add("outer defer")
		func() {
			defer add("inner defer")
			runtime.Goexit()
		}()
		add("unreached")
	}()
	wg.Wait()
	fmt.Println("4", strings.Join(log, ", "))

	// 5: Goexit from a deferred call while panicking.
	log = nil
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() { add(fmt.Sprint("recover after goexit: ", recover())) }()
		defer runtime.Goexit()
		panic("p5")
	}()
	wg.Wait()
	fmt.Println("5", strings.Join(log, ", "))

	// 6: recover only in the directly deferred function.
	out := make(chan string)
	go func() {
		defer func() {
			helper := func() any { return recover() }
			out <- fmt.Sprint("helper got ", helper())
			out <- fmt.Sprint("direct got ", recover())
		}()
		panic("p6")
	}()
	fmt.Println("6", <-out)
	fmt.Println("6", <-out)

	// 7: defer in a loop inside a goroutine runs LIFO at return.
	log = nil
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 3; i++ {
			defer add(fmt.Sprint("d", i))
		}
	}()
	wg.Wait()
	fmt.Println("7", strings.Join(log, ", "))

	// 8: panic with a custom error in a goroutine, recovered and inspected.
	ec := make(chan error)
	go func() {
		defer func() { ec <- recover().(error) }()
		var p *outer
		_ = p.n
	}()
	e := <-ec
	_, isRT := e.(runtime.Error)
	fmt.Println("8", e, isRT)
	fmt.Println("end")
}
