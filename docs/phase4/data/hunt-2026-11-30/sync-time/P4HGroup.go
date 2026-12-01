package main

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// group is the errgroup shape: first error wins and cancels the shared context.
type group struct {
	wg     sync.WaitGroup
	once   sync.Once
	err    error
	cancel context.CancelCauseFunc
	sem    chan struct{}
}

func withContext(ctx context.Context) (*group, context.Context) {
	ctx, cancel := context.WithCancelCause(ctx)
	return &group{cancel: cancel}, ctx
}

func (g *group) setLimit(n int) { g.sem = make(chan struct{}, n) }

func (g *group) Go(f func() error) {
	if g.sem != nil {
		g.sem <- struct{}{}
	}
	g.wg.Add(1)
	go func() {
		defer func() {
			if g.sem != nil {
				<-g.sem
			}
			g.wg.Done()
		}()
		if err := f(); err != nil {
			g.once.Do(func() {
				g.err = err
				if g.cancel != nil {
					g.cancel(err)
				}
			})
		}
	}()
}

func (g *group) Wait() error {
	g.wg.Wait()
	if g.cancel != nil {
		g.cancel(g.err)
	}
	return g.err
}

var errBad = errors.New("bad item")

func main() {
	// 1: first error cancels the rest; the others observe ctx.Done.
	g, ctx := withContext(context.Background())
	var cancelled atomic.Int32
	for i := 0; i < 5; i++ {
		g.Go(func() error {
			if i == 2 {
				return fmt.Errorf("item %d: %w", i, errBad)
			}
			select {
			case <-ctx.Done():
				cancelled.Add(1)
				return ctx.Err()
			case <-time.After(2 * time.Second):
				return nil
			}
		})
	}
	err := g.Wait()
	fmt.Println("1", err, errors.Is(err, errBad), cancelled.Load(), context.Cause(ctx) == err)

	// 2: limit bounds concurrency.
	g2, _ := withContext(context.Background())
	g2.setLimit(3)
	var cur, peak atomic.Int32
	for i := 0; i < 20; i++ {
		g2.Go(func() error {
			n := cur.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(time.Millisecond)
			cur.Add(-1)
			return nil
		})
	}
	fmt.Println("2", g2.Wait(), peak.Load() <= 3, peak.Load() >= 1)

	// 3: results collected under a mutex, all nil errors.
	var mu sync.Mutex
	var out []int
	g3 := &group{}
	for _, v := range []int{5, 3, 9, 1} {
		g3.Go(func() error {
			mu.Lock()
			defer mu.Unlock()
			out = append(out, v*v)
			return nil
		})
	}
	fmt.Println("3", g3.Wait())
	sort.Ints(out)
	fmt.Println("3", out)

	// 4: pipeline stage with cancellation midway.
	ctx4, cancel4 := context.WithCancel(context.Background())
	src := make(chan int)
	go func() {
		defer close(src)
		for i := 0; ; i++ {
			select {
			case src <- i:
			case <-ctx4.Done():
				return
			}
		}
	}()
	total := 0
	for v := range src {
		total += v
		if v == 9 {
			cancel4()
			break
		}
	}
	for range src {
	}
	fmt.Println("4", total, ctx4.Err())

	// 5: panic in a group member, recovered by the member, reported as error.
	g5 := &group{}
	g5.Go(func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("recovered: %v", r)
			}
		}()
		var m map[string]int
		m["x"] = 1
		return nil
	})
	fmt.Println("5", g5.Wait())

	// 6: AfterFunc and stop.
	ctx6, cancel6 := context.WithCancel(context.Background())
	ran := make(chan string, 2)
	stop := context.AfterFunc(ctx6, func() { ran <- "after" })
	stop2 := context.AfterFunc(ctx6, func() { ran <- "stopped" })
	fmt.Println("6 stop2", stop2())
	cancel6()
	fmt.Println("6", <-ran, stop())

	// 7: WithoutCancel and deadline propagation.
	parent, pc := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer pc()
	child := context.WithoutCancel(parent)
	<-parent.Done()
	_, hasDL := child.Deadline()
	fmt.Println("7", parent.Err(), child.Err(), hasDL)
	fmt.Println("end")
}
