package main

import (
	"fmt"
	"runtime"
)

func main() {
	defer fmt.Println("deferred")
	runtime.GC()
	fmt.Println(runtime.GOMAXPROCS(0) > 0)
	var m map[string]int
	func() { defer func() { fmt.Println(recover()) }(); m["a"] = 1 }()
	defer func() { panic("again") }()
	panic(fmt.Errorf("first"))
}
