package main

import (
	"fmt"
	"os"
	"sort"
	"sync"
	"time"
)

func main() {
	var mu sync.Mutex
	var over []time.Duration
	var startLag []time.Duration
	for r := 0; r < 20; r++ {
		var wg sync.WaitGroup
		for _, d := range []int{50, 10, 40, 20, 30} {
			wg.Add(1)
			t0 := time.Now()
			go func() {
				defer wg.Done()
				s := time.Now()
				time.Sleep(time.Duration(d) * time.Millisecond)
				e := time.Now()
				mu.Lock()
				startLag = append(startLag, s.Sub(t0))
				over = append(over, e.Sub(s)-time.Duration(d)*time.Millisecond)
				mu.Unlock()
			}()
		}
		wg.Wait()
	}
	sort.Slice(over, func(i, j int) bool { return over[i] < over[j] })
	sort.Slice(startLag, func(i, j int) bool { return startLag[i] < startLag[j] })
	n := len(over)
	fmt.Fprintf(os.Stderr, "sleep overshoot p50=%v p90=%v max=%v; start lag p50=%v p90=%v max=%v\n",
		over[n/2], over[n*9/10], over[n-1], startLag[n/2], startLag[n*9/10], startLag[n-1])
	fmt.Println("samples", n, "max overshoot < 10ms:", over[n-1] < 10*time.Millisecond, "max start lag < 10ms:", startLag[n-1] < 10*time.Millisecond)
}
