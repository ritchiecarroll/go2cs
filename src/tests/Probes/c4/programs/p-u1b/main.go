package main

import (
	"fmt"
	"u1b/runner"
)

var base = 40

func two() int { return base + 2 }

var R = runner.RunAll([]func() int{two})

func main() { fmt.Println(R) }
