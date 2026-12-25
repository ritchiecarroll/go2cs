package main

import (
	"fmt"
	"sync"
	"time"
)
var _ = time.Now

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 400; i++ {
		wg.Add(1)
		go func() {
			for k := 0; k < 5; k++ {
				time.Sleep(time.Millisecond)
			}
			wg.Done()
		}()
	}
	wg.Wait()
	fmt.Println("done")
}
