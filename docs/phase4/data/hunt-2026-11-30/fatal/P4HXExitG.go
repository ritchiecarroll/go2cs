package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	defer fmt.Println("main defer must not run")
	go func() {
		defer fmt.Println("goroutine defer must not run")
		fmt.Println("exiting 3")
		os.Exit(3)
	}()
	time.Sleep(5 * time.Second)
	fmt.Println("unreached")
}
