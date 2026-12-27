// Package jobstart hands another package a value whose method runs on the goroutine.
package jobstart

import "PackageVarGoroutineIndirectStart/runner"

var base = 3

type job struct{ n int }

func (j job) Do() int { return base * j.n }

// Answer is computed on runner's goroutine.
var Answer = runner.RunJob(job{2})
