package main

import "fmt"

type sb struct{ B []byte }

func (s *sb) String() string { s.B = append(s.B, 'x'); return string(s.B) }

func pmk(n int) *sb { return &sb{B: make([]byte, n)} }

func i(n int) int { return n }

const word = "constant"

func main() {
	s := pmk(2)
	fmt.Println(len(string(append([]byte(s.String()), "q"[:len(s.B)*0]...))[:len(pmk(62).B)*0]))
	b := []byte("z")
	b = append(b, ("ab" + "cd")[:i(3)]...)
	b = append(b, "hello"[1:i(4)]...)
	b = append(b, ("hello")[i(1):]...)
	b = append(b, word[i(2):]...)
	b = append(b, (word + "-tail")[i(6):i(10)]...)
	b = append(append(b, "x"[:i(1)]...), ("p" + "q")[i(1):]...)
	fmt.Println(string(b), len(b))
	n := copy(b, ("ab" + "cd")[:i(3)])
	n += copy(b[i(4):], "wxyz"[i(2):])
	fmt.Println(string(b), n)
}
