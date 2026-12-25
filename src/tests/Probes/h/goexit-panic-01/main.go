package main

import (
	"fmt"
	"iter"
	"runtime"
	"sync"
)

func seqExitPanic(yield func(int) bool) {
	if !yield(1) {
		return
	}
	defer func() { panic("x") }()
	runtime.Goexit()
}

func pull(log func(string)) {
	next, stop := iter.Pull(iter.Seq[int](seqExitPanic))
	defer stop()
	func() {
		defer func() { log(fmt.Sprint("recovered ", recover())) }()
		next()
		log(fmt.Sprint("value ", 1))
		next()
		log("after next")
	}()
	log("after the caller")
}

func pullStop(log func(string)) {
	seq := func(yield func(int) bool) {
		defer func() { panic("s") }()
		defer runtime.Goexit()
		yield(1)
	}
	next, stop := iter.Pull(iter.Seq[int](seq))
	next()
	func() {
		defer func() { log(fmt.Sprint("recovered ", recover())) }()
		stop()
		log("after stop")
	}()
	log("after the caller")
}

func ranged(log func(string)) {
	func() {
		defer func() { log(fmt.Sprint("recovered ", recover())) }()
		for v := range seqExitPanic {
			log(fmt.Sprint("value ", v))
		}
		log("after the loop")
	}()
	log("after the caller")
}

func bodyExits(log func(string)) {
	seq := func(yield func(int) bool) {
		defer func() { panic("from seq") }()
		yield(1)
	}
	func() {
		defer func() { log(fmt.Sprint("recovered ", recover())) }()
		for range seq {
			runtime.Goexit()
		}
	}()
	log("after the caller")
}

func deferInLoop(log func(string)) {
	seq := func(yield func(int) bool) { yield(1) }
	func() {
		defer func() { log(fmt.Sprint("recovered ", recover())) }()
		func() {
			for range seq {
				defer func() { panic("deferred in the loop") }()
			}
			runtime.Goexit()
		}()
	}()
	log("after the caller")
}

func onceFunc(log func(string)) {
	f := sync.OnceFunc(func() {
		defer func() { panic("once") }()
		runtime.Goexit()
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() { log(fmt.Sprint("first ", recover())) }()
		f()
		log("first goes on")
	}()
	<-done
	func() {
		defer func() { log(fmt.Sprint("second ", recover())) }()
		f()
	}()
	log("after the second")
}

func passedOn(log func(string)) {
	ch := make(chan any, 1)
	go func() {
		defer func() { ch <- recover() }()
		func() {
			defer func() { panic("handed over") }()
			runtime.Goexit()
		}()
	}()
	p := <-ch
	func() {
		defer func() { log(fmt.Sprint("recovered ", recover())) }()
		panic(p)
	}()
	log("after the caller")
}

func main() {
	arms := []struct {
		name string
		run  func(func(string))
	}{{"pull", pull}, {"pullStop", pullStop}, {"ranged", ranged}, {"bodyExits", bodyExits}, {"deferInLoop", deferInLoop}, {"onceFunc", onceFunc}, {"passedOn", passedOn}}
	for _, a := range arms {
		var mu sync.Mutex
		var lines []string
		log := func(s string) { mu.Lock(); lines = append(lines, s); mu.Unlock() }
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer func() { log(fmt.Sprint("root ", recover())) }()
			a.run(log)
			log("returned")
		}()
		<-done
		fmt.Printf("%s: %q\n", a.name, lines)
	}
}
