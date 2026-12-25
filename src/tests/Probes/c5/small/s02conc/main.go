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

type Event struct {
	Topic string
	Data  any
}
type Bus struct {
	mu   sync.RWMutex
	subs map[string][]chan<- Event
	wg   sync.WaitGroup
}

func (b *Bus) Sub(topic string, buf int) <-chan Event {
	ch := make(chan Event, buf)
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.subs == nil {
		b.subs = make(map[string][]chan<- Event)
	}
	b.subs[topic] = append(b.subs[topic], ch)
	return ch
}
func (b *Bus) Pub(e Event) (n int) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, c := range b.subs[e.Topic] {
		select {
		case c <- e:
			n++
		default:
		}
	}
	return
}
func (b *Bus) Close() {
	for t, cs := range b.subs {
		for _, c := range cs {
			close(c)
		}
		delete(b.subs, t)
	}
}

type Group struct {
	wg   sync.WaitGroup
	once sync.Once
	err  error
	sem  chan struct{}
}

func (g *Group) Go(f func() error) {
	g.wg.Add(1)
	if g.sem != nil {
		g.sem <- struct{}{}
	}
	go func() {
		defer func() {
			if g.sem != nil {
				<-g.sem
			}
			g.wg.Done()
		}()
		if err := f(); err != nil {
			g.once.Do(func() { g.err = err })
		}
	}()
}
func (g *Group) Wait() error { g.wg.Wait(); return g.err }

type Cache[K comparable, V any] struct {
	sync.Mutex
	m    map[K]*entry[V]
	hits atomic.Int64
}
type entry[V any] struct {
	once sync.Once
	v    V
	err  error
}

func (c *Cache[K, V]) Get(k K, load func(K) (V, error)) (V, error) {
	c.Lock()
	if c.m == nil {
		c.m = map[K]*entry[V]{}
	}
	e, ok := c.m[k]
	if !ok {
		e = new(entry[V])
		c.m[k] = e
	} else {
		c.hits.Add(1)
	}
	c.Unlock()
	e.once.Do(func() { e.v, e.err = load(k) })
	return e.v, e.err
}

func gen(ctx context.Context, n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 0; n < 0 || i < n; i++ {
			select {
			case out <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
func merge[T any](cs ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	wg.Add(len(cs))
	for _, c := range cs {
		go func() {
			defer wg.Done()
			for v := range c {
				out <- v
			}
		}()
	}
	go func() { wg.Wait(); close(out) }()
	return out
}
func sieve(n int) (ps []int) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := gen(ctx, -1)
	<-ch
	<-ch
	for range n {
		p := <-ch
		ps = append(ps, p)
		next := make(chan int)
		go func(in <-chan int) {
			for v := range in {
				if v%p != 0 {
					select {
					case next <- v:
					case <-ctx.Done():
						return
					}
				}
			}
		}(ch)
		ch = next
	}
	return
}

type Account struct {
	id  int
	mu  sync.Mutex
	bal int
}

func transfer(a, b *Account, n int) error {
	x, y := a, b
	if x.id > y.id {
		x, y = y, x
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	y.mu.Lock()
	defer y.mu.Unlock()
	if a.bal < n {
		return fmt.Errorf("account %d: insufficient", a.id)
	}
	a.bal -= n
	b.bal += n
	return nil
}

func main() {
	var bus Bus
	a, b := bus.Sub("x", 2), bus.Sub("x", 1)
	fmt.Println(bus.Pub(Event{"x", 1}), bus.Pub(Event{Topic: "x", Data: "two"}), bus.Pub(Event{"y", nil}))
	bus.Close()
	for e := range a {
		fmt.Print(e, " ")
	}
	e, ok := <-b
	fmt.Println(e.Data, ok, len(bus.subs))
	g := Group{sem: make(chan struct{}, 2)}
	var running, peak atomic.Int32
	for i := range 6 {
		g.Go(func() error {
			if r := running.Add(1); r > peak.Load() {
				peak.Store(r)
			}
			defer running.Add(-1)
			time.Sleep(time.Millisecond)
			if i == 3 {
				return errors.New("job 3")
			}
			return nil
		})
	}
	fmt.Println(g.Wait(), peak.Load() <= 2, running.Load())
	var c Cache[string, int]
	loads := 0
	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Get("k", func(k string) (int, error) { loads++; return len(k), nil })
		}()
	}
	wg.Wait()
	_, err := c.Get("bad", func(string) (int, error) { return 0, errors.ErrUnsupported })
	fmt.Println(loads, c.hits.Load(), err)
	var got []int
	for v := range merge(gen(context.Background(), 3), gen(context.Background(), 4)) {
		got = append(got, v)
	}
	sort.Ints(got)
	fmt.Println(got, sieve(10))
	ac := []*Account{{id: 1, bal: 100}, {id: 2, bal: 100}}
	for i := range 50 {
		wg.Add(1)
		go func() { defer wg.Done(); transfer(ac[i%2], ac[1-i%2], 1+i%2) }()
	}
	wg.Wait()
	fmt.Println(ac[0].bal, ac[1].bal, transfer(ac[0], ac[1], 1000))
	ctx, cancel := context.WithTimeoutCause(context.Background(), 5*time.Millisecond, errors.New("too slow"))
	defer cancel()
	select {
	case <-ctx.Done():
		fmt.Println(ctx.Err(), context.Cause(ctx))
	case <-time.After(5 * time.Second):
	}
	tick := time.NewTicker(time.Millisecond)
	n := 0
	stop := time.AfterFunc(time.Hour, func() {})
	for range tick.C {
		if n++; n == 3 {
			tick.Stop()
			break
		}
	}
	fmt.Println(n, stop.Stop(), stop.Stop())
	cond := sync.NewCond(new(sync.Mutex))
	q := []int{}
	done := make(chan int)
	go func() {
		s := 0
		for range 3 {
			cond.L.Lock()
			for len(q) == 0 {
				cond.Wait()
			}
			s += q[0]
			q = q[1:]
			cond.L.Unlock()
		}
		done <- s
	}()
	for i := range 3 {
		cond.L.Lock()
		q = append(q, i+1)
		cond.L.Unlock()
		cond.Signal()
	}
	fmt.Println(<-done)
	var m sync.Map
	for i := range 3 {
		m.Store(i, i*i)
	}
	v, loaded := m.LoadOrStore(1, "x")
	m.Delete(0)
	cnt := 0
	m.Range(func(k, v any) bool { cnt += v.(int); return true })
	fmt.Println(v, loaded, cnt)
	pool := sync.Pool{New: func() any { return new([]byte) }}
	bp := pool.Get().(*[]byte)
	*bp = append((*bp)[:0], "pool"...)
	fmt.Println(string(*bp))
	pool.Put(bp)
	getOnce := sync.OnceValue(func() int { n++; return n })
	fmt.Println(getOnce(), getOnce())
	var nilch chan int
	select {
	case v := <-nilch:
		fmt.Println(v)
	default:
		fmt.Println("nil chan blocks")
	}
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		c := make(chan int)
		close(c)
		close(c)
	}()
	res := make([]int, 5)
	for i := range res {
		wg.Add(1)
		go func(i int, p *int) { defer wg.Done(); *p = i * i }(i, &res[i])
	}
	wg.Wait()
	fmt.Println(res)
}
