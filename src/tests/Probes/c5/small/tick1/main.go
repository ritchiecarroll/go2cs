package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	for i := range 2000 {
		wg.Go(func() {
			select {
			case <-time.After(time.Duration(200+i%50) * time.Millisecond):
			}
		})
	}
	wg.Wait()
	fmt.Println("done")
}
