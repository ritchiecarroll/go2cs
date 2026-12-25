package main

import (
	"fmt"
	"iter"
	"runtime"
	"strings"
)

func line() int { _, _, l, _ := runtime.Caller(1); return l }
func name() string { pc, _, _, _ := runtime.Caller(1); return runtime.FuncForPC(pc).Name() }

type B struct{ ls []int }

func (b *B) On(int) *B { _, _, l, _ := runtime.Caller(1); b.ls = append(b.ls, l); return b }

func seq() iter.Seq[int] { return func(y func(int) bool) { _ = y(1) && y(2) } }
func f() {
	for x := range seq() {
		defer func() {}()
		fmt.Println("kept", x, name())
	}
	for x := range seq() {
		fmt.Println("call", x, name())
	}
}

func main() {
	fmt.Println(line())
	b := (&B{}).
		On(1).
		On(2)
	fmt.Println(b.ls)
	f()
	c := make(chan int)
	go func() { <-c }()
	runtime.Gosched()
	buf := make([]byte, 1<<16)
	s := string(buf[:runtime.Stack(buf, true)])
	fmt.Println(strings.Count(s, "goroutine ") >= 2, strings.Contains(s, "stack unavailable"))
}
