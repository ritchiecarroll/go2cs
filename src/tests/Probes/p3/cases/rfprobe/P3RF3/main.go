package main

import "fmt"

type hook func()

var got []string

func note(tag string, r any) { got = append(got, fmt.Sprintf("%s=%v", tag, r)) }

func parksThenPanics(ch chan int) {
	f := func() { r := recover(); note("f", r) }
	defer f()
	<-ch
	panic("after park")
}

func literalParks(ch chan int) {
	f := func() { r := recover(); note("fp", r); <-ch }
	defer f()
	<-ch
	panic("literal parks")
}

func helperParks(ch chan int) {
	f := func() { <-ch; r := recover(); note("hp", r) }
	defer func() { f() }()
	<-ch
	panic("helper parks")
}

func hookParks(ch chan int) {
	var h hook = func() { <-ch; r := recover(); note("hk", r) }
	defer h()
	<-ch
	panic("hook parks")
}

func argsParks(ch chan int) {
	f := func(n int) { <-ch; r := recover(); note(fmt.Sprint("ap", n), r) }
	defer f(5)
	<-ch
	panic("args parks")
}

func answer(name string, n int, f func(chan int)) {
	got = nil
	var outer any
	ch := make(chan int)
	done := make(chan bool)
	go func() {
		for i := 0; i < n; i++ {
			ch <- i
		}
	}()
	go func() {
		defer close(done)
		defer func() { outer = recover() }()
		f(ch)
	}()
	<-done
	fmt.Printf("%s: %v, outer %v\n", name, got, outer)
}

func main() {
	for round := 0; round < 3; round++ {
		answer(fmt.Sprint(round, " parksThenPanics"), 1, parksThenPanics)
		answer(fmt.Sprint(round, " literalParks"), 2, literalParks)
		answer(fmt.Sprint(round, " helperParks"), 2, helperParks)
		answer(fmt.Sprint(round, " hookParks"), 2, hookParks)
		answer(fmt.Sprint(round, " argsParks"), 2, argsParks)
	}
}
