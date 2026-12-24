// DeferredLiteralResult calls function literals that have results by `defer` and `go`, with and without arguments. Go discards
// the results. graphql-go's printer defers one that recovers, `defer func() interface{} { ... }()`.
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
)

func Print(v any) (printed any) {
	defer func() any {
		if r := recover(); r != nil {
			return fmt.Sprintf("%v", v)
		}
		printed = "seen"
		return printed
	}()
	printed = 1
	return printed
}

func two() (n int) {
	defer func() (int, error) { n++; return n, nil }()
	defer func(k int) int { n += k; return n }(5)
	return 1
}

func recovers() (s string) {
	defer func() any {
		if r := recover(); r != nil {
			s = fmt.Sprint("got ", r)
			return r
		}
		return nil
	}()
	panic("p")
}

func gos() int {
	c := make(chan int, 2)
	go func() int { c <- 1; return 1 }()
	go func(k int) (int, any) { c <- k; return k, nil }(2)
	return <-c + <-c
}

type closer struct{ log *[]string }

func (c closer) Close() error { *c.log = append(*c.log, "closed"); return errors.New("late") }

func onlyNil(log *[]string) {
	defer func(s string) error { *log = append(*log, s); return nil }("nil")
	defer func(c closer) error {
		if err := c.Close(); err != nil {
			return fmt.Errorf("w: %w", err)
		}
		return nil
	}(closer{log})
	defer func(s string, n int) (string, error) { *log = append(*log, strings.Repeat(s, n)); return s, nil }("r", 2)
	defer func(n int) any {
		if n > 1 {
			return n
		}
		return "s"
	}(1)
	defer func(n int) *closer { return nil }(1)
	defer func(n int) []int { return nil }(1)
	defer func(n int) int64 { return 1 }(1)
	defer func(n int) (r error) { r = errors.New("x"); *log = append(*log, r.Error()); return }(1)
	defer func(n int) fmt.Stringer { panic("in deferred") }(1)
	defer func(n int) error { *log = append(*log, fmt.Sprint(recover())); return nil }(1)
}

type T struct{ n int }

func (t *T) run() (s string) {
	defer func() *T { t.n++; s += fmt.Sprint(t.n); return t }()
	defer func() func() int { return func() int { return t.n } }()
	defer func() (a, b int) {
		defer func() error { a = 5; return nil }()
		s += fmt.Sprint(a)
		return a, b
	}()
	defer func() struct{ x int } { return struct{ x int }{1} }()
	defer (func() [2]int { t.n = 10; return [2]int{} })()
	return "r"
}

func generic[V any](v V, out *[]string) {
	defer func() V { *out = append(*out, fmt.Sprintf("%T", v)); return v }()
	defer func(w V) (V, error) { *out = append(*out, fmt.Sprint(w)); return w, nil }(v)
}

func variadic() (s string) {
	defer func(a ...string) error { s = strings.Join(a, "+"); return nil }()
	defer func(a ...string) error { s = strings.Join(a, "+"); return nil }("a", "b")
	return ""
}

func loop() (s string) {
	for i := range 3 {
		defer func() string { s += fmt.Sprint(i); return s }()
	}
	return
}

func spawn() int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	n := 0
	add := func(k int) { mu.Lock(); n += k; mu.Unlock() }
	wg.Add(6)
	go func() error { defer wg.Done(); add(1); return nil }()
	go func(k int) error { defer wg.Done(); add(k); return nil }(10)
	go func(k, l int) (any, error) { defer wg.Done(); add(k * l); return nil, nil }(10, 10)
	go func() (r any) {
		defer wg.Done()
		defer func() any { r = recover(); add(1000); return r }()
		panic("in go")
	}()
	go (func() []int { defer wg.Done(); add(10000); return nil })()
	go func(a ...int) error { defer wg.Done(); add(len(a) * 100000); return nil }(1, 2)
	wg.Wait()
	return n
}

func nested() (s string) {
	defer func() any {
		r := recover()
		s = fmt.Sprint(s, r)
		defer func() any { s += fmt.Sprint(recover()); return nil }()
		panic("two")
	}()
	panic("one")
}

func more() {
	var out []string
	generic(1.5, &out)
	generic("g", &out)
	fmt.Println((&T{}).run(), out, variadic(), loop(), spawn(), nested())
	if f, err := os.Open(os.DevNull); err == nil {
		defer func() error { fmt.Println("closing"); return f.Close() }()
	}
}

func main() {
	fmt.Println(Print(3), two(), recovers(), gos())
	var log []string
	func() { defer func() any { return recover() }(); onlyNil(&log) }()
	fmt.Println(log)
	more()
}
