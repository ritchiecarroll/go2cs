package main

import (
	"fmt"
	"u1c/runner"
)

var base = 40

type job struct{}

func (job) Do() int { return base + 2 }

var R = runner.RunJob(job{})

func main() { fmt.Println(R) }
