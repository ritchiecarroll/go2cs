package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

func main() {
	b, ok := debug.ReadBuildInfo()
	fmt.Println(runtime.Version(), ok)
	if ok {
		fmt.Println(b.GoVersion)
	}
}
