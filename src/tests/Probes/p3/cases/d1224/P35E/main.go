// Named maps with a directional channel type as key, value or inside.
package main

import (
	"fmt"
	"sort"
)

type Sinks map[chan<- int]string
type Srcs map[<-chan int]int
type Both map[<-chan string]chan<- string
type Nested map[string]map[chan<- int][]<-chan int
type ByChan map[chan int]<-chan int
type Fn map[<-chan int]func(chan<- int) <-chan int

func (s Sinks) names() []string {
	var out []string
	for _, n := range s {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func (s Srcs) total() (t int) {
	for c, w := range s {
		t += <-c * w
	}
	return
}

func main() {
	a, b := make(chan int, 1), make(chan int, 1)
	sinks := Sinks{a: "a", b: "b"}
	sinks[a] = "A"
	for c := range sinks {
		c <- len(sinks[c])
	}
	srcs := Srcs{a: 2}
	srcs[b] = 3
	_, has := sinks[make(chan<- int)]
	fmt.Println(1, sinks.names(), len(sinks), srcs.total(), has)

	s := make(chan string, 1)
	both := Both{s: s}
	both[s] <- "x"
	var key <-chan string = s
	delete(both, key)
	fmt.Println(2, <-s, len(both), both[key] == nil)

	n := Nested{"k": {a: {b}}}
	a <- 1
	b <- 7
	by := ByChan{a: b}
	fn := Fn{a: func(c chan<- int) <-chan int { c <- 9; return b }}
	fmt.Println(3, len(n["k"][a]), <-n["k"][a][0], cap(by[a]), <-a, <-fn[a](b), fmt.Sprintf("%T %T", sinks, both))
}
