package main

import (
	"fmt"
	"testing"
)

type res struct {
	testing.BenchmarkResult
	name string
}

func main() {
	r := res{testing.BenchmarkResult{N: 2, T: 10}, "x"}
	fmt.Println(r.NsPerOp(), r.N, r.name)
}
