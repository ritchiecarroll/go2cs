// Struct fields and a receiver named like builtins.
package main

import "fmt"

type S struct{ len, cap, nil, true, string, int, error, any, iota, new, make int }

func (s S) sum() int {
	return s.len + s.cap + s.nil + s.true + s.string + s.int + s.error + s.any + s.iota + s.new + s.make
}
func (len S) first() int { return len.len }
func (s S) len2() int    { return len("builtin") + s.len }

func main() {
	s := S{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	s.nil++
	s.true += s.len
	p := &s
	p.new = p.make * 2
	fmt.Println(s.sum(), s.first(), s.len2(), s.len, s.nil, s.true, s.any, s.new, S{len: 1, nil: 2, true: 3}, fmt.Sprintf("%+v", S{string: 4, error: 5}))
}
