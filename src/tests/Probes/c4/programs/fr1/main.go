package main

import (
	"errors"
	"fmt"
	"io"
	"runtime"
	"runtime/debug"
	"strings"
)

type Big [200]byte
type P struct{ a, b int }
type Str string
type I32 int32
type M interface{ Foo() }
type R struct{}

func (R) Read(p []byte) (int, error) { return 0, nil }

func frames() string {
	pcs := make([]uintptr, 64)
	fr := runtime.CallersFrames(pcs[:runtime.Callers(3, pcs)])
	var out []string
	for {
		f, more := fr.Next()
		out = append(out, fmt.Sprintf("%s:%s:%d", f.Function[strings.LastIndex(f.Function, "/")+1:], f.File[strings.LastIndex(f.File, "/")+1:], f.Line))
		if !more || f.Function == "main.main" {
			break
		}
	}
	return strings.Join(out, " ")
}

func printed() string {
	var out []string
	for i, l := range strings.Split(string(debug.Stack()), "\n") {
		if i == 0 || l == "" || strings.HasPrefix(l, "\t") {
			continue
		}
		if k := strings.LastIndex(l, "("); k > 0 {
			l = l[:k]
		}
		out = append(out, l)
	}
	return strings.Join(out, " ")
}

func do(name string, f func()) {
	defer func() {
		r := recover()
		fmt.Println(name, r)
		fmt.Println("  ", frames())
		fmt.Println("  ", printed())
	}()
	f()
}

func main() {
	s, a, str := []int{1, 2}, [3]int{}, "abc"
	n, neg := 5, -1
	var x any = 1
	var nx any
	var e error = errors.New("x")
	var ne error
	var rd io.Reader = R{}
	ps := &s
	do("index slice", func() { fmt.Println(s[n]) })
	do("index negative", func() { fmt.Println(s[neg]) })
	do("index array", func() { fmt.Println(a[n]) })
	do("index string", func() { fmt.Println(str[n]) })
	do("index store", func() { s[n] = 1 })
	do("index pointer", func() { (*ps)[n]++ })
	do("index u8", func() { fmt.Println(s[uint8(n)]) })
	do("slice high", func() { fmt.Println(s[:n]) })
	do("slice low", func() { fmt.Println(s[n-4 : n-4 : n]) })
	do("slice order", func() { fmt.Println(s[n-3 : n-4]) })
	do("slice string", func() { fmt.Println(str[n:]) })
	do("slice array", func() { fmt.Println(a[:n]) })
	do("convert", func() { fmt.Println([3]int(s)) })
	do("convert ptr", func() { fmt.Println((*[3]int)(s)) })
	do("shift", func() { fmt.Println(1 << neg) })
	do("assert E", func() { fmt.Println(x.(string)) })
	do("assert E nil", func() { fmt.Println(nx.(string)) })
	do("assert I", func() { fmt.Println(e.(*P2)) })
	do("assert I nil", func() { fmt.Println(ne.(*P2)) })
	do("assert E2I", func() { fmt.Println(x.(M)) })
	do("assert E2I nil", func() { fmt.Println(nx.(M)) })
	do("assert I2I", func() { fmt.Println(rd.(io.Writer)) })
	do("assert I2I nil", func() { fmt.Println(ne.(fmt.Stringer)) })
	do("map string", func() { var m map[string]int; m["a"] = 1 })
	do("map named", func() { var m map[Str]int; m["a"] = 1 })
	do("map int", func() { var m map[int]int; m[1] = 1 })
	do("map int32", func() { var m map[I32]string; m[1] = "a" })
	do("map uint32", func() { var m map[uint32]bool; m[1] = true })
	do("map ptr", func() { var m map[*int]int; m[&n] = 1 })
	do("map chan", func() { var m map[chan int]int; m[nil] = 1 })
	do("map byte", func() { var m map[byte]int; m[1] = 1 })
	do("map bool", func() { var m map[bool]int; m[true] = 1 })
	do("map float", func() { var m map[float64]int; m[1] = 1 })
	do("map struct", func() { var m map[P]int; m[P{}] = 1 })
	do("map one-field", func() { var m map[struct{ a int }]int; m[struct{ a int }{1}] = 1 })
	do("map arr4", func() { var m map[[4]byte]int; m[[4]byte{}] = 1 })
	do("map any", func() { var m map[any]int; m[1] = 1 })
	do("map big", func() { var m map[string]Big; m["a"] = Big{} })
	do("map 128", func() { var m map[int][128]byte; m[1] = [128]byte{} })
	do("map 129", func() { var m map[int][129]byte; m[1] = [129]byte{} })
	do("map incr", func() { var m map[string]int; m["a"]++ })
	do("map append", func() { var m map[string][]int; m["a"] = append(m["a"], 1) })
	do("close closed", func() { c := make(chan int); close(c); close(c) })
	do("close nil", func() { var c chan int; close(c) })
	do("send closed", func() { c := make(chan int); close(c); c <- 1 })
	do("select send closed", func() {
		c := make(chan int)
		close(c)
		select {
		case c <- 1:
		default:
		}
	})
	do("select two", func() {
		c, d := make(chan int), make(chan int)
		close(c)
		select {
		case c <- 1:
		case <-d:
		}
	})
	do("make len", func() { fmt.Println(len(make([]int, neg))) })
	do("make cap", func() { fmt.Println(len(make([]int, 1, neg))) })
	do("make chan", func() { fmt.Println(len(make(chan int, neg))) })
	do("unhashable", func() { m := map[any]int{}; m[s] = 1 })
	do("compare", func() { var y any = s; fmt.Println(y == y) })
	do("nil deref", func() { var p *P; fmt.Println(p.b) })
	do("nil func", func() { var f func(); f() })
	do("divide", func() { fmt.Println(n / (neg + 1)) })
	do("modulo", func() { fmt.Println(n % (neg + 1)) })
	do("explicit", func() { panic(e) })
	do("panic nil", func() { panic(nil) })
	do("library", func() { fmt.Println(strings.Repeat("a", neg)) })
	do("iface method", func() { ne.Error() })
}

type P2 struct{}

func (*P2) Error() string { return "p2" }
