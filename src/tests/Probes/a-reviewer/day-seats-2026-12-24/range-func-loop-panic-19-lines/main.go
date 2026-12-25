// A panic, a runtime.Goexit and the jumps in the body of a range-over-func loop whose body can block.
package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
)

var blockCh = make(chan int, 100)

func block() { blockCh <- 1; <-blockCh }

var log []string

func note(a ...any) { log = append(log, fmt.Sprint(a...)) }

func show(n int, f func()) {
	log = nil
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			if r := recover(); r != nil {
				_, isRt := r.(runtime.Error)
				note("PANIC ", r, " rt=", isRt)
			}
		}()
		f()
		note("returned")
	}()
	wg.Wait()
	fmt.Printf("%04d %s\n", n, strings.Join(log, " "))
}

func plain(name string, n int) func(func(int) bool) {
	return func(yield func(int) bool) {
		defer note(name, ".defer")
		for i := range n {
			if !yield(i) {
				note(name, ".stopped@", i)
				return
			}
		}
		note(name, ".end")
	}
}

func tx(name string) func(func(int) bool) {
	return func(yield func(int) bool) {
		committed := false
		defer func() {
			if !committed {
				note(name, ".rollback")
			}
		}()
		for i := range 3 {
			if !yield(i) {
				break
			}
		}
		committed = true
		note(name, ".commit")
	}
}

func pairs(name string) func(func(string, int) bool) {
	return func(yield func(string, int) bool) {
		defer note(name, ".defer")
		_ = yield("a", 1) && yield("b", 2) && yield("c", 3)
		note(name, ".after")
	}
}

func none(name string, n int) func(func() bool) {
	return func(yield func() bool) {
		defer note(name, ".defer")
		for range n {
			if !yield() {
				return
			}
		}
		note(name, ".end")
	}
}

func seeing(name string) func(func(int) bool) {
	return func(yield func(int) bool) {
		defer func() {
			r := recover()
			note(name, ".saw ", r)
			if r != nil {
				panic(r)
			}
		}()
		for i := range 2 {
			if !yield(i) {
				return
			}
		}
	}
}

func rewrap(yield func(int) bool) {
	defer func() {
		if r := recover(); r != nil {
			panic(fmt.Sprint("wrapped(", r, ")"))
		}
	}()
	for i := range 3 {
		if !yield(i) {
			return
		}
	}
}

func recoverReturn(yield func(int) bool) {
	defer func() { note("rr.recovered ", recover()) }()
	for i := range 3 {
		if !yield(i) {
			return
		}
	}
	note("rr.end")
}

func recoverOn(yield func(int) bool) {
	for i := range 3 {
		func() {
			defer func() {
				if r := recover(); r != nil {
					note("ro.recovered ", r)
				}
			}()
			yield(i)
		}()
	}
	note("ro.end")
}

func deferPanics(yield func(int) bool) {
	defer func() { panic("iter defer panic") }()
	for i := range 3 {
		if !yield(i) {
			return
		}
	}
}

func filter(seq func(func(int) bool)) func(func(int) bool) {
	return func(yield func(int) bool) {
		defer note("filter.defer")
		for v := range seq {
			if v != 0 && !yield(v) {
				note("filter.stopped")
				return
			}
		}
		note("filter.end")
	}
}

type pt struct{ n int }

type myErr struct{ code int }

func (e *myErr) Error() string { return fmt.Sprint("myErr", e.code) }

func u0001() {
	for v := range tx("t") {
		block()
		note("body", v)
		if v == 1 {
			panic("boom")
		}
	}
	note("after")
}

func u0002() {
	var nilCh chan int
	for k := range 9 {
		func() {
			defer func() {
				r := recover()
				_, isRt := r.(runtime.Error)
				_, isErr := r.(error)
				note(k, ":", r, isRt, isErr, ";")
			}()
			for v := range tx("t") {
				block()
				if v != 1 {
					continue
				}
				switch k {
				case 0:
					var p *pt
					note(p.n)
				case 1:
					s := []int{1}
					note(s[v+k+5])
				case 2:
					z := v - 1
					note(1 / z)
				case 3:
					var a any = "s"
					note(a.(int))
				case 4:
					var m map[string]int
					m["a"] = 1
				case 5:
					panic(errors.New("an error"))
				case 6:
					var e error
					panic(e)
				case 7:
					close(nilCh)
				case 8:
					s := []int{1, 2}
					note(s[v+1 : v])
				}
			}
			note("after")
		}()
	}
}

func deep3(v int) {
	defer note("d3.defer")
	if v == 1 {
		panic(fmt.Sprint("deep", v))
	}
}

func deep2(v int) {
	defer func() {
		if r := recover(); r != nil {
			note("d2.recovered ", r)
			panic(fmt.Sprint("again(", r, ")"))
		}
	}()
	deep3(v)
}

func deep1(v int) {
	defer note("d1.defer")
	deep2(v)
}

func swallow(v int) {
	defer func() { note("sw ", recover()) }()
	deep1(v)
}

func u0003() {
	for v := range tx("a") {
		block()
		swallow(v)
		note("b", v)
	}
	note("mid")
	for v := range tx("b") {
		block()
		deep1(v)
		note("b", v)
	}
	note("after")
}

