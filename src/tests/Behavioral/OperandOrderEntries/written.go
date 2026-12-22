package main

import "fmt"

type key struct{ n int }

func (k *key) join(other int) (int, error) { return k.n*100 + other, nil }
func (k *key) public() int                 { return k.n + 1 }

type cell struct {
	f int
	a [2]int
}

// A call can change a captured variable only where something writes it after its declaration, in the literal or outside.
// One that is only read needs no temp for the call beside it.
func init() {
	both := func(a, b any) string { return fmt.Sprint(a, " ", b) }
	run := func(name string, f func() string) { fmt.Println(name, f()) }

	// Only read: a local, a parameter, a range variable and a case variable.
	mine, theirs := &key{1}, &key{2}
	base := 5
	run("read, call", func() string { v, err := mine.join(theirs.public()); return both(v, err) })
	run("read, argument", func() string { return both(base, theirs.public()) })
	func(param int) { run("read, parameter", func() string { return both(param, theirs.public()) }) }(6)

	for i, each := range []int{7, 8} {
		run("read, range", func() string { return both(i*10+each, theirs.public()) })
	}

	switch chosen := any(base).(type) {
	case int:
		run("read, case", func() string { return both(chosen, theirs.public()) })
	}

	// Written outside the literal, before the channel lets the call return.
	ready, start, done, out := make(chan bool), 1, make(chan int), make(chan string)
	go func() { ready <- true; out <- both(start, <-done) }()
	<-ready
	start = 2
	done <- 3
	fmt.Println("write outside", <-out)

	// Written in a literal that the call runs, one form each.
	n, c, reused := 1, cell{f: 1}, 1
	run("store", func() string { return both(n, func() int { n = 2; return 0 }()) })
	run("op store", func() string { return both(n, func() int { n += 5; return 0 }()) })
	run("increment", func() string { return both(n, func() int { n++; return 0 }()) })
	run("field", func() string { return both(c, func() int { c.f = 9; return 0 }()) })
	run("array element", func() string { return both(c.a[1], func() int { c.a[1] = 9; return 0 }()) })
	run("range", func() string {
		return both(n, func() int {
			for n = range 4 {
			}
			return 0
		}())
	})
	run("select", func() string {
		return both(n, func() int {
			one := make(chan int, 1)
			one <- 44
			select {
			case n = <-one:
			}
			return 0
		}())
	})
	run("two on the left", func() string { return both(n, func() int { n, c.f = c.f, n; return 0 }()) })

	go func() { ready <- true; out <- both(reused, <-done) }()
	<-ready
	reused, fresh := 2, 4
	done <- fresh
	fmt.Println("reused by :=", <-out)

	// A return writes a named result, which the deferred call reads.
	func() (result int) {
		defer func() { fmt.Println("named result", both(result, theirs.public())) }()
		return 12
	}()
}
