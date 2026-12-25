package main

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

type result struct {
	v   int
	err error
}

func sel1(n int) (out string) {
	a, b, quit := make(chan int, 1), make(chan string, 1), make(chan struct{})
	step := 0
outer:
	for {
		switch step {
		case 0:
			a <- n
		case 1:
			b <- "s"
		case 2:
			close(quit)
		}
		step++
		select {
		case v, ok := <-a:
			for i := range 5 {
				if i == v {
					out += fmt.Sprint("a", i, ok)
					continue outer
				}
			}
			out += "big"
		case s := <-b:
			switch s {
			case "s":
				if n == 2 {
					break outer
				}
				break
			}
			out += s
		case <-quit:
			out += "quit"
			return
		}
		out += "|"
	}
	return out + "broke"
}
func sel2() (out []string) {
	c := make(chan int, 3)
	var send chan<- int = c
	var recv <-chan int
	pending := []int{1, 2, 3}
	for i := 0; i < 12 && (len(pending) > 0 || recv != nil); i++ {
		var next int
		s := send
		if len(pending) > 0 {
			next = pending[0]
		} else {
			s = nil
		}
		select {
		case s <- next * 10:
			pending = pending[1:]
			if len(pending) == 0 {
				close(c)
				recv = c
			}
			out = append(out, fmt.Sprint("sent", next))
		case v, ok := <-recv:
			if !ok {
				recv = nil
				out = append(out, "closed")
				continue
			}
			out = append(out, fmt.Sprint("got", v))
		}
	}
	return
}
func retSel(c <-chan result, d time.Duration) (int, error) {
	select {
	case r := <-c:
		return r.v, r.err
	case <-time.After(d):
		return -1, errors.New("timeout")
	}
}
func deferSel() (s string) {
	c := make(chan int, 1)
	defer func() {
		select {
		case v := <-c:
			s += fmt.Sprint("drained", v)
		default:
			s += "empty"
		}
	}()
	select {
	case c <- 7:
		return "sent:"
	default:
		panic("x")
	}
}
func gotoSel(n int) (s string) {
	c := make(chan int, 1)
retry:
	select {
	case c <- n:
		s += "put "
		n--
		goto retry
	case v := <-c:
		s += fmt.Sprint("take", v, " ")
		if n > 0 {
			goto retry
		}
	}
	return
}
func fanin(cs ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, c := range cs {
		wg.Go(func() {
			for v := range c {
				out <- v
			}
		})
	}
	go func() { wg.Wait(); close(out) }()
	return out
}
func gen(vs ...int) <-chan int {
	c := make(chan int, len(vs))
	defer close(c)
	for _, v := range vs {
		c <- v
	}
	return c
}

type Srv struct {
	req  chan func()
	stop chan chan error
	n    int
}

func (s *Srv) loop() {
	for {
		select {
		case f := <-s.req:
			f()
		case r := <-s.stop:
			r <- fmt.Errorf("stopped after %d", s.n)
			return
		}
	}
}
func (s *Srv) do(i int) int {
	r := make(chan int)
	s.req <- func() { s.n += i; r <- s.n }
	return <-r
}
func lab(m [][]int) (s string) {
rows:
	for y, r := range m {
	cols:
		for x := 0; x < len(r); x++ {
			switch v := r[x]; {
			case v < 0:
				break rows
			case v == 0:
				continue rows
			case v == 1:
				x++
				continue cols
			case v == 2:
				break cols
			case v > 5:
				for {
					if v--; v < 5 {
						continue cols
					}
				}
			}
			s += fmt.Sprint(y, x, ",")
		}
		s += ";"
	}
	return
}
func block() (s string) {
	{
		s = "a"
		goto end
	}
end:
	s += "b"
sw:
	switch {
	default:
		for {
			break sw
		}
	}
	if s == "ab" {
		goto fin
	}
	s = "?"
fin:
	return
}

func main() {
	fmt.Println(sel1(3), sel1(9), sel1(2))
	fmt.Println(sel2())
	c := make(chan result, 1)
	c <- result{5, nil}
	fmt.Println(retSel(c, time.Hour))
	fmt.Println(retSel(c, time.Millisecond))
	fmt.Println(deferSel(), gotoSel(3))
	t := 0
	for v := range fanin(gen(1, 2), gen(), gen(3, 4, 5)) {
		t += v
	}
	fmt.Println(t)
	s := &Srv{req: make(chan func()), stop: make(chan chan error)}
	go s.loop()
	fmt.Println(s.do(2), s.do(3))
	e := make(chan error)
	s.stop <- e
	fmt.Println(<-e)
	fmt.Println(lab([][]int{{3, 4, 0, 9}, {1, 9, 3, 2, 3}, {9, 3}, {3, -1}, {3}}), block())
	cs := []chan int{make(chan int, 1), make(chan int, 1)}
	idx := func(i int) int { fmt.Print("i", i, " "); return i }
	cs[1] <- 4
	select {
	case v := <-cs[idx(0)]:
		fmt.Println("0", v)
	case v := <-cs[idx(1)]:
		fmt.Println("1", v)
	}
	var got [3]int
	i := 1
	cs[0] <- 8
	select {
	case got[i] = <-cs[0]:
		i = 2
	}
	x, ok := 0, true
	close(cs[0])
	select {
	case x, ok = <-cs[0]:
	}
	fmt.Println(got, i, x, ok)
	done := make(chan bool)
	var mu sync.Mutex
	var sb strings.Builder
	go func() {
		defer close(done)
		for i := range 3 {
			mu.Lock()
			fmt.Fprint(&sb, i)
			mu.Unlock()
		}
	}()
	for range done {
	}
	fmt.Println(sb.String())
	fn := make(chan func(int) (int, error), 1)
	fn <- func(i int) (int, error) { return i * 2, nil }
	r, err := (<-fn)(21)
	fmt.Println(r, err, len(fn))
	type pt struct{ x, y int }
	pc := make(chan pt, 2)
	pc <- pt{1, 2}
	pc <- pt{y: 3}
	fmt.Println((<-pc).y, <-pc)
	ac := make(chan any, 4)
	ac <- nil
	ac <- 1
	ac <- pc
	close(ac)
	for v := range ac {
		switch v := v.(type) {
		case nil:
			fmt.Print("nil ")
		case chan pt:
			fmt.Print(v == pc, cap(v), " ")
		default:
			fmt.Print(v, " ")
		}
	}
	fmt.Println()
}
