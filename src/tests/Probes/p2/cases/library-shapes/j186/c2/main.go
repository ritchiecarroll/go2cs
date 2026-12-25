package main

import "fmt"

type name string

const greet name = "greeting"

func i(n int) int { return n }

func add(b []byte, s ...byte) []byte { return append(b, s...) }

func gen[S ~string](b []byte, s S) []byte { return append(b, s[i(1):]...) }

func main() {
	var b []byte
	b = append(b, greet[i(1):i(3)]...)
	b = append(b, (greet + "s")[i(6):]...)
	b = add(b, []byte("lit"[i(1):])...)
	b = gen(b, "generic")
	b = append(b, "\xff\x00é"[i(0):i(3)]...)
	b = append(b, `raw "q"
line`[i(2):]...)
	var c []byte
	c = append(c, "abc"[i(3):]...)
	fmt.Printf("%q %v %d\n", b, c == nil, len(c))
	defer func() { fmt.Println(recover(), string(b[:2])) }()
	b = append(b, ("ab" + "cd")[:i(9)]...)
	fmt.Println("no")
}

func init() {
	var b []byte
	b = append(b, "abcdef"[i(1):][:i(3)]...)
	b = append(append([]byte(string(b)), "q\"u8[z"[:len(b)]...), ("(" + ") + \"x\"")[len(b)-1:]...)
	b = append(b, ("ab" + "\xff")[i(1):]...)
	fmt.Printf("%q\n", b)
	go func(b []byte) {}(append(b, ("x" + "y")[i(1):]...))
	defer fmt.Println(string(append(b, "zw"[i(1):]...)))
}
