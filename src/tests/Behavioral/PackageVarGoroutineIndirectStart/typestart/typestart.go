// Package typestart names a type whose method another package runs on a goroutine.
package typestart

import "PackageVarGoroutineIndirectStart/runner"

var base = 3

type job struct{ n int }

func (j job) Do() int { return base*2 + j.n }

// Answer is computed on runner's goroutine.
var Answer = runner.RunNew[job]()
