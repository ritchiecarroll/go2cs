// The line runtime.Caller names for a call that passes a literal to an any parameter, beside calls that do not.
package main

import (
	"bytes"
	"fmt"
	"log"
	"runtime"
	"strings"
)

var lines []string

func rec(name string) int {
	pc := make([]uintptr, 8)
	n := runtime.Callers(3, pc)
	fs := runtime.CallersFrames(pc[:n])
	s := name
	for {
		f, more := fs.Next()
		if strings.HasPrefix(f.Function, "runtime.") {
			break
		}
		s += fmt.Sprint(" ", strings.TrimPrefix(f.Function, "main."), ":", f.Line)
		if !more {
			break
		}
	}
	lines = append(lines, s)
	return len(lines)
}

func entry(v any, n int) int        { return rec(fmt.Sprint("entry", n)) }
func plain(v string, n int) int     { return rec(fmt.Sprint("plain", n)) }
func inner(v any, n int) int        { return rec(fmt.Sprint("inner", n)) }
func outer(v any, n int) int        { return rec(fmt.Sprint("outer", n)) }
func many(n int, vs ...any) int     { return rec(fmt.Sprint("many", n)) }
func two(a, b any, n int) int       { return rec(fmt.Sprint("two", n)) }
func generic[T any](v T, n int) int { return rec(fmt.Sprint("generic", n)) }

type T struct{ id int }

func (t T) m(v any, n int) int   { return rec(fmt.Sprint("T.m", n)) }
func (t *T) pm(v any, n int) int { return rec(fmt.Sprint("T.pm", n)) }

type I interface{ m(v any, n int) int }

const named = "a constant"

func show(n int, f func()) {
	lines = nil
	f()
	fmt.Printf("%04d %s\n", n, strings.Join(lines, " | "))
}

func u0001() {
	x := "variable"
	a, b := entry("literal", 1),
		entry(x, 2)
	c, d := entry(x, 3),
		entry("literal", 4)
	_, _, _, _ = a, b, c, d
}

func u0002() {
	x, y := "x", 5
	s := entry(x, 1) +
		entry("a", 2) +
		entry(y, 3) +
		entry("b", 4) +
		entry(6, 5) + entry(x, 6)
	_ = s
}

func u0003() {
	r := outer(
		inner("a", 1),
		2)
	r += outer(inner("b", 3), 4)
	r += outer(
		"literal",
		inner(
			r,
			5),
	)
	_ = r
}

func u0004() {
	t := T{1}
	f := t.m
	g := (&t).pm
	h := T.m
	var i I = t
	_ = f("lit", 1) +
		f(t, 2) +
		g("lit", 3) +
		h(t, "lit", 4) +
		i.m("lit", 5) +
		t.m(
			"lit", 6) +
		t.pm(named, 7)
}

func u0005() {
	x := 1
	_ = many(1, "a", 1,
		2) +
		many(2) +
		many(3, x,
			x) +
		many(4,
			"only") +
		many(5, []any{"a", 1}...)
}

func u0006() {
	var buf bytes.Buffer
	l := log.New(&buf, "", log.Lshortfile)
	x := 2
	l.Println("one",
		2)
	l.Printf("%s %d",
		"two", 3)
	l.Println(x)
	l.Print("three ", x,
		" four")
	log.SetOutput(&buf)
	log.SetFlags(log.Lshortfile)
	log.Println("std",
		x)
	log.Printf("std %d %s", 1,
		"lit")
	lines = append(lines, strings.ReplaceAll(strings.TrimSpace(buf.String()), "\n", " | "))
}

func u0007() {
	x := "v"
	_ = plain("lit", 1) +
		plain(x, 2) +
		entry(x, 3) +
		generic("lit", 4) +
		generic(x, 5) +
		entry(nil, 6) +
		entry(named, 7) +
		entry(1.5, 8) +
		entry('r', 9) +
		entry(T{2}, 10) +
		entry(&x, 11) +
		entry(true, 12)
}

func u0008() {
	x := "v"
	if entry("c", 1) > 0 &&
		entry(x, 2) > 0 &&
		entry("d", 3) > 0 {
		lines = append(lines, "if")
	}
	s := []int{entry("a", 4),
		entry(x, 5),
		entry("c", 6)}
	m := map[string]int{
		"k": entry("v", 7),
		"l": entry(x, 8),
	}
	_, _ = s, m
	for i := entry("for", 9); i < entry("cond", 10) &&
		i < 0; i++ {
	}
	switch entry("switch", 11) {
	case entry(x, 12),
		entry("case", 13):
	}
}

func u0009() int {
	defer entry("deferred", 1)
	defer func() {
		entry("in a deferred literal",
			2)
	}()
	done := make(chan int)
	go func() {
		done <- entry("in a goroutine", 3) +
			entry("second", 4)
	}()
	<-done
	f := func() int {
		return entry("closure", 5) +
			entry("closure", 6)
	}
	return f() +
		two("a", "b", 7) +
		two("a",
			f, 8)
}

func u0010() {
	_ = entry("same line", 1) + entry("same line", 2) + inner("same line", 3)
	_ = entry(fmt.Sprint("nested ", 1), 4) +
		entry(fmt.Sprintf("%d",
			2), 5)
	_ = entry(
		"split",
		6,
	)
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
	show(9, func() { u0009() })
	show(10, u0010)
}
