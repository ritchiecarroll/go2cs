package main

import (
	"fmt"
	"sync"
	"context"
	"time"
)
func main() {
	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	errs := make([]error, 400)
	for i := range 400 {
		wg.Go(func() { <-ctx.Done(); errs[i] = ctx.Err() })
	}
	wg.Wait()
	fmt.Println(errs[0], errs[399])
}
