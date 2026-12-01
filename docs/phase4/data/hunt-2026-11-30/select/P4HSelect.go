package main

import (
	"fmt"
	"time"
)

var trace []string

func ch(name string, c chan int) chan int { trace = append(trace, "ch:"+name); return c }
func val(name string, v int) int          { trace = append(trace, "val:"+name); return v }

func main() {
	c := make(chan int, 1)
	c <- 1
	select {
	case v := <-c:
		fmt.Println("1 recv", v)
	default:
		fmt.Println("1 default")
	}
	select {
	case v := <-c:
		fmt.Println("2 recv", v)
	default:
		fmt.Println("2 default")
	}
	select {
	case c <- 2:
		fmt.Println("3 sent", len(c))
	default:
		fmt.Println("3 full")
	}
	select {
	case c <- 3:
		fmt.Println("4 sent")
	default:
		fmt.Println("4 full", len(c), <-c)
	}

	d := make(chan string)
	close(d)
	select {
	case v, ok := <-d:
		fmt.Printf("5 closed %q %v\n", v, ok)
	}

	var nc chan int
	select {
	case <-nc:
		fmt.Println("6 nil recv")
	case nc <- 1:
		fmt.Println("6 nil send")
	default:
		fmt.Println("6 nil default")
	}

	blk := make(chan int)
	select {
	case <-blk:
		fmt.Println("7 blk")
	case <-time.After(10 * time.Millisecond):
		fmt.Println("7 timeout")
	}

	data := make(chan int)
	done := make(chan struct{})
	go func() {
		for i := 0; i < 5; i++ {
			data <- i
		}
		close(done)
	}()
	sum := 0
loop:
	for {
		select {
		case v := <-data:
			sum += v
		case <-done:
			break loop
		}
	}
	fmt.Println("8 sum", sum)

	r := make(chan int, 1)
	select {
	case ch("a", nil) <- val("a", 1):
		fmt.Println("9 a")
	case v := <-ch("b", r):
		fmt.Println("9 b", v)
	case ch("c", r) <- val("c", 3):
		fmt.Println("9 c chosen", <-r)
	}
	fmt.Println("9 trace", trace)

	m := map[string]int{}
	var ok bool
	e := make(chan int, 1)
	e <- 7
	select {
	case m["k"], ok = <-e:
	}
	fmt.Println("10", m, ok)
	close(e)
	select {
	case m["z"], ok = <-e:
	}
	fmt.Println("10b", m, ok)

	f := make(chan int, 1)
	f <- 1
	for i := 0; i < 2; i++ {
		select {
		case <-f:
			if i == 0 {
				break
			}
			fmt.Println("11 unreached")
		default:
			fmt.Println("11 default", i)
		}
	}

	// A goroutine blocked in a select on two channels is woken by either.
	a, b := make(chan int), make(chan int)
	res := make(chan string)
	for k := 0; k < 2; k++ {
		go func() {
			select {
			case v := <-a:
				res <- fmt.Sprint("a", v)
			case v := <-b:
				res <- fmt.Sprint("b", v)
			}
		}()
	}
	a <- 1
	b <- 2
	got := []string{<-res, <-res}
	if got[0] > got[1] {
		got[0], got[1] = got[1], got[0]
	}
	fmt.Println("12", got)

	// select send with a blocked receiver goroutine waiting
	s := make(chan int)
	recvd := make(chan int)
	go func() { recvd <- <-s }()
	select {
	case s <- 42:
	case <-time.After(time.Second):
		fmt.Println("13 timeout")
	}
	fmt.Println("13", <-recvd)

	// a closed channel and a ready buffered channel: count only that both fire over many tries
	cl := make(chan int)
	close(cl)
	buf := make(chan int, 100)
	for i := 0; i < 100; i++ {
		buf <- i
	}
	nClosed, nBuf := 0, 0
	for i := 0; i < 100; i++ {
		select {
		case <-cl:
			nClosed++
		case <-buf:
			nBuf++
		}
	}
	fmt.Println("14 both chosen", nClosed > 0 && nBuf > 0, nClosed+nBuf)

	// select inside a loop with continue and a timer channel
	tm := time.NewTimer(5 * time.Millisecond)
	ticks := 0
	for {
		select {
		case <-tm.C:
			fmt.Println("15 timer, polls>0:", ticks > 0)
			goto out
		default:
			ticks++
			time.Sleep(time.Millisecond)
			continue
		}
	}
out:
	fmt.Println("end")
}
