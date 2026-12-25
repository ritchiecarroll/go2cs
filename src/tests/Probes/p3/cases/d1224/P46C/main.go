package main

import "fmt"

var trace []string

func n(i int) int         { trace = append(trace, fmt.Sprint("n", i)); return i }
func buf(s string) []byte { trace = append(trace, "buf "+s); return []byte(s) }

const c = "constant"

type bs []byte

func ret() []byte { return append(buf("r"), "return"[n(3):]...) }

func main() {
	b := []byte("x")
	// 1: in place, sliced twice, in parentheses, joined
	b = append(b, "abcdef"[1:3]...)
	b = append(b, "abcdef"[1:][1:3]...)
	b = append(b, ("abcdef")[4:]...)
	b = append(b, ("ab" + "cd")[1:3]...)
	b = append(b, ("ab" + "cd" + `e"f`)[3:]...)
	fmt.Println(1, string(b))
	// 2: the order of the operands: calls after and inside the literal's slice
	b = append(buf("p"), "abcdef"[n(1):n(3)]...)
	fmt.Println(2, string(b), trace)
	trace = nil
	b = append(append(buf("q"), "abcdef"[:n(2)]...), "uvw"[n(1):]...)
	fmt.Println(2, string(b), trace)
	trace = nil
	// 3: forms that are no literal sliced in place
	s := "variable"
	b = append(b[:0], s[1:3]...)
	b = append(b, c[1:3]...)
	b = append(b, ("ab" + s)[1:4]...)
	b = append(b, string([]byte("lit"))[1:]...)
	b = append(b, "tail"...)
	b = append(b, ("ab" + "cd")...)
	fmt.Println(3, string(b))
	// 4: escapes, a raw literal, bytes that are no UTF-8, a defined slice
	var d bs
	d = append(d, "a\tb\"c"[1:4]...)
	d = append(d, `raw\n"q"`[2:6]...)
	d = append(d, "héllo"[1:3]...)
	d = append(d, "\x00\xff\u00e9"[1:]...)
	d = append(d, ("a\\" + "\"b")[1:3]...)
	fmt.Println(4, []byte(d), len(d))
	// 5: in a closure, a return, a deferred literal, a go statement
	f := func(p []byte) []byte { return append(p, "closure"[n(2):]...) }
	fmt.Println(5, string(f(nil)), string(ret()), len(trace))
	defer func() { fmt.Println(5, string(append([]byte("d:"), "deferred"[n(0):n(3)]...))) }()
	done := make(chan []byte)
	go func() { done <- append(buf("g"), ("go" + "ne")[n(1):]...) }()
	fmt.Println(5, string(<-done))
	// 6: copy and len take the string forms too
	dst := make([]byte, 3)
	k := copy(dst, "abcdef"[n(2):])
	fmt.Println(6, k, string(dst), len("abcdef"[1:4]), string(append([]byte(nil), "abc"[len("a"):]...)))
}
