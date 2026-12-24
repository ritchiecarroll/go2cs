package main

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
)

// A loop kept as a foreach runs its iterator on a goroutine of its own. A panic or a runtime.Goexit in the body goes through
// the iterator's call of yield, as in Go: nothing after that call runs but the iterator's deferred functions, which can
// recover it. A break, a return and a jump make the call answer false. Each body here can block, so each loop is kept.
var blockCh = make(chan int, 100)

func block() { blockCh <- 1; <-blockCh }

func attempt(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "| panicked:", r)
		} else {
			fmt.Println(name, "| returned")
		}
	}()
	f()
}

func iterDone(yield func(int) bool) {
	done := false
	defer func() { fmt.Print("[done ", done, "] ") }()
	for i := range 3 {
		if !yield(i) {
			fmt.Print("[stopped] ")
			break
		}
	}
	done = true
}

func iterPairs(yield func(string, int) bool) {
	defer func() {
		r := recover()
		fmt.Print("[iterPairs recovered ", r, "] ")
		if r != nil {
			panic(r)
		}
	}()
	_ = yield("a", 1) && yield("b", 2)
	fmt.Print("[iterPairs after] ")
}

func iterNone(yield func() bool) {
	defer fmt.Print("[iterNone defer] ")
	for yield() {
	}
	fmt.Print("[iterNone after] ")
}

func iterSwallow(yield func(int) bool) {
	defer func() { fmt.Print("[swallowed ", recover(), "] ") }()
	yield(1)
	fmt.Print("[after] ")
}

func iterSwallowOn(yield func(int) bool) {
	func() {
		defer func() { fmt.Print("[on ", recover(), "] ") }()
		yield(1)
	}()
	yield(2)
}

func iterRecoverMisuse(yield func(int) bool) {
	func() {
		defer func() { fmt.Print("[misuse ", recover(), "] ") }()
		yield(1)
		yield(2)
	}()
}

func iterReplace(yield func(int) bool) {
	defer func() { panic(fmt.Sprint("new ", recover())) }()
	yield(1)
}

func iterIgnores(yield func(int) bool) {
	yield(1)
	yield(2)
}

func iterWraps(in func(func(int) bool)) func(func(int) bool) {
	return func(yield func(int) bool) {
		defer fmt.Print("[wrap defer] ")
		for v := range in {
			block()
			if !yield(v * 10) {
				fmt.Print("[wrap stop] ")
				return
			}
		}
		fmt.Print("[wrap end] ")
	}
}

type txn struct{ log []string }

func (t *txn) rows(yield func(int) bool) {
	ok := false
	defer func() {
		if ok {
			t.log = append(t.log, "commit")
		} else {
			t.log = append(t.log, "rollback")
		}
	}()
	for i := range 2 {
		if !yield(i) {
			break
		}
	}
	ok = true
}

type bodyErr struct{ n int }

func (e *bodyErr) Error() string { return fmt.Sprint("bodyErr", e.n) }

func panicBesideDefer(p bool) {
	for i := range iterDone {
		defer fmt.Print("[body defer ", i, "] ")
		if p && i == 1 {
			panic("body")
		}
	}
}

func leaveNested(p int) string {
outer:
	for i := range iterDone {
		for k, v := range iterPairs {
			block()
			switch {
			case p == 0:
				continue outer
			case p == 1:
				break outer
			case p == 2:
				return fmt.Sprint("ret ", i, k, v)
			case p == 3:
				panic("deep")
			}
		}
	}
	return "end"
}

