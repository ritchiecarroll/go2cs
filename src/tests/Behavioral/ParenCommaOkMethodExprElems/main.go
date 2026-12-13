// ParenCommaOkMethodExprElems guards two shapes golang.org/x/crypto/ssh reaches:
//
//   - a comma-ok right side in parentheses on an assignment (`m, ok := (<-ch)`, channel.go), whose
//     receive, map index and type assertion must keep their two-value forms; the map-index arm with an int or
//     string left side compiled and gave the second name the VALUE, evaluating the index twice;
//   - a method expression as an element of a slice or array literal of a named func type
//     (`[]F{(*Session).stdin, ...}`, session.go), which must convert to the element type.
package main

import "fmt"

type msg struct{ s string }

var calls int

func key() string {
	calls++
	return "a"
}

type Session struct{ n int }

func (s *Session) stdin()  { s.n += 1 }
func (s *Session) stdout() { s.n += 10 }

func (s Session) show() string { return fmt.Sprint("n=", s.n) }

type F func(*Session)
type V func(Session) string

func commaOk() {
	// A1: receive, declared and reassigned (the ssh line).
	ch := make(chan *msg, 1)
	ch <- &msg{"hi"}
	m, ok := (<-ch)
	fmt.Println("A1", m.s, ok)
	close(ch)
	m, ok = (<-ch)
	fmt.Println("A1=", m == nil, ok)

	// A2: map index with an int left side; the index runs once.
	mm := map[string]int{"a": 1}
	v, found := (mm[key()])
	fmt.Println("A2", v, found, calls)
	v, found = (mm["zz"])
	fmt.Println("A2=", v, found)

	// A2s: the string twin.
	ms := map[string]string{"a": "x"}
	s, sfound := (ms[key()])
	fmt.Println("A2s", s, sfound, calls)

	// A3: type assertion with an int left side, and a string one.
	var x any = 3
	i, isInt := (x.(int))
	fmt.Println("A3", i, isInt)
	str, isStr := (x.(string))
	fmt.Println("A3s", str == "", isStr)

	// A4: a blank left side; okB must be the presence flag.
	mi := map[string]int{"a": 1}
	_, okB := (mi["zz"])
	fmt.Println("A4", okB)

	// A5: a two-result call in parentheses runs once.
	a, b := (two())
	fmt.Println("A5", a, b, twoCalls)

	// A6: the if-init form.
	if vv, ok := (mi["a"]); ok {
		fmt.Println("A6", vv, ok)
	}

	// A7: a type-parameter map.
	lv, lok := lookup(mi, "a")
	fmt.Println("A7", lv, lok)

	// Controls: a pointer left side (html/template's escape_test.go form), the var spec, and no parentheses.
	var node any = &msg{"n"}
	pm, isMsg := (node.(*msg))
	fmt.Println("C1", pm.s, isMsg)
	c := make(chan int, 1)
	c <- 12
	var m2, ok2 = (<-c)
	fmt.Println("C2", m2, ok2)
	c <- 7
	m3, ok3 := <-c
	fmt.Println("C3", m3, ok3)
}

func methodExprElems() {
	s := &Session{}

	// B1: the ssh shape, a slice of a named func type.
	for _, fn := range []F{(*Session).stdin, (*Session).stdout} {
		fn(s)
	}
	fmt.Println("B1", s.n)

	// B2: an array, and a keyed slice element.
	arr := [1]F{(*Session).stdin}
	arr[0](s)
	keyed := []F{1: (*Session).stdout}
	keyed[1](s)
	fmt.Println("B2", s.n, keyed[0] == nil)

	// B3: a value receiver into a slice of V.
	for _, f := range []V{Session.show} {
		fmt.Println("B3", f(*s))
	}

	// B4: a func-local named func type (the exact ssh form).
	s.start()
	fmt.Println("B4", s.n)

	// Controls: a map value and an assignment take the conversion already.
	mp := map[string]F{"out": (*Session).stdout}
	mp["out"](s)
	var g F = (*Session).stdin
	g(s)
	var h V = Session.show
	fmt.Println("C4", h(*s))
}

func (s *Session) start() {
	type L func(*Session)
	for _, setupFd := range []L{(*Session).stdin, (*Session).stdout} {
		setupFd(s)
	}
}

func main() {
	commaOk()
	methodExprElems()
}

var twoCalls int

func two() (int, string) {
	twoCalls++
	return 5, "five"
}

func lookup[M ~map[string]int](m M, k string) (int, bool) {
	v, ok := (m[k])
	return v, ok
}
