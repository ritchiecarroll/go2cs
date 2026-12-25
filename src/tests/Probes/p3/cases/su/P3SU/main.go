package main

import (
	"fmt"
	"os"
	"runtime"
	"time"
)

func main() {
	fmt.Println("start", runtime.GOMAXPROCS(0), runtime.NumCPU())
	n := 12
	if len(os.Args) > 1 {
		n = 2
	}
	for i := 0; i < n; i++ {
		time.Sleep(250 * time.Millisecond)
		fmt.Println(i, runtime.GOMAXPROCS(0))
	}
}