func keptPanics() {
	attempt("panic", func() {
		for i := range iterDone {
			block()
			if i == 1 {
				panic("p")
			}
		}
	})
	attempt("break", func() {
		for i := range iterDone {
			block()
			if i == 1 {
				break
			}
		}
	})
	attempt("end", func() {
		for range iterDone {
			block()
		}
	})
	attempt("return", func() {
		for i := range iterDone {
			block()
			if i == 0 {
				return
			}
		}
	})
	attempt("seq2", func() {
		for k, v := range iterPairs {
			block()
			panic(fmt.Sprint(k, v))
		}
	})
	attempt("iterPairs break", func() {
		for range iterPairs {
			block()
			break
		}
	})
	attempt("seq0", func() {
		n := 0
		for range iterNone {
			block()
			if n++; n == 2 {
				panic("zero")
			}
		}
	})
	attempt("iterNone break", func() {
		for range iterNone {
			block()
			break
		}
	})
	attempt("swallow", func() {
		for range iterSwallow {
			block()
			panic("s")
		}
	})
	attempt("iterSwallow on", func() {
		for range iterSwallowOn {
			block()
			panic("s")
		}
	})
	attempt("replace", func() {
		for range iterReplace {
			block()
			panic("s")
		}
	})
	attempt("misuse recovered", func() {
		for range iterRecoverMisuse {
			block()
			break
		}
	})
	attempt("ignores", func() {
		for range iterIgnores {
			block()
			panic("i")
		}
	})
	attempt("ignores break", func() {
		for range iterIgnores {
			block()
			break
		}
	})
	attempt("wrap", func() {
		for range iterWraps(iterDone) {
			block()
			panic("w")
		}
	})
	attempt("wrap break", func() {
		for range iterWraps(iterDone) {
			block()
			break
		}
	})
	attempt("wrap2", func() {
		for range iterWraps(iterWraps(iterDone)) {
			block()
			panic("w2")
		}
	})
	attempt("nil map", func() {
		var m map[int]int
		for i := range iterDone {
			block()
			m[i] = 1
		}
	})
	attempt("nil pointer", func() {
		var t *txn
		for range iterDone {
			block()
			t.log = nil
		}
	})
	attempt("index", func() {
		var s []int
		for i := range iterDone {
			block()
			s[i]++
		}
	})
	attempt("divide", func() {
		z := 0
		for i := range iterDone {
			block()
			z = 1 / (z + i*0)
		}
	})
	attempt("recovered in body", func() {
		for i := range iterDone {
			block()
			func() { defer func() { recover() }(); panic(i) }()
			if i == 1 {
				break
			}
		}
	})
	attempt("recovered, then panic", func() {
		for i := range iterDone {
			block()
			func() { defer func() { recover() }(); panic("inner") }()
			if i == 1 {
				panic("outer")
			}
		}
	})
	attempt("defer in body", func() { panicBesideDefer(true) })
	attempt("defer in body end", func() { panicBesideDefer(false) })
	for p := range 4 {
		attempt(fmt.Sprint("labels ", p), func() { fmt.Print(leaveNested(p), " ") })
	}
	t := &txn{}
	attempt("tx", func() {
		for range t.rows {
			block()
			panic(&bodyErr{4})
		}
	})
	attempt("tx ok", func() {
		for range t.rows {
			block()
		}
	})
	attempt("tx break", func() {
		for range t.rows {
			block()
			break
		}
	})
	fmt.Println(t.log)
	func() {
		defer func() { var e *bodyErr; err, _ := recover().(error); fmt.Println(errors.As(err, &e), e.n) }()
		for range t.rows {
			block()
			panic(&bodyErr{5})
		}
	}()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() { fmt.Println("goexit recover", recover()) }()
		for i := range iterDone {
			block()
			if i == 1 {
				runtime.Goexit()
			}
		}
		fmt.Println("not reached")
	}()
	wg.Wait()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range iterSwallow {
			block()
			runtime.Goexit()
		}
		fmt.Println("not reached")
	}()
	wg.Wait()
	func() {
		defer func() { fmt.Println("rethrown", recover()) }()
		defer func() { panic(fmt.Sprint("again ", recover())) }()
		for range iterDone {
			block()
			panic("first")
		}
	}()
}
