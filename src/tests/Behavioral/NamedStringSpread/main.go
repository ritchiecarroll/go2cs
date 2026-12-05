package main

import "fmt"

// Path is a defined string spread into a byte slice, as golang.org/x/text's
// internal/catmsg Raw is: append(buf, r...).
type Path string

type Paths []Path

func (p Path) appendTo(buf []byte) []byte {
	return append(buf, p...)
}

func appendAll[S ~string](buf []byte, s S) []byte {
	return append(buf, s...)
}

func main() {
	buf := []byte("a")
	p := Path("bc")
	buf = append(buf, p...)
	fmt.Println(string(buf), len(buf))

	buf = append(buf, Path("")...)
	fmt.Println(string(buf), len(buf))

	var empty Path
	fmt.Println(len(append([]byte("z"), empty...)))

	buf = p.appendTo(buf[:1])
	fmt.Println(string(buf))

	var out []byte
	for _, q := range (Paths{"x", "yz", "é"}) {
		out = append(out, q...)
	}
	fmt.Println(string(out), len(out))

	out = appendAll(out[:0], Path("generic"))
	fmt.Println(string(out))

	fmt.Println(string(append([]byte(p), p...)))
}
