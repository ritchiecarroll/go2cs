package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type stage func(ctx context.Context, in <-chan int) <-chan int

func mul(k int) stage {
	return func(ctx context.Context, in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for v := range in {
				select {
				case out <- v * k:
				case <-ctx.Done():
					return
				}
			}
		}()
		return out
	}
}

func safe(i int, f func(int) int) (r int, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("job %d: %v", i, x)
		}
	}()
	return f(i), nil
}

type sem chan struct{}

func (s sem) with(f func()) { s <- struct{}{}; defer func() { <-s }(); f() }

type buf struct {
	mu   sync.Mutex
	full *sync.Cond
	q    []int
}

func (b *buf) put(v int) { b.mu.Lock(); b.q = append(b.q, v); b.mu.Unlock(); b.full.Signal() }
func (b *buf) get() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	for len(b.q) == 0 {
		b.full.Wait()
	}
	v := b.q[0]
	b.q = b.q[1:]
	return v
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	src := make(chan int)
	go func() {
		defer close(src)
		for i := 1; ; i++ {
			select {
			case src <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	var c <-chan int = src
	for _, s := range []stage{mul(2), mul(3), mul(5)} {
		c = s(ctx, c)
	}
	sum := 0
	for v := range c {
		sum += v
		if v >= 30*500 {
			break
		}
	}
	cancel()
	fmt.Println(sum)

	var wg sync.WaitGroup
	errs := make([]error, 50)
	res := make([]int, 50)
	for i := range 50 {
		wg.Go(func() {
			time.Sleep(time.Duration(i%5) * time.Millisecond)
			res[i], errs[i] = safe(i, func(n int) int { time.Sleep(time.Millisecond); return 100 / (n % 7) })
		})
	}
	wg.Wait()
	fmt.Println(res)
	fmt.Println(errors.Join(errs...))

	s := make(sem, 3)
	var cur, max atomic.Int32
	for range 200 {
		wg.Go(func() {
			s.with(func() {
				if n := cur.Add(1); n > max.Load() {
					max.Store(n)
				}
				time.Sleep(100 * time.Microsecond)
				cur.Add(-1)
			})
		})
	}
	wg.Wait()
	fmt.Println(cur.Load(), max.Load() <= 3)

	b := &buf{}
	b.full = sync.NewCond(&b.mu)
	var tot atomic.Int64
	for range 100 {
		wg.Go(func() { tot.Add(int64(b.get())) })
	}
	for i := range 100 {
		go b.put(i)
	}
	wg.Wait()
	fmt.Println(tot.Load())

	tk := time.NewTicker(5 * time.Millisecond)
	n := 0
	stop := time.After(200 * time.Millisecond)
loop:
	for {
		select {
		case <-tk.C:
			if n++; n == 5 {
				break loop
			}
		case <-stop:
			break loop
		default:
			time.Sleep(time.Millisecond)
		}
	}
	tk.Stop()
	fmt.Println(n)
	dctx, dc := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer dc()
	<-dctx.Done()
	fmt.Println(dctx.Err(), errors.Is(dctx.Err(), context.DeadlineExceeded))
}
