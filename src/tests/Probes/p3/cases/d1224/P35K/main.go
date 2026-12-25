// A func literal with results under defer and go.
package main

import (
	"errors"
	"fmt"
	"sync"
)

func named() (r int) {
	defer func() int { r += 10; return r }()
	return 1
}

func rec() (err error) {
	defer func() any {
		if x := recover(); x != nil {
			err = fmt.Errorf("recovered %v", x)
		}
		return nil
	}()
	panic("boom")
}

func order() (s string) {
	defer func() string { s += "1"; return s }()
	defer func() (int, error) { s += "2"; return 0, nil }()
	defer func(n int) error { s += fmt.Sprint(n); return nil }(3)
	defer (func() bool { s += "4"; return true })()
	defer func(a, b string) (string, string) { s += a + b; return b, a }("5", "6")
	return "r"
}

func goes() int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	sum := 0
	for i := 1; i <= 3; i++ {
		wg.Add(3)
		go func() int { defer wg.Done(); mu.Lock(); sum += i; mu.Unlock(); return i }()
		go func(n int) error { defer wg.Done(); mu.Lock(); sum += n * 10; mu.Unlock(); return nil }(i)
		go func(n int) (int, error) {
			defer wg.Done()
			mu.Lock()
			sum += n * 100
			mu.Unlock()
			return n, errors.New("x")
		}(i)
	}
	wg.Wait()
	return sum
}

type T struct{ n int }

func (t *T) m() (out int) {
	defer func() *T { t.n++; out = t.n; return t }()
	return 0
}

func argTime() (r string) {
	x := 1
	defer func(a int) string { r += fmt.Sprint(a, x); return r }(x)
	x = 2
	return "v"
}

func gen[E any](v E) (out E) {
	defer func() E { out = v; return v }()
	var zero E
	return zero
}

func iface() (e error) {
	defer func() error { e = errors.New("late"); return e }()
	return nil
}

func nestedPanic() (s string) {
	defer func() {
		if x := recover(); x != nil {
			s = fmt.Sprint("outer ", x)
		}
	}()
	defer func() int { panic("inner") }()
	return "none"
}

func loop() (s string) {
	for i := 0; i < 3; i++ {
		defer func() int { s += fmt.Sprint(i); return i }()
	}
	return ""
}

func retFunc() (n int) {
	defer func() func() { n = 5; return func() { n = 6 } }()
	return 1
}

func goResult() string {
	ch := make(chan string, 2)
	type res struct{ A int }
	go func() res { ch <- "s"; return res{1} }()
	go func(xs ...int) int { ch <- fmt.Sprint(len(xs)); return 0 }(1, 2)
	a, b := <-ch, <-ch
	if a > b {
		a, b = b, a
	}
	return a + b
}

func main() {
	fmt.Println(1, named(), rec())
	fmt.Println(2, order(), goes())
	t := &T{}
	fmt.Println(3, t.m(), t.m(), t.n, argTime())
	fmt.Println(4, gen(7), gen("g"), iface(), nestedPanic())
	fmt.Println(5, loop(), retFunc(), goResult())
}
