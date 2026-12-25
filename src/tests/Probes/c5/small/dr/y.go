package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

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
	if len(os.Args) > 1 {
		if os.Args[1] == "go" {
			go func() error { panic("goroutine") }()
			select {}
		}
		defer func() error { panic("deferred") }()
	}
}
