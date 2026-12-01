package main

import (
	"fmt"
	"time"
)

func main() {
	defer fmt.Println("main defer must not run")
	go func() {
		defer fmt.Println("goroutine defer runs")
		panic(fmt.Sprintf("boom %d", 7))
	}()
	time.Sleep(2 * time.Second)
	fmt.Println("unreached")
}
