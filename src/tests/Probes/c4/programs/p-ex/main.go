package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	defer fmt.Println("main deferred")
	go func() { fmt.Println("other"); os.Exit(7) }()
	runtime.Goexit()
}
