package main

import (
	"fmt"
	"os"
)

func main() {
	defer fmt.Println("main defer must not run")
	done := make(chan bool)
	go func() {
		defer fmt.Println("goroutine defer runs")
		var m map[string]int
		m["a"] = 1
		done <- true
	}()
	<-done
	fmt.Println("unreachable")
	os.Exit(0)
}
