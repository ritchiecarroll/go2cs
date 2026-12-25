package main

import (
	"fmt"
	"runtime"
	"sync"
)

var mu sync.Mutex
var got []string

func note(tag string, r any) {
	mu.Lock()
	got = append(got, fmt.Sprintf("%s=%v", tag, r))
	mu.Unlock()
}

func seq3(yield func(int) bool) {
	for i := 0; i < 3; i++ {
		if !yield(i) {
			return
		}
	}
}

func seqD(yield func(int) bool) {
	f := func() { r := recover(); note("seq", r) }
	defer f()
	yield(1)
}

func iterDefer() {
	for i := range seq3 {
		f := func() { r := recover(); note(fmt.Sprint("it", i), r) }
		defer f()
	}
	panic("iter")
}

func iterPanicInBody() {
	f := func() { r := recover(); note("body", r) }
	defer f()
	for i := range seq3 {
		if i == 1 {
			panic("in body")
		}
	}
}

func iterDeferInYielder() {
	for range seqD {
		panic("from body")
	}
}

func inGoroutine() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		f := func() { r := recover(); note("go", r) }
		defer f()
		panic("in goroutine")
	}()
	wg.Wait()
}

func goexitPlain() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		f := func() { r := recover(); note("gx", r) }
		defer f()
		runtime.Goexit()
	}()
	wg.Wait()
}

func goexitPanic() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		f := func() { r := recover(); note("gp", r) }
		defer f()
		defer func() { panic("during goexit") }()
		runtime.Goexit()
	}()
	wg.Wait()
}

func answer(name string, f func()) {
	got = nil
	var outer any
	func() {
		defer func() { outer = recover() }()
		f()
	}()
	fmt.Printf("%s: %v, outer %v\n", name, got, outer)
}

func main() {
	cases := []struct {
		name string
		f    func()
	}{
		{"iterDefer", iterDefer}, {"iterPanicInBody", iterPanicInBody}, {"iterDeferInYielder", iterDeferInYielder},
		{"inGoroutine", inGoroutine}, {"goexitPlain", goexitPlain}, {"goexitPanic", goexitPanic},
	}
	for round := 0; round < 3; round++ {
		for _, c := range cases {
			answer(fmt.Sprint(round, " ", c.name), c.f)
		}
	}
}