func u0004() {
	f := func() (n int, err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("recovered %v at n=%d", r, n)
			}
		}()
		for v := range tx("t") {
			block()
			n += v + 1
			if v == 1 {
				panic("mid")
			}
		}
		return n, nil
	}
	n, err := f()
	note(n, err)
	n, err = f()
	note(n, err)
}

func u0005() {
	for a := range tx("outer") {
		block()
		for k, b := range pairs("inner") {
			block()
			note(a, k, b)
			if a == 1 && b == 2 {
				panic("inner boom")
			}
		}
	}
	note("after")
}

func u0006() {
	for a := range seeing("outer") {
		block()
		for b := range rewrap {
			block()
			for range none("none", 2) {
				block()
				if a == 1 && b == 1 {
					panic("deepest")
				}
			}
		}
	}
	note("after")
}

func u0007() {
	for v := range recoverReturn {
		block()
		if v == 1 {
			break
		}
	}
	note("mid")
	for v := range recoverReturn {
		block()
		if v == 1 {
			panic("swallow me")
		}
	}
	note("after")
}

func u0008() {
	defer note("u8.defer")
	for v := range recoverOn {
		block()
		note("body", v)
		if v == 0 {
			panic("go on")
		}
	}
	note("after")
}

func u0009() {
	defer note("u9.defer")
	for v := range tx("t") {
		block()
		if v == 1 {
			runtime.Goexit()
		}
	}
	note("after")
}

func u0010() {
	defer note("u10.defer")
	for a := range seeing("s") {
		block()
		for v := range recoverOn {
			block()
			note("body", a, v)
			if a == 1 {
				runtime.Goexit()
			}
		}
	}
	note("after")
}

func u0011() {
	f := func(stop int) (res string, n int) {
		defer func() { res += "+deferred"; n *= 10 }()
		for v := range plain("p", 4) {
			block()
			n += v
			if v == stop {
				return fmt.Sprint("ret", v), n + 100
			}
			if v == stop-10 {
				res = "bare"
				return
			}
		}
		return "end", n
	}
	note(f(1))
	note(f(9))
	note(f(12))
}

func u0012() {
outer:
	for a := range plain("o", 3) {
		block()
		for b := range plain("i", 3) {
			block()
			if b == 1 && a == 0 {
				continue outer
			}
			if b == 1 && a == 1 {
				break
			}
			if b == 2 {
				break outer
			}
			note(a, b)
		}
		note("tail", a)
	}
	note("mid")
	for v := range plain("g", 3) {
		block()
		if v == 1 {
			goto done
		}
		note("g", v)
	}
	note("not reached")
done:
	note("done")
}

func u0013() {
	defer func() { note("u13 recovered ", recover()) }()
	for v := range tx("t") {
		defer note("bodydefer", v)
		if v == 1 {
			panic("with defers")
		}
	}
	note("after")
}

func u0014() {
	func() {
		defer func() { note("first ", recover()) }()
		for v := range deferPanics {
			block()
			if v == 1 {
				break
			}
		}
	}()
	for v := range deferPanics {
		block()
		if v == 1 {
			panic("body panic")
		}
	}
	note("after")
}

func u0015() {
	func() {
		defer func() { note("got ", recover(), ";") }()
		for v := range filter(tx("t")) {
			block()
			if v == 1 {
				panic("through two")
			}
		}
	}()
	func() {
		defer func() { note("got ", recover(), ";") }()
		for v := range slices.Values([]int{1, 2, 3}) {
			block()
			if v == 2 {
				panic("library iterator")
			}
			note(v)
		}
	}()
	for i, v := range slices.All([]string{"x", "y"}) {
		block()
		if i == 1 {
			var p *pt
			p.n = len(v)
		}
	}
}

func u0016() {
	want := &myErr{7}
	defer func() {
		r := recover()
		e, _ := r.(error)
		var target *myErr
		note(r == any(want), errors.Is(e, want), errors.As(e, &target), target == want)
	}()
	for v := range seeing("s") {
		block()
		if v == 0 {
			panic(want)
		}
	}
}

func u0017() {
	total := 0
	for round := range 3 {
		func() {
			defer func() {
				if r := recover(); r != nil {
					note("r", round, "=", r)
				}
			}()
			for v := range tx(fmt.Sprint("t", round)) {
				block()
				total += v
				if round == 1 && v == 0 {
					panic("first element")
				}
				if round == 2 && v == 2 {
					panic("last element")
				}
			}
		}()
	}
	note(total)
}

func u0018() {
	var wg sync.WaitGroup
	results := make([]string, 4)
	for g := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { results[g] = fmt.Sprint(g, ":", recover()) }()
			sum := 0
			for v := range slices.Values([]int{1, 2, 3, 4}) {
				block()
				sum += v
				if v == g+1 {
					panic(fmt.Sprint("sum", sum))
				}
			}
		}()
	}
	wg.Wait()
	note(results)
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
	show(13, u0013)
	show(14, u0014)
	show(15, u0015)
	show(16, u0016)
	show(17, u0017)
	show(18, u0018)
	for v := range tx("exit") {
		block()
		if v == 1 {
			fmt.Println("exiting")
			os.Exit(0)
		}
	}
	fmt.Println("not reached")
}
