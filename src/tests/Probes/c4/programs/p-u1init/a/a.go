package a

import "u1init/runner"

var base = 40

func two() int { return base + 2 }

var R = runner.Run(runner.Task{F: two})
