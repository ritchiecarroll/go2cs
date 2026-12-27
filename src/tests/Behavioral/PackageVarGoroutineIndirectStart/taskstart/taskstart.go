// Package taskstart hands a function to another package inside a struct.
package taskstart

import "PackageVarGoroutineIndirectStart/runner"

var base = 3

func two() int { return base * 2 }

// Answer is computed on runner's goroutine.
var Answer = runner.RunTask(runner.Task{F: two})
