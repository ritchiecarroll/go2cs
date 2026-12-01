// Package lib has one initializer per way of handing code to runner.
package lib

import "go2cs/probe/runner"

var base = 3

type job struct{}

func (job) Do() int { return base + 1 }

type group struct{ runner.Group }

func two() int { return base + 2 }

var (
	A = runner.RunJob(job{})                              // an interface value
	B = runner.RunTask(runner.Task{F: two})               // a struct with a function field
	C = runner.RunAll([]func() int{two, two})             // a slice of functions
	D = runner.Starter()(two)                             // a returned starter
	E = runner.RunVar(two)                                // another package's function variable
	F = group{}.Go(two)                                   // a promoted method
	G = runner.RunT(func() int { return base + 7 })       // a generic helper, inferred
	H = runner.RunT[int](two)                             // explicit
	I = runner.Group{}.Go(func() int { return base + 9 }) // a method of a foreign value
	J = (runner.Run)(two)                                 // parenthesized
)
