// Package wgstart waits, in an initializer, for goroutines that sync.WaitGroup.Go starts.
package wgstart

import "sync"

var base = 3

// Total is the sum three goroutines compute from base.
var Total = sum()

func sum() int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	t := 0

	for range 3 {
		wg.Go(func() {
			mu.Lock()
			t += base
			mu.Unlock()
		})
	}

	wg.Wait()
	return t
}
