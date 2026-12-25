package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
)

var c = make(chan int, 100)

func wait() { c <- 1; <-c }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "| panicked:", r)
		} else {
			fmt.Println(name, "| returned")
		}
	}()
	f()
}

func seq(yield func(int) bool) {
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

func seq2(yield func(string, int) bool) {
	defer func() {
		r := recover()
		fmt.Print("[seq2 recovered ", r, "] ")
		if r != nil {
			panic(r)
		}
	}()
	_ = yield("a", 1) && yield("b", 2)
	fmt.Print("[seq2 after] ")
}

func seq0(yield func() bool) {
	defer fmt.Print("[seq0 defer] ")
	for yield() {
	}
	fmt.Print("[seq0 after] ")
}

func swallow(yield func(int) bool) {
	defer func() { fmt.Print("[swallowed ", recover(), "] ") }()
	yield(1)
	fmt.Print("[after] ")
}

func swallowOn(yield func(int) bool) {
	func() {
		defer func() { fmt.Print("[on ", recover(), "] ") }()
		yield(1)
	}()
	yield(2)
}

func replace(yield func(int) bool) {
	defer func() { panic(fmt.Sprint("new ", recover())) }()
	yield(1)
}

func ignores(yield func(int) bool) {
	yield(1)
	yield(2)
}

func wraps(in func(func(int) bool)) func(func(int) bool) {
	return func(yield func(int) bool) {
		defer fmt.Print("[wrap defer] ")
		for v := range in {
			wait()
			if !yield(v * 10) {
				fmt.Print("[wrap stop] ")
				return
			}
		}
		fmt.Print("[wrap end] ")
	}
}

type tx struct{ log []string }

func (t *tx) rows(yield func(int) bool) {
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

type myErr struct{ n int }

func (e *myErr) Error() string { return fmt.Sprint("myErr", e.n) }

func deferInBody(p bool) {
	for i := range seq {
		defer fmt.Print("[body defer ", i, "] ")
		if p && i == 1 {
			panic("body")
		}
	}
}

func labels(p int) string {
outer:
	for i := range seq {
		for k, v := range seq2 {
			wait()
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

func main() {
	try("panic", func() {
		for i := range seq {
			wait()
			if i == 1 {
				panic("p")
			}
		}
	})
	try("break", func() {
		for i := range seq {
			wait()
			if i == 1 {
				break
			}
		}
	})
	try("end", func() {
		for range seq {
			wait()
		}
	})
	try("return", func() {
		for i := range seq {
			wait()
			if i == 0 {
				return
			}
		}
	})
	try("seq2", func() {
		for k, v := range seq2 {
			wait()
			panic(fmt.Sprint(k, v))
		}
	})
	try("seq2 break", func() {
		for range seq2 {
			wait()
			break
		}
	})
	try("seq0", func() {
		n := 0
		for range seq0 {
			wait()
			if n++; n == 2 {
				panic("zero")
			}
		}
	})
	try("seq0 break", func() {
		for range seq0 {
			wait()
			break
		}
	})
	try("swallow", func() {
		for range swallow {
			wait()
			panic("s")
		}
	})
	try("swallow on", func() {
		for range swallowOn {
			wait()
			panic("s")
		}
	})
	try("replace", func() {
		for range replace {
			wait()
			panic("s")
		}
	})
	try("ignores", func() {
		for range ignores {
			wait()
			panic("i")
		}
	})
	try("ignores break", func() {
		for range ignores {
			wait()
			break
		}
	})
	try("wrap", func() {
		for range wraps(seq) {
			wait()
			panic("w")
		}
	})
	try("wrap break", func() {
		for range wraps(seq) {
			wait()
			break
		}
	})
	try("wrap2", func() {
		for range wraps(wraps(seq)) {
			wait()
			panic("w2")
		}
	})
	try("nil map", func() {
		var m map[int]int
		for i := range seq {
			wait()
			m[i] = 1
		}
	})
	try("nil pointer", func() {
		var t *tx
		for range seq {
			wait()
			t.log = nil
		}
	})
	try("index", func() {
		var s []int
		for i := range seq {
			wait()
			s[i]++
		}
	})
	try("divide", func() {
		z := 0
		for i := range seq {
			wait()
			z = 1 / (z + i*0)
		}
	})
	try("recovered in body", func() {
		for i := range seq {
			wait()
			func() { defer func() { recover() }(); panic(i) }()
			if i == 1 {
				break
			}
		}
	})
	try("recovered, then panic", func() {
		for i := range seq {
			wait()
			func() { defer func() { recover() }(); panic("inner") }()
			if i == 1 {
				panic("outer")
			}
		}
	})
	try("defer in body", func() { deferInBody(true) })
	try("defer in body end", func() { deferInBody(false) })
	for p := range 4 {
		try(fmt.Sprint("labels ", p), func() { fmt.Print(labels(p), " ") })
	}
	t := &tx{}
	try("tx", func() {
		for range t.rows {
			wait()
			panic(&myErr{4})
		}
	})
	try("tx ok", func() {
		for range t.rows {
			wait()
		}
	})
	try("tx break", func() {
		for range t.rows {
			wait()
			break
		}
	})
	fmt.Println(t.log)
	func() {
		defer func() { var e *myErr; err, _ := recover().(error); fmt.Println(errors.As(err, &e), e.n) }()
		for range t.rows {
			wait()
			panic(&myErr{5})
		}
	}()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() { fmt.Println("goexit recover", recover()) }()
		for i := range seq {
			wait()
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
		for range swallow {
			wait()
			runtime.Goexit()
		}
		fmt.Println("not reached")
	}()
	wg.Wait()
	func() {
		defer func() { fmt.Println("rethrown", recover()) }()
		defer func() { panic(fmt.Sprint("again ", recover())) }()
		for range seq {
			wait()
			panic("first")
		}
	}()
	for i := range seq {
		wait()
		if i == 2 {
			defer os.Exit(3)
			panic("last")
		}
	}
}
