package main

import "fmt"

type F func(int) int

func (f F) Or(n int) int {
	if f == nil {
		return -n
	}
	return f(n)
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	f()
}

func main() {
	var nf F
	p := &nf
	try("call", func() { fmt.Println("call", p.Or(1)) })
	try("expr", func() { mv := (*F).Or; fmt.Println("expr", mv(p, 2)) })
	try("expr direct", func() { fmt.Println("expr direct", (*F).Or(p, 3)) })
	try("value", func() { b := p.Or; fmt.Println("value", b(4)) })
	try("deref", func() { fmt.Println("deref", (*p).Or(5)) })
	try("defer", func() { defer p.Or(6); fmt.Println("defer") })
	q := *p
	try("copy", func() { fmt.Println("copy", q == nil, *p == nil) })
}
