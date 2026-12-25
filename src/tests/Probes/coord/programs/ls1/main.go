package main

import "fmt"

type S struct {
	A int
	B string
}

var log []string

func (s S) String() string { log = append(log, "String"); return s.B }

func pmk(n int) *S { log = append(log, "pmk"); return &S{n, "ab"} }

func i(n int) int { log = append(log, fmt.Sprint("i", n)); return n }

func f1(s S) string { return string(append([]byte(s.String()), "q"[:len(s.B)*0]...))[:len(pmk(62).B)*0] }

func f2(s S) string { return string(append([]byte(s.String()), "qr"[:i(1)]...)) }

func f3(s S) string { return string(append(append([]byte(s.String()), "xyz"[i(1):]...), "w"...)) }

func f4(s S) int { return len("hello"[:i(3)]) + copy(make([]byte, 4), "abc"[i(1):]) }

func f5(s S) (string, int) { return s.String() + "hello"[i(1):i(3)], i(4) }

func f6(s S) []byte { return append([]byte(s.String()), ("ab" + "cd")[:i(3)]...) }

const word = "constant"

func f7(s S) []byte { return append([]byte(s.String()), word[:i(3)]...) }

func f8(s S) byte { return s.String()[0] + "xyz"[i(1)] }

func main() {
	s := S{3, "str"}
	fmt.Printf("%q %q %q %v\n", f1(s), f2(s), f3(s), f4(s))
	fmt.Println(f5(s))
	fmt.Printf("%s %s %v\n", f6(s), f7(s), f8(s))
	fmt.Println(log)
}
