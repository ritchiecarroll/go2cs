// Package returnedstart calls the function that a call of another package returns.
package returnedstart

import "PackageVarGoroutineIndirectStart/runner"

var base = 3

func two() int { return base * 2 }

// Answer is computed on runner's goroutine.
var Answer = runner.Starter()(two)
