package main

import "fmt"

type Session struct{ n int }

func (s *Session) stdin()  { s.n += 1 }
func (s *Session) stdout() { s.n += 10 }

func (s Session) show() string { return fmt.Sprint("n=", s.n) }

func recvParen(c chan interface{}) {
	m, ok := (<-c)
	fmt.Println(m, ok)
	var m2, ok2 = (<-c)
	fmt.Println(m2, ok2)
	mm := map[string]int{"a": 1}
	v, found := (mm["a"])
	fmt.Println(v, found)
	var x any = 3
	i, isInt := (x.(int))
	fmt.Println(i, isInt)
}

func main() {
	c := make(chan interface{}, 2)
	c <- "hi"
	close(c)
	recvParen(c)

	s := &Session{}
	type F func(*Session)
	for _, setup := range []F{(*Session).stdin, (*Session).stdout} {
		setup(s)
	}
	var g F = (*Session).stdin
	g(s)
	type V func(Session) string
	var h V = Session.show
	fmt.Println(s.n, h(*s))
}
