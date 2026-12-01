package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type key string

func main() {
	root := context.Background()
	fmt.Println("1", root, context.TODO())
	p, cancel := context.WithCancel(root)
	c1, cancel1 := context.WithCancel(p)
	defer cancel1()
	c2 := context.WithValue(c1, key("k"), "v")
	c3, cancel3 := context.WithTimeout(c2, time.Hour)
	defer cancel3()
	fmt.Println("2", c2.Value(key("k")), c3.Value(key("k")), c3.Value(key("x")), c3.Value("k"))
	fmt.Println("3", c3.Err())
	fmt.Println("4", c2)
	cancel()
	<-c3.Done()
	fmt.Println("5", c1.Err(), c2.Err(), c3.Err(), errors.Is(c3.Err(), context.Canceled))
	fmt.Println("6", context.Cause(c3), context.Cause(root))

	cc, ccancel := context.WithCancelCause(root)
	child, chc := context.WithCancel(cc)
	defer chc()
	ccancel(errors.New("boom"))
	ccancel(errors.New("second"))
	fmt.Println("7", cc.Err(), context.Cause(cc), context.Cause(child))

	d, dc := context.WithTimeout(root, 5*time.Millisecond)
	defer dc()
	<-d.Done()
	fmt.Println("8", d.Err(), errors.Is(d.Err(), context.DeadlineExceeded))
	_, has := d.Deadline()
	_, hasRoot := root.Deadline()
	fmt.Println("9 has deadline", has, hasRoot)
	var te interface{ Timeout() bool }
	fmt.Println("10 timeout()", errors.As(d.Err(), &te) && te.Timeout())

	tc, tcc := context.WithTimeoutCause(root, time.Millisecond, errors.New("too slow"))
	defer tcc()
	<-tc.Done()
	fmt.Println("11", tc.Err(), context.Cause(tc))

	af, afc := context.WithCancel(root)
	ran := make(chan string, 1)
	stop := context.AfterFunc(af, func() { ran <- "afterfunc ran" })
	afc()
	fmt.Println("12", <-ran, "stop after run", stop())
	af2, afc2 := context.WithCancel(root)
	stop2 := context.AfterFunc(af2, func() { fmt.Println("never") })
	fmt.Println("12b stop before", stop2(), stop2())
	afc2()
	time.Sleep(10 * time.Millisecond)

	wc := context.WithoutCancel(p)
	fmt.Println("13", wc.Err(), wc.Done() == nil, wc)

	g, gc := context.WithCancel(root)
	res := make(chan int, 5)
	for i := 0; i < 5; i++ {
		go func() { <-g.Done(); res <- i }()
	}
	time.Sleep(5 * time.Millisecond)
	gc()
	s := 0
	for i := 0; i < 5; i++ {
		s += <-res
	}
	fmt.Println("14 sum", s)

	pd, pdc := context.WithDeadline(root, time.Now().Add(-time.Second))
	defer pdc()
	fmt.Println("15", pd.Err())

	// A child of a cancelled parent is cancelled at creation.
	dead, deadc := context.WithCancel(root)
	deadc()
	kid, kidc := context.WithTimeout(dead, time.Hour)
	defer kidc()
	fmt.Println("16", kid.Err())

	// Cancel a middle node: its subtree goes, its parent and siblings stay.
	top, topc := context.WithCancel(root)
	defer topc()
	mid, midc := context.WithCancel(top)
	sib, sibc := context.WithCancel(top)
	defer sibc()
	leaf, leafc := context.WithCancel(mid)
	defer leafc()
	midc()
	fmt.Println("17", top.Err(), mid.Err(), sib.Err(), leaf.Err())

	// A select on ctx.Done with a work channel.
	work := make(chan int)
	wctx, wcancel := context.WithTimeout(root, 20*time.Millisecond)
	defer wcancel()
	go func() {
		for i := 0; ; i++ {
			select {
			case work <- i:
			case <-wctx.Done():
				close(work)
				return
			}
		}
	}()
	cnt := 0
	for range work {
		cnt++
	}
	fmt.Println("18 worked", cnt > 0, wctx.Err())

	// A custom Context type as parent.
	cp, cpc := context.WithCancel(myCtx{root})
	cpc()
	fmt.Println("19", cp.Err(), cp.Value("mine"))
	fmt.Println("end")
}

type myCtx struct{ context.Context }

func (myCtx) Value(k any) any {
	if k == "mine" {
		return "custom"
	}
	return nil
}
