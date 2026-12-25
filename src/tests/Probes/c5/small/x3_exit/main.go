package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	go func() { time.Sleep(20 * time.Millisecond); fmt.Println("bye"); os.Exit(3) }()
	select {}
}
