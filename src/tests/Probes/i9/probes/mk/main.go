package main

import "fmt"

var sink any
var esc []int
var eschar []byte

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
}

func main() {
	l, one, two := 1<<62, 1, 2
	try("int  big len, const cap 1, stays ", func() { s := make([]int, l, 1); _ = s })
	try("int  big len, const cap 1, escapes", func() { esc = make([]int, l, 1) })
	try("int  big len, var cap 1, stays   ", func() { s := make([]int, l, one); _ = len(s) })
	try("int  big len, var cap 1, escapes ", func() { esc = make([]int, l, one) })
	m := 1 << 40
	try("int  2^40 len, var cap 2, escapes", func() { esc = make([]int, m, two) })
	try("int  2^40 len, const cap, escapes", func() { esc = make([]int, m, 2) })
	b := 1 << 33
	try("byte 2^33 len, var cap 2, escapes", func() { eschar = make([]byte, b, two) })
	try("byte 2^33 len, const cap, stays  ", func() { s := make([]byte, b, 2); _ = s })
	try("byte 2^47 len, var cap 2, escapes", func() { eschar = make([]byte, 1<<14*b, two) })
	try("byte 2^49 len, var cap 2, escapes", func() { eschar = make([]byte, 1<<16*b, two) })
	try("int  neg len, const cap, stays   ", func() { n := -1; s := make([]int, n, 1); _ = s })
	try("int  big len and cap, escapes    ", func() { esc = make([]int, l, l) })
	try("int  small len, big cap, escapes ", func() { esc = make([]int, one, l) })
}
