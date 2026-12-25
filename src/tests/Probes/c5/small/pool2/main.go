package main

import (
	"fmt"
	"os"
	"sort"
	"sync"
	"time"
)

type job struct{ id, n int }
type result struct{ id, sum int }

type totals struct {
	mu   sync.Mutex
	seen map[int]int
}

func (t *totals) add(id, sum int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.seen[id] += sum
}

func worker(jobs <-chan job, out chan<- result, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		j, ok := <-jobs
		if !ok {
			return
		}
		s := 0
		for i := 1; i <= j.n; i++ {
			s += i
		}
		time.Sleep(time.Millisecond)
		out <- result{j.id, s}
	}
}

func waitFor(c <-chan string, d time.Duration) (string, error) {
	select {
	case s := <-c:
		return s, nil
	case <-time.After(d):
		return "", fmt.Errorf("no answer after %v", d)
	}
}

func main() {
	const workers, count = 400, 2000
	jobs := make(chan job)
	out := make(chan result, 16)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go worker(jobs, out, &wg)
	}
	go func() {
		for i := 0; i < count; i++ {
			jobs <- job{i, i % 100}
		}
		close(jobs)
		wg.Wait()
		close(out)
	}()
	t := &totals{seen: map[int]int{}}
	var adders sync.WaitGroup
	for r := range out {
		adders.Add(1)
		go func() {
			defer adders.Done()
			t.add(r.id%10, r.sum)
		}()
	}
	adders.Wait()
	keys := make([]int, 0, len(t.seen))
	for k := range t.seen {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	for _, k := range keys {
		fmt.Println(k, t.seen[k])
	}

	c := make(chan string, 1)
	fmt.Println(waitFor(c, 20*time.Millisecond))
	go func() { time.Sleep(10 * time.Millisecond); c <- "hello" }()
	fmt.Println(waitFor(c, 5*time.Second))
	if len(os.Args) > 1 {
		fmt.Println("args", os.Args[1:])
	}
}
