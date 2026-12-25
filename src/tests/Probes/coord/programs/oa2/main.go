package main

import "fmt"

var log []string

func i(n int) int { log = append(log, fmt.Sprint("i", n)); return n }

func pair(a int) (int, int) { log = append(log, fmt.Sprint("pair", a)); return a, a + 1 }

func vs(xs ...int) int { log = append(log, fmt.Sprint("vs", xs)); return len(xs) }

type S struct{ A int }

func mk(n int) S { log = append(log, fmt.Sprint("mk", n)); return S{n} }

func pmk(n int) *S { log = append(log, fmt.Sprint("pmk", n)); return &S{n} }

func (s S) show(n int) {}

func (s S) two(a, b int) {}

func (s *S) pshow(n int) {}

func fn(n int) func(int) { log = append(log, fmt.Sprint("fn", n)); return func(int) {} }

func out(name string) { fmt.Println(name, log); log = nil }

func plain()    { mk(1).show(vs(pair(i(2)))); out("plain") }
func deferred() { defer mk(1).show(vs(pair(i(2)))); out("defer, value receiver") }
func deferp()   { defer pmk(1).pshow(vs(pair(i(2)))); out("defer, pointer receiver") }
func defer2()   { defer mk(1).two(pair(i(2))); out("defer, all arguments spread") }
func defer3()   { defer mk(1).two(i(3), vs(pair(i(2)))); out("defer, two arguments") }
func deferf()   { defer fn(1)(vs(pair(i(2)))); out("defer, func value from a call") }
func deferv()   { defer S{i(1)}.show(vs(pair(i(2)))); out("defer, composite receiver") }
func defern()   { defer mk(1).show(vs(i(2))); out("defer, no spread") }

func gone() {
	c := make(chan bool)
	go func(int) { c <- true }(vs(pair(i(2))))
	<-c
	out("go, literal")
	go mk(1).show(vs(pair(i(2))))
	out("go, value receiver")
}

func main() {
	plain()
	deferred()
	deferp()
	defer2()
	defer3()
	deferf()
	deferv()
	defern()
	gone()
}
