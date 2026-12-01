package main

import (
	"fmt"
	"strings"
)

var log []string

func note(s string) {
	if len(log) > 200 {
		panic("runaway")
	}
	log = append(log, s)
}
func flush(tag string, v any) {
	fmt.Println(tag+":", strings.Join(log, ","), v)
	log = nil
}

var s = []int{10, 20}
var m = map[int]int{}

type T struct{ n int }

func (t T) m2(a, b int) int { note("m"); return a + b + t.n }

type St struct{ x int }

var st = &St{x: 10}

func idx() int          { note("idx"); return 0 }
func g() (int, int)     { note("g"); s[0] = 5; st.x = 5; return 1, 2 }
func g2() (int, int)    { note("g2"); return 3, 4 }
func f(a, b int) int    { note("f"); return a + b }
func h() bool           { note("h"); return false }
func h2(a, b int) (int, int) { note("h2"); return b, a }
func mk() T             { note("mk"); return T{n: 100} }
func sum(xs ...int) int { note("sum"); t := 0; for _, x := range xs { t += x }; return t }
func pick() func(int, int) int { note("pick"); return f }
func use(v int)         { note("use"); fmt.Println("use", v) }
func use2(a, b int) int { note("use2"); return a*100 + b }
func reset()            { s[0] = 10; st.x = 10 }

func ret() int { return s[idx()] + f(g()) }

func main() {
	x := s[idx()] + f(g())
	flush("1 base", x)
	reset()
	if s[idx()] > 100 && f(g()) > 0 {
		note("then")
	}
	flush("2 and-false", s[0])
	reset()
	if h() || s[idx()]+f(g()) > 0 {
		note("then")
	}
	flush("3 or", s[0])
	reset()
	n := 0
	for s[idx()]+f(g()) > 7+n {
		n++
		reset()
	}
	flush("4 for", n)
	reset()
	switch s[idx()] + f(g()) {
	case 8:
		note("eight")
	case 13:
		note("thirteen")
	}
	flush("5 switch", 0)
	reset()
	flush("6 return", ret())
	reset()
	s[idx()] = f(g())
	flush("7 store", s[0])
	reset()
	s[idx()] += f(g())
	flush("7b op-store", s[0])
	reset()
	m[idx()] = s[0] + f(g())
	flush("8 map store", m[0])
	reset()
	ch := make(chan int, 1)
	ch <- s[idx()] + f(g())
	flush("9 send", <-ch)
	reset()
	func() {
		defer use(s[idx()] + f(g()))
		note("body")
	}()
	flush("10 defer", 0)
	reset()
	x = s[idx()] + f(h2(g()))
	flush("11 nested", x)
	reset()
	x = s[idx()] + mk().m2(g())
	flush("12 method", x)
	reset()
	x = s[idx()] + sum(g())
	flush("12b variadic", x)
	reset()
	x = s[idx()] + pick()(g())
	flush("12c func value", x)
	reset()
	x = s[idx()] + f(g()) + f(g2())
	flush("13 two spreads", x)
	reset()
	x = s[idx()] + func() int { return f(g()) }()
	flush("14 literal", x)
	reset()
	a, b := s[idx()], f(g())
	flush("15 multi", a*100+b)
	reset()
	x = st.x + f(g())
	flush("17 field", x)
	reset()
	p := &s[0]
	x = *p + f(g())
	flush("17b deref", x)
	reset()
	lit := []int{s[idx()], f(g())}
	flush("18 slice lit", lit[0]*100+lit[1])
	reset()
	x = use2(s[idx()], f(g()))
	flush("18b args", x)
	reset()
	if v := s[idx()] + f(g()); v > 0 {
		note("then")
	}
	flush("19 if init", 0)
	reset()
	x = int(int64(s[idx()])) + int(f(g()))
	flush("22 conversion", x)
	reset()
	x = s[idx()] + f(g()) + s[0]
	flush("23 read after", x)
	reset()
	x = f(g()) + s[idx()]
	flush("24 spread first", x)
}
