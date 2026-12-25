package main

import (
	"fmt"
	"runtime/debug"
	"time"
)

func main() {
	bi, _ := debug.ReadBuildInfo()
	for _, s := range bi.Settings {
		fmt.Println(s.Key)
	}
	t := time.NewTimer(time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	fmt.Println(cap(t.C), t.Stop())
}
