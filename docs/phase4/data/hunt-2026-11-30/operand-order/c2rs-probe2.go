package main

import (
	"fmt"
	"strings"
)

var log []string

func note(s string) { log = append(log, s) }
func flush(tag string, v any) {
	fmt.Println(tag+":", strings.Join(log, ","), v)
	log = nil
}

var s = []int{10, 20}
var m = map[int]int{0: 10}
var str = "ab"
var arr = [2]int{10, 20}
var ss = [][]int{{10}, {20}}
var ms = map[int][]int{0: {10}}
var sv struct{ x int }
var ptr = new(int)
var ifc fmt.Stringer = name("a")

type name string

func (n name) String() string { note("String"); return string(n) }

func idx() int { note("idx"); return 0 }
func g() (int, int) {
	note("g")
	s[0] = 5
	m[0] = 5
	str = "zb"
	arr[0] = 5
	ss[0] = []int{5}
	ms[0] = []int{5}
	sv.x = 5
	ptr = new(int)
	*ptr = 5
	s = append(s, 1)
	return 1, 2
}
func f(a, b int) int { note("f"); return a + b }
func fw(a, b int) int { note("fw"); s[0] = 7; return a + b }
func use(v int)       { note("use") }
func mk2() []int      { note("mk2"); return s }
func reset() {
	s = []int{10, 20}
	m[0] = 10
	str = "ab"
	arr[0] = 10
	ss[0] = []int{10}
	ms[0] = []int{10}
	sv.x = 10
	ptr = new(int)
	*ptr = 10
}

func main() {
	x := m[idx()] + f(g())
	flush("map read", x)
	reset()
	x = int(str[idx()]) + f(g())
	flush("string index", x)
	reset()
	x = arr[idx()] + f(g())
	flush("array index", x)
	reset()
	x = len(s) + f(g())
	flush("len", x)
	reset()
	x = ss[idx()][0] + f(g())
	flush("slice of slice", x)
	reset()
	x = ms[idx()][0] + f(g())
	flush("map of slice", x)
	reset()
	x = sv.x + f(g())
	flush("struct value field", x)
	reset()
	x = *ptr + f(g())
	flush("pointer var", x)
	reset()
	x = mk2()[idx()] + f(g())
	flush("call result index", x)
	reset()
	x = s[idx()] + fw(g())
	flush("holder writes", x)
	reset()
	loc := 10
	gl := func() (int, int) { note("gl"); loc = 5; return 1, 2 }
	x = loc + f(gl())
	flush("captured local", x)
	reset()
	x = len(ifc.String()) + s[idx()] + f(g())
	flush("method call first", x)
	reset()
	sl := s[idx():f(g())]
	flush("slice expr", len(sl)*100+sl[0])
	reset()
	x = s[f(g())%2] + s[idx()]
	flush("spread in index", x)
	reset()
	done := make(chan bool)
	go func() {
		go use(s[idx()] + f(g()))
		done <- true
	}()
	<-done
	flush("go stmt", 0)
	reset()
	ch := make(chan int, 1)
	select {
	case ch <- s[idx()] + f(g()):
	}
	flush("select send", <-ch)
	reset()
	for i := range s[idx()] + f(g()) - 7 {
		note(fmt.Sprint("it", i))
	}
	flush("range int", 0)
	reset()
	v, ok := m[idx()+f(g())-3]
	flush("comma ok", fmt.Sprint(v, ok))
	reset()
	s[idx()], x = f(g()), s[0]
	flush("tuple assign", s[0]*100+x)
}
