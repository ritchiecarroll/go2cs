package main

import (
	"fmt"
	"os"
	"reflect"
	"time"
)

func bench(name string, dst, src any) {
	d, s := reflect.ValueOf(dst), reflect.ValueOf(src)
	best := time.Duration(1 << 62)
	for r := 0; r < 20; r++ {
		t := time.Now()
		for i := 0; i < 20000; i++ {
			reflect.Copy(d, s)
		}
		best = min(best, time.Since(t))
	}
	fmt.Fprintf(os.Stderr, "%s %d ns\n", name, best.Nanoseconds()/20000)
}

func main() {
	bench("bytes16", make([]byte, 16), make([]byte, 16))
	bench("ints100", make([]int, 100), make([]int, 100))
	bench("arrays10", make([][2]int, 10), make([][2]int, 10))
	bench("strings10", make([]string, 10), make([]string, 10))
}
