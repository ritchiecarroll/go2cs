package main

import (
	"fmt"
	"u1d/runner"
)

var base = 40

func two() int { return base + 2 }

var R = runner.Starter()(two)

func main() { fmt.Println(R) }
